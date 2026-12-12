// Automatic fields are based on the final HTML, after layouts, partials and
// template conditionals have selected the form and its submit buttons.
package site

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Only our scratch document contains this attribute.
var probeAttr = "data-itsy-probe-" + strings.ToLower(rand.Text())
var formStart = regexp.MustCompile(`(?i)<form[\s/>]`)
var noscriptStart = regexp.MustCompile(`(?i)<noscript[\s/>]`)

// Insert probes into a scratch copy so the HTML parser can identify each
// field's actual parent. Splice only the approved fields into the original
// bytes: reserializing a site's scripts, templates or markup can change them.
func probeForms(body []byte) ([]byte, []int) {
	z := html.NewTokenizer(bytes.NewReader(body))
	var marked bytes.Buffer
	var offsets []int
	pos, last := 0, 0
	for {
		kind := z.Next()
		pos += len(z.Raw())
		if kind == html.ErrorToken {
			break
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		name, _ := z.TagName()
		if !bytes.Equal(name, []byte("form")) {
			continue
		}
		marked.Write(body[last:pos])
		last = pos
		fmt.Fprintf(&marked, "<input type=hidden %s=%d>", probeAttr, len(offsets))
		offsets = append(offsets, pos)
	}
	if len(offsets) == 0 {
		return nil, nil
	}
	marked.Write(body[last:])
	return marked.Bytes(), offsets
}

func formAttr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func resolveFormURL(base *url.URL, raw string) *url.URL {
	raw = strings.Trim(raw, " \t\n\r\f")
	// Browsers normalize backslashes, controls and excess authority slashes
	// differently from net/url. Leave ambiguous destinations uninstrumented.
	if base == nil || strings.ContainsAny(raw, "\\\r\n\t\x00") || strings.HasPrefix(raw, "///") {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.User != nil || (u.Scheme != "" && u.Host == "") {
		return nil
	}
	return base.ResolveReference(u)
}

func formPort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

func formPOST(method string) bool {
	return len(method) == len("post") && strings.EqualFold(method, "post")
}

func (p *Project) acceptsForm(doc, base *url.URL, action string) bool {
	u := doc
	if action != "" {
		u = resolveFormURL(base, action)
	}
	if u == nil || u.Scheme != doc.Scheme || !strings.EqualFold(u.Hostname(), doc.Hostname()) || formPort(u) != formPort(doc) || u.RawQuery != "" || u.RawPath != "" || !safeURL(u.Path) || p.Pages[u.Path] == nil {
		return false
	}
	for name, app := range p.Apps {
		if name != "blog" && (u.Path == app.Path || (name != "contact" && strings.HasPrefix(u.Path, app.Path+"/"))) {
			return true
		}
	}
	return false
}

func inertFormNode(n *html.Node) bool {
	for ancestor := n; ancestor != nil; ancestor = ancestor.Parent {
		if ancestor.DataAtom == atom.Template && ancestor.Namespace == "" {
			return true
		}
	}
	return false
}

func (p *Project) eligibleForms(marked []byte, doc *url.URL, scripting bool, eligible []bool) error {
	tree, err := html.ParseWithOptions(bytes.NewReader(marked), html.ParseOptionEnableScripting(scripting))
	if err != nil {
		return err
	}
	base := doc
	for n := range tree.Descendants() {
		if n.Type == html.ElementNode && n.Namespace == "" && n.DataAtom == atom.Base && !inertFormNode(n) {
			if href, ok := formAttr(n, "href"); ok {
				base = resolveFormURL(doc, href)
				break
			}
		}
	}
	// A submit button outside a form can still override its destination.
	blockedIDs := map[string]bool{}
	blockedForms := map[*html.Node]bool{}
	for n := range tree.Descendants() {
		if n.Type != html.ElementNode || n.Namespace != "" {
			continue
		}
		action, hasAction := formAttr(n, "formaction")
		method, hasMethod := formAttr(n, "formmethod")
		name, _ := formAttr(n, "name")
		// A safe form already has a POST method and an app action. Only an
		// explicit override (or a second reserved field) can disqualify it.
		submitter := n.DataAtom == atom.Button || n.DataAtom == atom.Input
		unsafeOverride := submitter && ((hasMethod && !formPOST(method)) || (hasAction && !p.acceptsForm(doc, base, action)))
		if (!unsafeOverride && name != "_csrf") || inertFormNode(n) {
			continue
		}
		if id, ok := formAttr(n, "form"); ok {
			blockedIDs[id] = true
			continue
		}
		parent := n.Parent
		for parent != nil && parent.DataAtom != atom.Form {
			parent = parent.Parent
		}
		// Malformed table markup can associate a control outside its DOM
		// ancestors. If its owner is ambiguous, issue no automatic fields.
		if parent == nil {
			return nil
		}
		blockedForms[parent] = true
	}
	for f := range tree.Descendants() {
		if f.Type != html.ElementNode || f.Namespace != "" || f.DataAtom != atom.Form || f.FirstChild == nil || f.FirstChild.DataAtom != atom.Input {
			continue
		}
		index, ok := formAttr(f.FirstChild, probeAttr)
		i, err := strconv.Atoi(index)
		if !ok || err != nil || i < 0 || i >= len(eligible) {
			continue
		}
		method, _ := formAttr(f, "method")
		action, _ := formAttr(f, "action")
		id, _ := formAttr(f, "id")
		eligible[i] = !blockedForms[f] && (id == "" || !blockedIDs[id]) && !inertFormNode(f) && formPOST(method) && p.acceptsForm(doc, base, action)
	}
	return nil
}

func (s *Server) renderPublicPage(w http.ResponseWriter, r *http.Request, p *Project, t *template.Template, route string, inputs *renderInputs) ([]byte, error) {
	body, err := p.renderRequest(t, route, nil, inputs)
	if err != nil {
		return nil, err
	}
	return s.protectForms(w, r, p, body, p.boundedPage(route, inputs))
}

func (s *Server) protectForms(w http.ResponseWriter, r *http.Request, p *Project, body []byte, limited bool) ([]byte, error) {
	if len(p.Apps) == 0 {
		return body, nil
	}
	if !formStart.Match(body) {
		return body, nil
	}
	marked, offsets := probeForms(body)
	if len(offsets) == 0 {
		return body, nil
	}
	doc := *r.URL
	doc.Scheme = "http"
	if r.TLS != nil {
		doc.Scheme = "https"
	}
	doc.Host = r.Host
	eligible := make([]bool, len(offsets))
	if err := p.eligibleForms(marked, &doc, true, eligible); err != nil {
		return nil, err
	}
	if noscriptStart.Match(body) {
		other := make([]bool, len(offsets))
		if err := p.eligibleForms(marked, &doc, false, other); err != nil {
			return nil, err
		}
		for i := range eligible {
			eligible[i] = eligible[i] && other[i]
		}
	}
	var out bytes.Buffer
	last := 0
	var field string
	var cookie *http.Cookie
	for i, pos := range offsets {
		if !eligible[i] {
			continue
		}
		if field == "" {
			token, c, err := s.forms.Token(r)
			if err != nil {
				return nil, err
			}
			cookie = c
			field = `<input type="hidden" name="_csrf" value="` + token + `">`
		}
		if limited && out.Len()+len(body)-last+len(field) > appRenderLimit {
			return nil, fmt.Errorf("app page exceeds the 2 MiB rendering limit")
		}
		out.Write(body[last:pos])
		out.WriteString(field)
		last = pos
	}
	if last == 0 {
		return body, nil
	}
	out.Write(body[last:])
	w.Header().Set("Cache-Control", "private, no-store")
	if cookie != nil {
		http.SetCookie(w, cookie)
	}
	return out.Bytes(), nil
}
