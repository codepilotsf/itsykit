package site

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"golang.org/x/net/html"
)

// Older templates may still contain {csrf}. A template comment consumes it;
// the public renderer supplies the field after the form destination is known.
const csrfAction = `[[NW/* csrf */NW]]`

// Check the expanded source, including partials, before handing it to Go's
// contextual escaper. Returning trusted markup is allowed only as HTML content.
func checkCSRFContexts(source string) error {
	if !strings.Contains(source, csrfAction) && !strings.Contains(source, blogBodyAction) {
		return nil
	}
	z := html.NewTokenizer(strings.NewReader(source))
	var blocked []string
	for {
		kind := z.Next()
		raw := string(z.Raw())
		if (strings.Contains(raw, csrfAction) || strings.Contains(raw, blogBodyAction)) && (kind != html.TextToken || len(blocked) != 0) {
			return fmt.Errorf("rich blog body and {csrf} require ordinary HTML element content, not an attribute or raw-text context")
		}
		switch kind {
		case html.ErrorToken:
			if z.Err() != io.EOF {
				return z.Err()
			}
			return nil
		case html.StartTagToken:
			name, _ := z.TagName()
			tag := string(name)
			if strings.Contains(" script style textarea title xmp iframe noembed noframes plaintext noscript svg math select option ", " "+tag+" ") {
				blocked = append(blocked, tag)
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			if len(blocked) > 0 && blocked[len(blocked)-1] == string(name) {
				blocked = blocked[:len(blocked)-1]
			}
		}
	}
}

type renderInputs struct {
	appName string
	appData map[string]any
}

const appRenderLimit = 2 << 20

type appRenderBuffer struct{ bytes.Buffer }

func (b *appRenderBuffer) Write(data []byte) (int, error) {
	if len(data) > appRenderLimit-b.Len() {
		return 0, fmt.Errorf("app page exceeds the 2 MiB rendering limit")
	}
	return b.Buffer.Write(data)
}

func (b *appRenderBuffer) WriteString(value string) (int, error) { return b.Write([]byte(value)) }
