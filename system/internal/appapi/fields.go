package appapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"unicode/utf8"
)

// ReadFields decodes the JSON service side of the flat form contract, rejecting
// duplicate keys rather than silently choosing a value. No request envelope.
func ReadFields(w http.ResponseWriter, r *http.Request) (map[string]any, error) {
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || kind != "application/json" {
		return nil, fmt.Errorf("expected JSON")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6*FormLimit)
	body, err := io.ReadAll(r.Body)
	if err != nil || !utf8.Valid(body) {
		return nil, fmt.Errorf("invalid request")
	}
	return ParseFieldsJSON(body)
}

// ParseFieldsJSON decodes and validates a flat form-fields JSON object.
func ParseFieldsJSON(body []byte) (map[string]any, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 || body[0] != '{' {
		return nil, fmt.Errorf("expected an object")
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	if err := checkJSON(d, 0); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("expected one object")
	}
	var fields map[string]any
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	if err := validateDecodedFields(fields); err != nil {
		return nil, err
	}
	return fields, nil
}

func validateDecodedFields(fields map[string]any) error {
	for name, value := range fields {
		switch value := value.(type) {
		case string:
		case []any:
			if len(value) < 2 {
				return fmt.Errorf("repeated fields need at least two values")
			}
			for _, item := range value {
				if _, ok := item.(string); !ok {
					return fmt.Errorf("field values must be strings")
				}
			}
		default:
			return fmt.Errorf("field values must be strings")
		}
		if name == "_csrf" {
			return fmt.Errorf("CSRF belongs to ItsyKit")
		}
	}
	return nil
}

// ReadBinaryRequest decodes a single JSON BinaryRequest from a local app's stdin,
// rejecting duplicate keys, trailing data, unknown fields and malformed form values.
func ReadBinaryRequest(r io.Reader) (BinaryRequest, error) {
	var req BinaryRequest
	body, err := io.ReadAll(io.LimitReader(r, RequestLimit+1))
	if err != nil || len(body) > RequestLimit || !utf8.Valid(body) {
		return req, fmt.Errorf("invalid request")
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return req, fmt.Errorf("expected an object")
	}
	d := json.NewDecoder(bytes.NewReader(trimmed))
	d.UseNumber()
	if err := checkJSON(d, 0); err != nil {
		return req, err
	}
	if _, err := d.Token(); err != io.EOF {
		return req, fmt.Errorf("expected one object")
	}
	d = json.NewDecoder(bytes.NewReader(trimmed))
	d.DisallowUnknownFields()
	if err := d.Decode(&req); err != nil {
		return req, err
	}
	if req.Fields != nil {
		if err := validateDecodedFields(req.Fields); err != nil {
			return req, err
		}
	}
	return req, nil
}
