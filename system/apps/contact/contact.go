// Package contact is the included, storage-free Contact mini app.
// Delivery is a narrow capability performed by ItsyKit, not provider access.
package contact

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"itsy/internal/appapi"
)

const Version = "0.1.0"

const (
	maxNameLength    = 100
	maxEmailLength   = 254
	maxMessageLength = 5000
)

type Submission struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

func (s Submission) Data() map[string]any {
	return map[string]any{"name": s.Name, "email": s.Email, "message": s.Message}
}

// Response is the JSON response written by the Contact binary.
type Response struct {
	Status   int                 `json:"status"`
	Data     map[string]any      `json:"data,omitempty"`
	Invalid  map[string]string   `json:"invalid,omitempty"`
	Error    string              `json:"error,omitempty"`
	Flash    map[string]string   `json:"flash,omitempty"`
	Redirect string              `json:"redirect,omitempty"`
	Email    *appapi.EmailIntent `json:"email,omitempty"`
}

// Redisplay excludes unrecognized fields, repeated values and the spam trap.
// Bound each value independently even when the app is unavailable.
func Redisplay(fields map[string]any) map[string]any {
	data := map[string]any{}
	for name, max := range map[string]int{"name": maxNameLength, "email": maxEmailLength, "message": maxMessageLength} {
		value, ok := fields[name].(string)
		if ok && utf8.ValidString(value) && utf8.RuneCountInString(value) <= max {
			data[name] = value
		}
	}
	return data
}

func Validate(fields map[string]any) (Submission, map[string]string, bool) {
	invalid := map[string]string{}
	values := map[string]string{}
	for name, value := range fields {
		if name != "name" && name != "email" && name != "message" && name != "website" {
			invalid[name] = "This field is not supported."
			continue
		}
		text, ok := value.(string)
		if !ok || !utf8.ValidString(text) {
			invalid[name] = "Use one text value for this field."
			continue
		}
		values[name] = strings.TrimSpace(text)
	}
	s := Submission{Name: values["name"], Email: values["email"], Message: values["message"]}
	if s.Name == "" || utf8.RuneCountInString(s.Name) > maxNameLength || strings.IndexFunc(s.Name, unicode.IsControl) >= 0 {
		invalid["name"] = "Enter your name, up to 100 characters."
	}
	a, err := mail.ParseAddress(s.Email)
	if err != nil || a.Address != s.Email || len(s.Email) > maxEmailLength || strings.ContainsAny(s.Email, "\r\n") {
		invalid["email"] = "Enter a valid email address."
	}
	if s.Message == "" || utf8.RuneCountInString(s.Message) > maxMessageLength || strings.ContainsRune(s.Message, 0) {
		invalid["message"] = "Enter a message, up to 5,000 characters."
	}
	return s, invalid, values["website"] != ""
}

// Handle processes one Contact POST / request and returns the JSON response
// envelope, including an email capability intent for non-spam submissions.
func Handle(req appapi.BinaryRequest) Response {
	if req.Path != "/" || req.Query != "" {
		return Response{Status: 400, Error: "Unsupported contact request."}
	}
	if req.Method != "POST" {
		return Response{Status: 405, Error: "Use POST to submit a message."}
	}
	if req.Fields == nil {
		return Response{Status: 400, Error: "The contact request is invalid."}
	}
	s, invalid, spam := Validate(req.Fields)
	if len(invalid) != 0 {
		return Response{Status: 422, Data: Redisplay(req.Fields), Invalid: invalid}
	}
	resp := Response{
		Status:   200,
		Redirect: "thank-you",
		Flash:    map[string]string{"notice": "Your message was sent."},
	}
	if !spam {
		resp.Email = &appapi.EmailIntent{Name: s.Name, Email: s.Email, Message: s.Message}
	}
	return resp
}
