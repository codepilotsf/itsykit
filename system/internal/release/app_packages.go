package release

import (
	"fmt"
	"io"
	"io/fs"
	"os"

	"itsy/internal/sitefiles"
)

// readBounded opens a confined file without following symlinks and reads it up
// to a hard limit. It is used for package manifests, never request paths.
func readBounded(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) || !actual.Mode().IsRegular() {
		return nil, fmt.Errorf("file changed while reading: %s", name)
	}
	if actual.Size() > limit {
		return nil, fmt.Errorf("%s exceeds its size limit", name)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s exceeds its size limit", name)
	}
	return data, nil
}

// CheckAppPlatforms verifies that every custom app package in root declares and
// actually contains a native executable for the deployment target. It is the
// portable preflight that stops a package built only for the development
// platform, or one holding a mislabeled file, from being uploaded.
func CheckAppPlatforms(root, goos, goarch string) error {
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer r.Close()
	return visitSourceAppPackages(r, func(app sourceAppPackage) error {
		target, ok := app.platforms[goos+"-"+goarch]
		if !ok {
			return fmt.Errorf("app %q has no %s-%s executable; build it before deploying", app.name, goos, goarch)
		}
		info, err := r.Lstat(app.directory + "/" + target)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 || sitefiles.Hardlinked(info) {
			return fmt.Errorf("app %q %s-%s executable is missing or not runnable", app.name, goos, goarch)
		}
		f, err := r.Open(app.directory + "/" + target)
		if err != nil {
			return fmt.Errorf("app %q %s-%s executable is missing", app.name, goos, goarch)
		}
		header := make([]byte, 1<<12)
		n, readErr := io.ReadFull(f, header)
		f.Close()
		if readErr != nil && readErr != io.ErrUnexpectedEOF && readErr != io.EOF {
			return fmt.Errorf("app %q %s-%s executable could not be read", app.name, goos, goarch)
		}
		if err := sitefiles.CheckNativeExecutable(header[:n], goos, goarch); err != nil {
			return fmt.Errorf("app %q %s-%s executable is not a native binary: %w", app.name, goos, goarch, err)
		}
		return nil
	})
}

// packagedAppFiles reports the exact package files to ship.
func packagedAppFiles(root *os.Root) (map[string]bool, error) {
	files := map[string]bool{}
	err := visitSourceAppPackages(root, func(app sourceAppPackage) error {
		for executable := range app.executables {
			files[app.directory+"/"+executable] = true
		}
		files[app.directory+"/app.json"] = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

type sourceAppPackage struct {
	name        string
	directory   string
	platforms   map[string]string
	executables map[string]bool
}

// Source directories without a manifest are ignored. Every artifact declared
// by a manifest must be present before either preflight or packaging uses it.
func visitSourceAppPackages(root *os.Root, visit func(sourceAppPackage) error) error {
	entries, err := fs.ReadDir(root.FS(), sitefiles.Resolve(root, "itsy/apps"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !sitefiles.AppName.MatchString(entry.Name()) {
			continue
		}
		name := entry.Name()
		base := sitefiles.Resolve(root, "itsy/apps/"+name)
		raw, err := readBounded(root, base+"/app.json", sitefiles.MaxManifestBytes)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("app %q manifest: %w", name, err)
		}
		manifest, err := sitefiles.DecodeAppManifest(raw)
		if err != nil {
			return fmt.Errorf("app %q manifest is invalid", name)
		}
		executables, err := sitefiles.AppExecutables(name, manifest)
		if err != nil {
			return err
		}
		manifestInfo, err := root.Lstat(base + "/app.json")
		if err != nil || !manifestInfo.Mode().IsRegular() || sitefiles.Hardlinked(manifestInfo) {
			return fmt.Errorf("app %q app.json must be a single-link regular file", name)
		}
		for executable := range executables {
			info, err := root.Lstat(base + "/" + executable)
			if err != nil || !info.Mode().IsRegular() || sitefiles.Hardlinked(info) {
				return fmt.Errorf("app %q executable %q is missing or unsafe", name, executable)
			}
		}
		app := sourceAppPackage{
			name:        name,
			directory:   base,
			platforms:   manifest.Executable,
			executables: executables,
		}
		if err := visit(app); err != nil {
			return err
		}
	}
	return nil
}

// validatePackages checks the extracted tree contains exactly each manifest and
// its declared executables, all runnable regular files.
func validatePackages(root *os.Root) error {
	entries, err := fs.ReadDir(root.FS(), sitefiles.Resolve(root, "itsy/apps"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !sitefiles.AppName.MatchString(entry.Name()) {
			continue
		}
		name := entry.Name()
		base := sitefiles.Resolve(root, "itsy/apps/"+name)
		raw, err := readBounded(root, base+"/app.json", sitefiles.MaxManifestBytes)
		if err != nil {
			return fmt.Errorf("release app %q is missing a valid manifest", name)
		}
		manifest, err := sitefiles.DecodeAppManifest(raw)
		if err != nil {
			return fmt.Errorf("release app %q manifest is invalid", name)
		}
		executables, err := sitefiles.AppExecutables(name, manifest)
		if err != nil {
			return err
		}
		allowed := map[string]bool{"app.json": true}
		for executable := range executables {
			allowed[executable] = true
		}
		dirEntries, err := fs.ReadDir(root.FS(), base)
		if err != nil {
			return err
		}
		for _, f := range dirEntries {
			if f.IsDir() || !allowed[f.Name()] {
				return fmt.Errorf("release app %q contains an unlisted entry %q", name, f.Name())
			}
		}
		manifestInfo, err := root.Lstat(base + "/app.json")
		if err != nil || !manifestInfo.Mode().IsRegular() || sitefiles.Hardlinked(manifestInfo) {
			return fmt.Errorf("release app %q app.json must be a single-link regular file", name)
		}
		for executable := range executables {
			info, err := root.Lstat(base + "/" + executable)
			if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 || sitefiles.Hardlinked(info) {
				return fmt.Errorf("release app %q executable %q is missing or not runnable", name, executable)
			}
		}
	}
	return nil
}
