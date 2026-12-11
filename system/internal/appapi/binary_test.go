package appapi

import (
	"strings"
	"testing"
)

func TestDecodeBinaryResponse(t *testing.T) {
	mount := Mount{Name: "demo", Path: "/demo"}
	contactMount := Mount{Name: "contact", Path: "/contact"}

	// Default status is 200 when omitted.
	env, status, email, err := DecodeBinaryResponse([]byte(`{"data":{"ok":true}}`), mount, "GET", false)
	if err != nil || status != 200 || email != nil || env.Data["ok"] != true {
		t.Fatalf("default 200 failed: status=%d env=%+v err=%v", status, env, err)
	}

	// Valid 422 validation envelope.
	env, status, _, err = DecodeBinaryResponse([]byte(`{"status":422,"data":{"name":""},"invalid":{"name":"Required"}}`), mount, "POST", false)
	if err != nil || status != 422 || env.Invalid["name"] != "Required" {
		t.Fatalf("422 failed: status=%d env=%+v err=%v", status, env, err)
	}

	// Contact email intent accepted only when allowEmail is true on POST 200.
	env, status, email, err = DecodeBinaryResponse([]byte(`{"status":200,"redirect":"thank-you","flash":{"notice":"Sent"},"email":{"name":"Alex","email":"a@b.test","message":"Hi"}}`), contactMount, "POST", true)
	if err != nil || status != 200 || env.Redirect != "thank-you" || email == nil || email.Email != "a@b.test" {
		t.Fatalf("contact email failed: status=%d env=%+v email=%+v err=%v", status, env, email, err)
	}

	for _, tc := range []struct {
		name       string
		body       string
		method     string
		allowEmail bool
	}{
		{"custom app email forbidden", `{"status":200,"redirect":"done","email":{"name":"A","email":"a@b.test","message":"Hi"}}`, "POST", false},
		{"email on GET forbidden", `{"status":200,"email":{"name":"A","email":"a@b.test","message":"Hi"}}`, "GET", true},
		{"email missing key", `{"status":200,"email":{"name":"A","email":"a@b.test"}}`, "POST", true},
		{"email extra key", `{"status":200,"email":{"name":"A","email":"a@b.test","message":"Hi","to":"evil@b.test"}}`, "POST", true},
		{"string status", `{"status":"200","data":{}}`, "GET", false},
		{"float status", `{"status":200.0,"data":{}}`, "GET", false},
		{"null status", `{"status":null,"data":{}}`, "GET", false},
		{"unsupported status", `{"status":201,"data":{}}`, "GET", false},
		{"200 with invalid", `{"invalid":{"a":"b"}}`, "POST", false},
		{"422 without invalid", `{"status":422,"data":{}}`, "POST", false},
		{"503 without error", `{"status":503,"data":{}}`, "POST", false},
		{"unknown key", `{"status":200,"extra":1}`, "GET", false},
		{"duplicate key", `{"status":200,"data":{},"data":{}}`, "GET", false},
		{"session on 422", `{"status":422,"invalid":{"a":"b"},"session":null}`, "POST", false},
		{"redirect on GET", `{"status":200,"redirect":"next"}`, "GET", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, status, _, err := DecodeBinaryResponse([]byte(tc.body), contactMount, tc.method, tc.allowEmail); err != ErrUnavailable || status != 503 {
				t.Fatalf("invalid binary response accepted: status=%d err=%v", status, err)
			}
		})
	}
}

func TestReadBinaryRequest(t *testing.T) {
	req, err := ReadBinaryRequest(strings.NewReader(`{"name":"demo","method":"POST","path":"/","fields":{"a":"1","b":["x","y"]},"session":"token-0123456789abcdef"}`))
	if err != nil || req.Name != "demo" || req.Method != "POST" || req.Fields["a"] != "1" {
		t.Fatalf("valid request failed: %+v err=%v", req, err)
	}
	for _, bad := range []string{
		``,
		`[]`,
		`{"name":"demo","name":"dup"}`,
		`{"name":"demo","unknown":true}`,
		`{"name":"demo","fields":{"_csrf":"x"}}`,
		`{"name":"demo","fields":{"n":123}}`,
		`{"name":"demo","fields":{"arr":["only-one"]}}`,
		`{"name":"demo"} {}`,
	} {
		if _, err := ReadBinaryRequest(strings.NewReader(bad)); err == nil {
			t.Fatalf("invalid request accepted: %s", bad)
		}
	}
}

func TestEnvAndPackageHelpers(t *testing.T) {
	if got := DefaultTokenEnv("my_app"); got != "ITSY_APP_TOKEN_MY_APP" {
		t.Fatalf("DefaultTokenEnv = %q", got)
	}
	for _, valid := range []string{"dev", "staging", "qa", "preview-1", "prod_us"} {
		if !ValidEnv(valid) {
			t.Fatalf("rejected valid env %q", valid)
		}
	}
	for _, invalid := range []string{"", "DEV", "1bad", "bad env", "bad/env", strings.Repeat("a", 65)} {
		if ValidEnv(invalid) {
			t.Fatalf("accepted invalid env %q", invalid)
		}
	}
	for _, valid := range []string{"demo", "my_app", "app2"} {
		if !ValidPackageName(valid) {
			t.Fatalf("rejected valid package %q", valid)
		}
	}
	for _, invalid := range []string{"", "MyApp", "../demo", "demo-1", "http://127.0.0.1:5000"} {
		if ValidPackageName(invalid) {
			t.Fatalf("accepted invalid package %q", invalid)
		}
	}
}
