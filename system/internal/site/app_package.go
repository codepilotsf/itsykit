package site

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"itsy/internal/appapi"
	"itsy/internal/sitefiles"
)

// appPackage is a resolved, confined custom-app package. The manifest describes
// the package; the authenticated handshake remains the compatibility authority.
type appPackage struct {
	Name       string
	Version    string
	Executable string // absolute path to the executable selected for this platform
	Dir        string // absolute package directory
	Storage    string // absolute app-owned private storage directory
	Hash       [32]byte
	Size       int64
}

// headerBytes bounds the native-format probe: enough for an ELF or Mach-O
// header and any fat architecture table.
const headerBytes = 4 << 10

// loadAppPackage reads and validates itsy/apps/<pkgName> for the configured app
// appName. It never follows a symlink and keeps every declared executable
// confined to the package directory. Runtime storage is always scoped by
// appName so two mounts of the same package keep independent storage.
func loadAppPackage(root *os.Root, siteRoot, runtimeRoot, pkgName, appName string) (appPackage, error) {
	var pkg appPackage
	if pkgName != filepath.Base(pkgName) || !appapi.ValidPackageName(pkgName) || !appapi.ValidName(appName) {
		return pkg, fmt.Errorf("invalid app name")
	}
	base := sitefiles.Resolve(root, "itsy/apps/"+pkgName)
	raw, err := readFileBounded(root, base+"/app.json", sitefiles.MaxManifestBytes)
	if err != nil {
		return pkg, fmt.Errorf("app %q needs a package at itsy/apps/%s with app.json and an executable", appName, pkgName)
	}
	manifest, err := sitefiles.DecodeAppManifest(raw)
	if err != nil {
		return pkg, fmt.Errorf("itsy/apps/%s/app.json %w", pkgName, err)
	}
	executables, err := sitefiles.ValidateAppManifest(manifest, pkgName, appapi.Version)
	if err != nil {
		return pkg, err
	}
	if err := scanPackage(root, base); err != nil {
		return pkg, fmt.Errorf("app %q package is unsafe: %w", pkgName, err)
	}
	// The manifest and every declared artifact must be single-link regular files
	// so a non-selected hardlink cannot smuggle private bytes into a release and
	// a swapped file cannot be reused after validation.
	manifestInfo, err := root.Lstat(base + "/app.json")
	if err != nil || !manifestInfo.Mode().IsRegular() || sitefiles.Hardlinked(manifestInfo) {
		return pkg, fmt.Errorf("app %q app.json must be a single-link regular file", pkgName)
	}
	for file := range executables {
		info, err := root.Lstat(base + "/" + file)
		if err != nil || !info.Mode().IsRegular() || sitefiles.Hardlinked(info) {
			return pkg, fmt.Errorf("app %q executable %q is missing or unsafe", pkgName, file)
		}
	}
	platform := runtime.GOOS + "-" + runtime.GOARCH
	selected, ok := manifest.Executable[platform]
	if !ok {
		return pkg, fmt.Errorf("app %q does not provide a %s executable; declare it in app.json", pkgName, platform)
	}
	f, err := openSiteFile(root, base+"/"+selected, sitefiles.MaxAppExecutable)
	if err != nil {
		return pkg, fmt.Errorf("app %q executable is missing or unsafe", pkgName)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 || sitefiles.Hardlinked(info) {
		f.Close()
		return pkg, fmt.Errorf("app %q executable must be a runnable regular file with a single link", pkgName)
	}
	header := make([]byte, headerBytes)
	n, readErr := io.ReadFull(f, header)
	if readErr != nil && readErr != io.ErrUnexpectedEOF && readErr != io.EOF {
		f.Close()
		return pkg, fmt.Errorf("app %q executable could not be read", pkgName)
	}
	if err := sitefiles.CheckNativeExecutable(header[:n], runtime.GOOS, runtime.GOARCH); err != nil {
		f.Close()
		return pkg, fmt.Errorf("app %q executable %q is not a %s binary: %w", pkgName, selected, platform, err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return pkg, fmt.Errorf("app %q executable could not be read", pkgName)
	}
	h := sha256.New()
	size, err := io.Copy(h, io.LimitReader(f, sitefiles.MaxAppExecutable+1))
	f.Close()
	if err != nil || size > sitefiles.MaxAppExecutable {
		return pkg, fmt.Errorf("app %q executable could not be read", pkgName)
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return appPackage{
		Name:       appName,
		Version:    manifest.Version,
		Executable: sitefiles.Path(siteRoot, filepath.Join("itsy", "apps", pkgName, selected)),
		Dir:        sitefiles.Path(siteRoot, filepath.Join("itsy", "apps", pkgName)),
		Storage:    filepath.Join(runtimeRoot, "apps", appName),
		Hash:       sum,
		Size:       size,
	}, nil
}

// scanPackage rejects links, irregular files and excessive entries anywhere in a
// package, so nothing outside the confined manifest+executables is admitted.
func scanPackage(root *os.Root, base string) error {
	count := 0
	return fs.WalkDir(root.FS(), base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		count++
		if count > sitefiles.MaxAppFiles {
			return fmt.Errorf("package contains too many entries")
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink is unsupported: %s", path)
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return fmt.Errorf("unsupported file: %s", path)
		}
		return nil
	})
}
