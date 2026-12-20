package site

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var pathPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)*$`)
var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
var aliasPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)
var renderPathPattern = regexp.MustCompile(`^/?[A-Za-z0-9_./-]+$`)

func partialPath(name, caller string) (string, error) {
	if !renderPathPattern.MatchString(name) || strings.HasSuffix(name, "/") {
		return "", fmt.Errorf("render requires an unquoted partial path without an extension")
	}
	base := path.Base(name)
	if !namePattern.MatchString(base) {
		return "", fmt.Errorf("render requires a partial name without the leading underscore or extension")
	}
	var resolved string
	if strings.HasPrefix(name, "/") {
		resolved = path.Clean(strings.TrimPrefix(name, "/"))
	} else {
		resolved = path.Join(path.Dir(caller), name)
	}
	if resolved == ".." || strings.HasPrefix(resolved, "../") || strings.HasPrefix(resolved, "/") {
		return "", fmt.Errorf("partial path %q escapes the project root", name)
	}
	return path.Join(path.Dir(resolved), "_"+path.Base(resolved)+".html"), nil
}

var rawElement = regexp.MustCompile(`(?is)^<(script|style)(?:\s+(?:[^>"']|"[^"]*"|'[^']*')*)?/?>`)
var rawClose = map[string]*regexp.Regexp{
	"script": regexp.MustCompile(`(?is)</script(?:\s[^>]*|/?)>`),
	"style":  regexp.MustCompile(`(?is)</style(?:\s[^>]*|/?)>`),
}

type templateCompiler struct {
	project      *Project
	source, file string
	partialStack []string
	aliases      map[string]string
	blocks       []templateBlock
}

type templateBlock struct {
	kind, alias, previous string
	elseSeen              bool
	start                 int
}

// compile translates the deliberately small ItsyWeb language to html/template.
// Go's contextual escaping also protects URL and attribute contexts.
func (p *Project) compile(source, file string, stack []string, aliases map[string]string) (string, error) {
	c := templateCompiler{project: p, source: source, file: file, partialStack: stack, aliases: aliases}
	var out strings.Builder
	lexer := newBraceLexer(source)
	lexer.aliases = aliases
	for i := 0; i < len(source); {
		if strings.HasPrefix(source[i:], "<!--") {
			end := strings.Index(source[i+4:], "-->")
			if end < 0 {
				return c.fail(i, fmt.Errorf("unclosed HTML comment"))
			}
			end = i + 4 + end + 3
			out.WriteString(source[i:end])
			i = end
			continue
		}
		if source[i] == '<' {
			if match := rawElement.FindStringSubmatch(source[i:]); match != nil {
				close := rawClose[strings.ToLower(match[1])].FindStringIndex(source[i+len(match[0]):])
				if close == nil {
					return c.fail(i, fmt.Errorf("unclosed <%s> element", match[1]))
				}
				end := i + len(match[0]) + close[1]
				if strings.Contains(source[i:end], "{blog.data.post.body}") {
					return c.fail(i, fmt.Errorf("blog body requires ordinary HTML element content"))
				}
				out.WriteString(source[i:end])
				i = end
				continue
			}
		}
		if source[i] != '{' {
			out.WriteByte(source[i])
			i++
			continue
		}
		next, syntax, err := lexer.group(i)
		if err != nil {
			return c.fail(i, err)
		}
		if !syntax {
			out.WriteString(source[i:next])
			i = next
			continue
		}
		token := strings.TrimSpace(source[i+1 : next-1])
		rendered, err := c.compileDirective(token, i)
		if err != nil {
			return "", err
		}
		out.WriteString(rendered)
		i = next
	}
	if len(c.blocks) > 0 {
		b := c.blocks[len(c.blocks)-1]
		return c.fail(b.start, fmt.Errorf("unclosed %s block; expected {/%s}", b.kind, b.kind))
	}
	compiled := out.String()
	if err := checkCSRFContexts(compiled); err != nil {
		return c.fail(0, err)
	}
	return compiled, nil
}

func (c *templateCompiler) compileDirective(token string, pos int) (string, error) {
	switch {
	case token == "blog.data.post.body":
		return blogBodyAction, nil
	case token == "csrf":
		return csrfAction, nil
	case token == "icon" || strings.HasPrefix(token, "icon ") || strings.HasPrefix(token, "icon\t") || strings.HasPrefix(token, "icon\n"):
		return c.compileIcon(token, pos)
	case token == "slot":
		if c.file != "main.layout.html" && !c.project.layouts[c.file] {
			return c.fail(pos, fmt.Errorf("{slot} is only allowed in a layout"))
		}
		return `[[NW template "body" $ NW]]`, nil
	case token == "render" || strings.HasPrefix(token, "render "):
		return c.compilePartial(strings.TrimSpace(strings.TrimPrefix(token, "render")), pos)
	case token == "snip" || strings.HasPrefix(token, "snip ") || strings.HasPrefix(token, "snip\t") || strings.HasPrefix(token, "snip\n"):
		return c.fail(pos, fmt.Errorf("page snips are no longer supported; use ordinary HTML or data.*"))
	case strings.HasPrefix(token, "#multisnip ") || token == "/multisnip":
		return c.fail(pos, fmt.Errorf("multisnips are no longer supported; use JSON data and #each"))
	case strings.HasPrefix(token, "#if ") || strings.HasPrefix(token, "#unless "):
		kind, path, _ := strings.Cut(token[1:], " ")
		expr, err := c.lookupExpression(strings.TrimSpace(path))
		if err != nil {
			return c.fail(pos, err)
		}
		c.blocks = append(c.blocks, templateBlock{kind: kind, start: pos})
		if kind == "unless" {
			expr = "not " + expr
		}
		return "[[NW if " + expr + " NW]]", nil
	case strings.HasPrefix(token, "#each "):
		return c.compileEach(token[6:], pos)
	case token == ":else" || strings.HasPrefix(token, ":else if "):
		return c.compileElse(token, pos)
	case token == "/if" || token == "/unless" || token == "/each":
		if len(c.blocks) == 0 || c.blocks[len(c.blocks)-1].kind != token[1:] {
			return c.fail(pos, fmt.Errorf("unmatched {%s}", token))
		}
		block := c.blocks[len(c.blocks)-1]
		c.blocks = c.blocks[:len(c.blocks)-1]
		c.restoreAlias(block)
		return "[[NW end NW]]", nil
	default:
		expr, err := c.lookupExpression(token)
		if err != nil {
			return c.fail(pos, err)
		}
		return "[[NW " + expr + " NW]]", nil
	}
}

func (c *templateCompiler) compileIcon(token string, pos int) (string, error) {
	rendered, err := c.project.compileIcon(token, c.lookupExpression)
	if err == nil {
		return rendered, nil
	}
	var missing *missingIconError
	if !errors.As(err, &missing) {
		return c.fail(pos, err)
	}

	warnings := c.project.missingIcons
	if warnings == nil {
		warnings = make(map[string]string)
		c.project.missingIcons = warnings
	}
	if _, exists := warnings[missing.name]; !exists {
		warnings[missing.name] = c.sourceError(pos, err).Error() + "; icon omitted"
	}
	return "", nil
}

func (c *templateCompiler) compilePartial(partial string, pos int) (string, error) {
	name, err := partialPath(partial, c.file)
	if err != nil {
		return c.fail(pos, err)
	}
	for _, ancestor := range c.partialStack {
		if ancestor == name {
			return c.fail(pos, fmt.Errorf("recursive partial inclusion: %s", strings.Join(append(c.partialStack, name), " -> ")))
		}
	}
	text, ok := c.project.Partials[name]
	if !ok {
		return c.fail(pos, fmt.Errorf("missing partial %q", name))
	}
	return c.project.compile(text, name, append(c.partialStack, name), maps.Clone(c.aliases))
}

func (c *templateCompiler) compileEach(arguments string, pos int) (string, error) {
	path, alias, ok := strings.Cut(arguments, " as ")
	if !ok || !aliasPattern.MatchString(alias) {
		return c.fail(pos, fmt.Errorf("expected {#each dotted.path as alias}"))
	}
	if alias == "app" || alias == "page" || alias == "data" {
		return c.fail(pos, fmt.Errorf("loop alias %q is reserved", alias))
	}
	expr, err := c.lookupExpression(strings.TrimSpace(path))
	if err != nil {
		return c.fail(pos, err)
	}
	// Include the partial depth so an included loop cannot shadow a caller's variable.
	variable := fmt.Sprintf("$item%d_%d", len(c.partialStack), len(c.blocks))
	c.blocks = append(c.blocks, templateBlock{kind: "each", alias: alias, previous: c.aliases[alias], start: pos})
	c.aliases[alias] = variable
	return "[[NW range " + variable + " := collection " + expr + " NW]]", nil
}

func (c *templateCompiler) compileElse(token string, pos int) (string, error) {
	if len(c.blocks) == 0 {
		return c.fail(pos, fmt.Errorf("{%s} requires an open if, unless or each block", token))
	}
	block := &c.blocks[len(c.blocks)-1]
	if block.elseSeen {
		return c.fail(pos, fmt.Errorf("{%s} cannot follow {:else}", token))
	}
	if token == ":else" {
		block.elseSeen = true
		// An empty loop has no item. Restore any outer alias for its fallback.
		c.restoreAlias(*block)
		return "[[NW else NW]]", nil
	}
	if block.kind != "if" && block.kind != "unless" {
		return c.fail(pos, fmt.Errorf("{:else if} is only allowed in an if or unless block"))
	}
	expr, err := c.lookupExpression(strings.TrimSpace(strings.TrimPrefix(token, ":else if ")))
	if err != nil {
		return c.fail(pos, err)
	}
	return "[[NW else if " + expr + " NW]]", nil
}

func (c *templateCompiler) restoreAlias(b templateBlock) {
	if b.alias == "" {
		return
	}
	if b.previous == "" {
		delete(c.aliases, b.alias)
	} else {
		c.aliases[b.alias] = b.previous
	}
}

func (c *templateCompiler) lookupExpression(path string) (string, error) {
	if !pathPattern.MatchString(path) {
		return "", fmt.Errorf("unsupported expression %q", path)
	}
	if path == "snip" || strings.HasPrefix(path, "snip.") {
		return "", fmt.Errorf("snip data is no longer supported; use data.*")
	}
	parts := strings.SplitN(path, ".", 2)
	if variable, ok := c.aliases[parts[0]]; ok {
		if len(parts) == 1 {
			return variable, nil
		}
		return "(lookup " + variable + " " + strconv.Quote(parts[1]) + ")", nil
	}
	return "(lookup $ " + strconv.Quote(path) + ")", nil
}

func (c *templateCompiler) fail(pos int, err error) (string, error) {
	return "", c.sourceError(pos, err)
}

func (c *templateCompiler) sourceError(pos int, err error) error {
	if original, ok := c.project.files[c.file]; ok && strings.HasSuffix(original, c.source) {
		return sourceError(c.file, original, len(original)-len(c.source)+pos, err)
	}
	return sourceError(c.file, c.source, pos, err)
}

func lookup(data any, path string) any {
	for _, key := range strings.Split(path, ".") {
		object, ok := data.(map[string]any)
		if !ok {
			return nil
		}
		data = object[key]
	}
	return data
}

func collection(data any) ([]any, error) {
	if data == nil {
		return nil, nil
	}
	list, ok := data.([]any)
	if !ok {
		return nil, fmt.Errorf("#each expects a JSON array")
	}
	return list, nil
}
