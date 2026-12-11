package appruntime

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"itsy/internal/appapi"
	"itsy/internal/appbundle"
)

func TestRunContactOneShot(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader(`{"name":"contact","method":"POST","path":"/","fields":{"name":"Visitor","email":"visitor@example.test","message":"Hello"}}`)
	if err := RunContact(in, &out); err != nil {
		t.Fatal(err)
	}
	env, status, email, err := appapi.DecodeBinaryResponse(out.Bytes(), appapi.Mount{Name: "contact", Path: "/contact"}, "POST", true)
	if err != nil || status != 200 || env.Redirect != "thank-you" || email == nil || email.Email != "visitor@example.test" {
		t.Fatalf("unexpected response: status=%d env=%+v email=%+v err=%v", status, env, email, err)
	}

	out.Reset()
	spam := strings.NewReader(`{"name":"contact","method":"POST","path":"/","fields":{"name":"Visitor","email":"visitor@example.test","message":"Hello","website":"bot"}}`)
	if err := RunContact(spam, &out); err != nil {
		t.Fatal(err)
	}
	env, status, email, err = appapi.DecodeBinaryResponse(out.Bytes(), appapi.Mount{Name: "contact", Path: "/contact"}, "POST", true)
	if err != nil || status != 200 || env.Redirect != "thank-you" || email != nil {
		t.Fatalf("spam response should not request email: status=%d env=%+v email=%+v err=%v", status, env, email, err)
	}

	out.Reset()
	if err := RunContact(strings.NewReader(`{"name":"contact","name":"dup"}`), &out); err == nil {
		t.Fatal("duplicate JSON key accepted")
	}
}

func TestBundledContactExecutable(t *testing.T) {
	if !appbundle.Available() {
		if os.Getenv("ITSY_REQUIRE_APP_BUNDLE") == "1" {
			t.Fatal("missing bundle")
		}
		t.Skip("requires scripts/build.sh")
	}
	executable := filepath.Join(t.TempDir(), "contact")
	if err := appbundle.Extract(context.Background(), executable); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable)
	cmd.Env = []string{"LANG=C"}
	cmd.Stdin = strings.NewReader(`{"name":"contact","method":"POST","path":"/","fields":{"name":"Visitor","email":"visitor@example.test","message":"Hello"}}`)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("bundled contact failed: %v stderr=%q", err, stderr.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatalf("invalid JSON: %v (%q)", err, stdout.String())
	}
	env, status, email, err := appapi.DecodeBinaryResponse(stdout.Bytes(), appapi.Mount{Name: "contact", Path: "/contact"}, "POST", true)
	if err != nil || status != 200 || env.Redirect != "thank-you" || email == nil || email.Name != "Visitor" {
		t.Fatalf("unexpected bundled output: status=%d env=%+v email=%+v err=%v", status, env, email, err)
	}
}
