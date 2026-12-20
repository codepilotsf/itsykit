package site

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"strings"

	"itsy/internal/sitefiles"
)

func (p *Project) loadTemplateSources(views *os.Root) error {
	return fs.WalkDir(views.FS(), ".", func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if path != "." && !sitefiles.Included("site/"+path) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".html") {
			return nil
		}
		data, err := readFile(views, path)
		if err != nil {
			return err
		}
		if bytes.Contains(data, []byte("[[NW")) {
			return fmt.Errorf("%s: reserved template delimiter [[NW", path)
		}
		source := string(data)
		if err := checkRemovedPageMarkup(path, source); err != nil {
			return err
		}
		p.files[path] = source
		if strings.HasPrefix(d.Name(), "_") && path != "_404.html" && path != "_500.html" {
			p.Partials[path] = source
		}
		return nil
	})
}

func (p *Project) buildTemplate(file string, layout bool) (*template.Template, error) {
	text, settings, err := pageSettings(file, p.files[file])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	selected := settings.Layout
	if selected == "" {
		selected = "main.layout.html"
	}
	body, err := p.compile(text, file, nil, map[string]string{})
	if err != nil {
		return nil, err
	}
	source := body
	if wrapper, ok := p.files[selected]; layout && ok {
		wrapper, _, _ = pageSettings(selected, wrapper)
		compiled, e := p.compile(wrapper, selected, nil, map[string]string{})
		if e != nil {
			return nil, e
		}
		if e := checkCSRFContexts(strings.ReplaceAll(compiled, `[[NW template "body" $ NW]]`, body)); e != nil {
			return nil, fmt.Errorf("%s: %w", selected, e)
		}
		source = `[[NW define "body" NW]]` + body + `[[NW end NW]]` + compiled
	}
	if err := checkCSRFContexts(source); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return template.New(file).Delims("[[NW", "NW]]").Funcs(template.FuncMap{"blogBody": blogBody, "lookup": lookup, "collection": collection}).Parse(source)
}
