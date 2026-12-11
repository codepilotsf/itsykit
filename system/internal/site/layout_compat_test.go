package site

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonicalSiteLayout(t *testing.T) {
	root := fixture(t)
	put(t, root, "index.html", `<p>Ordinary copy</p><img src="/images/seed.png" alt="Seed">{data.team.text}`)
	var seed bytes.Buffer
	if err := png.Encode(&seed, image.NewRGBA(image.Rect(0, 0, 8, 4))); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "site", "images"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "site", "images", "seed.png"), seed.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	p, err := LoadDev(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if p.RuntimeRoot != filepath.Join(root, "itsy", "runtime") || p.MediaRoot != filepath.Join(root, "itsy", "media") {
		t.Fatal("wrong site paths", p.RuntimeRoot, p.MediaRoot)
	}
	if err := SetSiteName(root, "Canonical"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := AddAdmin(root, "admin@example.test"); err != nil {
		t.Fatal(err)
	}
	if err := IgnoreSessionFiles(root); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDevSettings(root); err != nil {
		t.Fatal(err)
	}
	if err := SaveContent(root, p.Content); err != nil {
		t.Fatal(err)
	}
	p, err = Load(root)
	if err != nil || p.App["site_name"] != "Canonical" || len(p.Admin.Emails) != 1 {
		t.Fatal("config writes did not round-trip", err)
	}
	if _, err := os.Stat(filepath.Join(root, "itsy", "snips.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "itsy", "runtime", ".snips-pending.json")); !os.IsNotExist(err) {
		t.Fatal("extraction journal retained", err)
	}
	ignore, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil || !strings.Contains(string(ignore), "/itsy/runtime/") {
		t.Fatal("private runtime not ignored", string(ignore), err)
	}
}

func TestLayoutComment(t *testing.T) {
	body, layout, err := pageSettings("index.html", "<!-- itsy\nlayout: /admin.layout.html\n-->\n<p>Body</p>")
	if err != nil || layout.Layout != "admin.layout.html" || !strings.Contains(body, "<p>Body</p>") {
		t.Fatal(body, layout, err)
	}
}

func TestConfinedAssetReadsKeepExactNames(t *testing.T) {
	public := t.TempDir()
	if err := os.Mkdir(filepath.Join(public, "other"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(public, "other", "asset.txt"), []byte("different asset"), 0644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(public)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	file, err := openSiteFile(root, "itsy/asset.txt", 1024)
	if file != nil {
		file.Close()
	}
	if !os.IsNotExist(err) {
		t.Fatal("a missing asset was redirected to a different public directory", err)
	}
}
