package site

import (
	"fmt"
	"io/fs"
	"strings"

	"itsy/internal/sitefiles"
)

// pageRoute maps HTML filenames to their canonical public URL.
func pageRoute(file string) string {
	route := "/" + strings.TrimSuffix(file, ".html")
	if route == "/index" {
		return "/"
	}
	return strings.TrimSuffix(route, "/index")
}

func (p *Project) loadPublicRoutes(views fs.FS) (map[string]string, error) {
	routes := map[string]string{}
	err := fs.WalkDir(views, ".", func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if path == "." {
			return nil
		}
		if !sitefiles.Included("site/" + path) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".layout.html") {
			return nil
		}
		if strings.HasPrefix(d.Name(), "_") || strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if path == "admin" && d.IsDir() {
			return fs.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		route := "/" + path
		isPage := strings.HasSuffix(path, ".html")
		if isPage {
			route = pageRoute(path)
		}
		if !safeURL(route) {
			return fmt.Errorf("%s: unsupported public URL %q", path, route)
		}
		if route == "/admin" || strings.HasPrefix(route, "/admin/") {
			return fmt.Errorf("%s: /admin is reserved for the editor", path)
		}
		if previous, ok := routes[route]; ok {
			return fmt.Errorf("route collision at %s: %s and %s", route, previous, path)
		}
		routes[route] = path
		if isPage {
			t, e := p.buildTemplate(path, true)
			if e != nil {
				return e
			}
			p.Pages[route] = t
		} else {
			p.Assets[route] = "site/" + path
		}
		return nil
	})
	return routes, err
}
