package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"itsy/internal/site"
	"itsy/templates"
)

func runNew(ctx context.Context, args []string, out, errOut io.Writer) int {
	skipGit := false
	starter := false
	var names []string
	pathsOnly := false
	for _, arg := range args {
		if pathsOnly {
			names = append(names, arg)
			continue
		}
		switch arg {
		case "--":
			pathsOnly = true
		case "--starter", "-s":
			starter = true
		case "--skip-git", "-skip-git":
			skipGit = true
		case "-h", "--help":
			fmt.Fprintln(out, "Usage: itsy new [--starter|-s] <directory> [--skip-git]\n\nCreates a clean site with an initial Git commit on main.\nUse . for the current directory. Existing directories must be empty.\nUse --starter or -s for example pages and team content.\nUse --skip-git to leave Git setup to you.")
			fmt.Fprintln(out)
			return 0
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(errOut, "Unknown option: %s\nRun itsy new --help for usage.\n", arg)
				return 2
			}
			names = append(names, arg)
		}
	}
	if len(names) != 1 || strings.TrimSpace(names[0]) == "" {
		fmt.Fprint(errOut, usage)
		return 2
	}
	name := filepath.Clean(names[0])
	if err := createSite(name, starter); err != nil {
		return commandFailure(errOut, err)
	}
	fmt.Fprintf(out, "\nCreated your site: %s\n", name)
	if !skipGit {
		gitPath, err := exec.LookPath("git")
		if err != nil {
			fmt.Fprintln(out, "\nGit isn't installed. You can develop your site now.\nInstall Git before deploying, then run git init -b main in your site folder.")
		} else {
			runGit := func(args ...string) ([]byte, error) {
				cmd := exec.CommandContext(ctx, gitPath, args...)
				cmd.Dir = name
				cmd.Stdin = os.Stdin
				// Do not let inherited Git location overrides touch another repo.
				for _, entry := range os.Environ() {
					key, _, _ := strings.Cut(entry, "=")
					if key != "GIT_DIR" && key != "GIT_WORK_TREE" && key != "GIT_COMMON_DIR" && key != "GIT_INDEX_FILE" {
						cmd.Env = append(cmd.Env, entry)
					}
				}
				return cmd.CombinedOutput()
			}
			if _, err := runGit("init", "--quiet", "-b", "main"); err != nil {
				return commandFailure(errOut, fmt.Errorf("Your site was created, but Git setup failed.\n\nOpen the %s folder and run:\n  git init -b main", name))
			}
			gitOutput, gitErr := runGit("add", "--", ".")
			if gitErr == nil {
				gitOutput, gitErr = runGit("commit", "--quiet", "-m", "Initial site")
			}
			if gitErr != nil {
				fmt.Fprintln(out, "\nYour site is ready, but its initial Git commit could not be created.")
				if detail := strings.TrimSpace(string(gitOutput)); detail != "" {
					fmt.Fprintln(out, "\n"+detail)
				}
				fmt.Fprintf(out, "\nResolve the Git issue above, then run inside %s:\n  git add .\n  git commit -m \"Initial site\"\n", name)
			} else {
				fmt.Fprintln(out, "\nGit is ready on main with an initial commit.\nTo connect a remote repository, run inside your site:\n  git remote add origin <repository-url>\n  git push -u origin main")
			}
		}
	}
	if name == "." {
		fmt.Fprint(out, "\nStart developing:\n  itsy dev\n\n")
	} else {
		// Quote paths containing spaces or shell metacharacters for copying.
		cdPath := name
		if strings.ContainsAny(cdPath, " \t\n\r'\"`$;&|<>(){}[]*?!~#\\") || strings.HasPrefix(cdPath, "-") {
			if strings.HasPrefix(cdPath, "-") {
				cdPath = "./" + cdPath
			}
			cdPath = "'" + strings.ReplaceAll(cdPath, "'", "'\"'\"'") + "'"
		}
		fmt.Fprintf(out, "\nStart developing:\n  cd %s\n  itsy dev\n\n", cdPath)
	}
	return 0
}

// Create makes a site in a new or empty directory without overwriting files.
func Create(target string) error {
	return createSite(target, false)
}

func createSite(target string, starter bool) error {
	target = filepath.Clean(target)
	if err := os.Mkdir(target, 0755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	info, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory. Choose an empty directory", target)
	}
	boundary, err := os.OpenRoot(target)
	if err != nil {
		return err
	}
	defer boundary.Close()
	dir, err := boundary.Open(".")
	if err != nil {
		return err
	}
	entries, readErr := dir.Readdirnames(1)
	closeErr := dir.Close()
	if readErr != nil && readErr != io.EOF {
		return readErr
	}
	if closeErr != nil {
		return closeErr
	}
	if len(entries) != 0 {
		return fmt.Errorf("Directory %s isn't empty. Choose an empty directory", target)
	}
	err = fs.WalkDir(templates.Files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !starter && (name == "site/team.html" || strings.HasPrefix(name, "site/contact/") || name == "site/test.html") {
			return nil
		}
		body, err := templates.Files.ReadFile(name)
		if err != nil {
			return err
		}
		if !starter {
			switch name {
			case "site/index.html":
				body, err = templates.MinimalFiles.ReadFile("minimal/index.html")
			case "itsy/snips.json":
				body, err = templates.MinimalFiles.ReadFile("minimal/snips.json")
			case "site/_navigation.html":
				body = []byte("<a href=\"/\">Home</a>\n")
			case "itsy.config.json":
				body = []byte("{\n  \"app\": {},\n  \"redirects\": {},\n  \"dev\": {\"email_preview\": true},\n  \"admin\": {\"emails\": [], \"session_idle_days\": 30}\n}\n")
			}
			if err != nil {
				return err
			}
		}
		dest := filepath.FromSlash(name)
		if err := boundary.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		f, err := boundary.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return err
		}
		_, err = f.Write(body)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		return nil
	})
	if err != nil {
		return err
	}
	_, err = site.Load(target)
	if err == nil {
		err = site.IgnoreSessionFiles(target)
	}
	if err == nil {
		err = boundary.Mkdir(filepath.Join("itsy", "media"), 0755)
	}
	return err
}
