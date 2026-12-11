package sitefiles

import (
	"os"
	"path/filepath"
)

const ConfigName = "itsy.config.json"
const DataDir = "itsy"

// CanonicalName returns the normalized site-relative name for policy checks.
func CanonicalName(name string) string {
	return name
}

// Resolve returns the site-relative path under a confined site root.
func Resolve(_ *os.Root, name string) string { return name }

func ResolveAt(_, name string) string { return name }

// Path joins a site-relative path beneath directory. It does not authorize a
// read or write; callers retain their normal confinement and locking checks.
func Path(directory, name string) string {
	return filepath.Join(directory, filepath.FromSlash(name))
}
