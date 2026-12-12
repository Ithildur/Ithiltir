package theme

import (
	"archive/zip"
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustomThemeInstallReadDeleteUsesStoreRoot(t *testing.T) {
	source := t.TempDir()
	writeThemeFile(t, source, "theme.json", `{
  "format_version": 2,
  "id": "custom_test",
  "name": "Custom Test",
  "version": "1.0.0",
  "author": "test",
  "description": "test theme",
  "layout": {}
}`)
	writeThemeFile(t, source, "tokens.css", ":root { --theme-fg-default: #111111; }")
	writeThemeFile(t, source, "README.md", "# Custom Test\n\nTheme documentation.\n")

	_, archive, err := PackDir(source)
	if err != nil {
		t.Fatalf("PackDir() error = %v", err)
	}

	root := filepath.Join(t.TempDir(), "themes")
	st, err := NewStore(root)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	installed, err := st.InstallZip(archive)
	if err != nil {
		t.Fatalf("InstallZip() error = %v", err)
	}
	if installed.Manifest.ID != "custom_test" {
		t.Fatalf("InstallZip().Manifest.ID = %q, want custom_test", installed.Manifest.ID)
	}

	active, err := st.LoadActive("custom_test")
	if err != nil {
		t.Fatalf("LoadActive() error = %v", err)
	}
	if active.State != ActiveReady || active.Manifest.ID != "custom_test" || len(active.CSS) == 0 {
		t.Fatalf("LoadActive() = %+v, want ready custom_test with CSS", active)
	}
	layout := active.Manifest.Layout
	if layout.Admin.Navigation != "sidebar" || layout.Admin.Frame != "layered" || layout.Dashboard.Summary != "cards" || layout.Dashboard.Density != "comfortable" {
		t.Fatalf("unexpected default layout: %+v", layout)
	}
	if nodes := layout.Dashboard.Nodes; nodes.View != "grid" || nodes.Details != "flip" || nodes.Metrics != "ring" {
		t.Fatalf("unexpected default node layout: %+v", nodes)
	}
	readme, err := os.ReadFile(filepath.Join(root, "custom_test", "README.md"))
	if err != nil {
		t.Fatalf("ReadFile(README.md) error = %v", err)
	}
	if string(readme) != "# Custom Test\n\nTheme documentation.\n" {
		t.Fatalf("README.md = %q", readme)
	}

	if err := st.RemoveCustom("custom_test"); err != nil {
		t.Fatalf("RemoveCustom() error = %v", err)
	}
	exists, err := st.CustomExists("custom_test")
	if err != nil {
		t.Fatalf("CustomExists() error = %v", err)
	}
	if exists {
		t.Fatal("CustomExists() = true, want false")
	}
}

func TestLayoutPackage(t *testing.T) {
	for _, fields := range []string{
		`"skin":{"admin":{"shell":"sidebar","frame":"flat"},"dashboard":{"summary":"cards","density":"compact"}}`,
		`"layout":{},"skin":{}`,
		`"layout":{"admin":{"shell":"topbar"}}`,
		`"layout":null`,
		`"description":"missing layout"`,
	} {
		if _, err := ParseManifest([]byte(`{"format_version":2,"id":"rows","name":"Rows","version":"1",` + fields + `}`)); err == nil {
			t.Fatalf("accepted invalid manifest fields %s", fields)
		}
	}

	source := t.TempDir()
	writeThemeFile(t, source, "tokens.css", ":root { --theme-fg-default: #111; }")
	writeLayout := func(dashboard string) {
		writeThemeFile(t, source, "theme.json", `{"format_version":2,"id":"rows","name":"Rows","version":"1","layout":{"dashboard":`+dashboard+`}}`)
	}
	for _, invalid := range []string{
		`{"nodes":{"view":"table","details":"flip"}}`,
		`{"nodes":{"details":"unknown"}}`,
		`{"regions":["summary"]}`,
		`{"regions":["nodes","nodes"]}`,
		`{"nodes":{"regions":["metrics"]}}`,
		`{"nodes":{"regions":["identity","script"]}}`,
	} {
		writeLayout(invalid)
		if _, _, err := PackDir(source); err == nil {
			t.Fatalf("accepted invalid dashboard layout %s", invalid)
		}
	}
	writeLayout(`{"regions":["nodes","summary"],"nodes":{"view":"list","regions":["metrics","identity"]}}`)
	_, archive, err := PackDir(source)
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.InstallZip(archive); err != nil {
		t.Fatal(err)
	}
	active, err := store.LoadActive("rows")
	if err != nil {
		t.Fatal(err)
	}
	d := active.Manifest.Layout.Dashboard
	if d.Nodes.View != "list" || d.Nodes.Details != "expand" || d.Nodes.Metrics != "bar" ||
		strings.Join(d.Regions, ",") != "nodes,summary" || strings.Join(d.Nodes.Regions, ",") != "metrics,identity" {
		t.Fatalf("unexpected installed layout: %+v", d)
	}
}

func TestValidatePreviewRejectsTruncatedPNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 0xff, A: 0xff})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatalf("png.Encode() error = %v", err)
	}

	raw := encoded.Bytes()
	idat := bytes.Index(raw, []byte("IDAT"))
	if idat < 4 {
		t.Fatal("encoded PNG has no IDAT chunk")
	}
	truncated := raw[:idat-4]
	if _, err := png.DecodeConfig(bytes.NewReader(truncated)); err != nil {
		t.Fatalf("fixture must pass DecodeConfig(), got %v", err)
	}
	if err := validatePreview(truncated); err == nil {
		t.Fatal("validatePreview() error = nil, want truncated PNG rejection")
	}
}

func writeThemeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", name, err)
	}
}

func TestThemePackageReplacement(t *testing.T) {
	source := t.TempDir()
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(source, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	writeThemeFile(t, source, "theme.json", validThemeManifest("sample", "Sample"))
	writeThemeFile(t, source, "tokens.css", `:root { --theme-page-image: theme-asset("sky.png"); }`)
	writeThemeFile(t, source, "recipes.css", `:root { --card-bg: var(--theme-bg-default); }`)
	install := func(red uint8) string {
		t.Helper()
		img := image.NewRGBA(image.Rect(0, 0, 1, 1))
		img.Set(0, 0, color.RGBA{R: red, A: 255})
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		writeThemeFile(t, source, "assets/sky.png", buf.String())
		_, archive, err := PackDir(source)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.InstallZip(archive); err != nil {
			t.Fatal(err)
		}
		active, err := store.LoadActive("sample")
		if err != nil || active.State != ActiveReady {
			t.Fatalf("load: %v %v", active.Err, err)
		}
		_, rest, ok := strings.Cut(string(active.CSS), `url("/theme/assets/`)
		key, _, _ := strings.Cut(rest, `")`)
		raw, media, err := store.Asset(key)
		if !ok || err != nil || media != "image/png" || !bytes.Equal(raw, buf.Bytes()) {
			t.Fatalf("read %q (%s): %v", key, media, err)
		}
		return key
	}
	first := install(0)
	for _, bad := range []map[string][]byte{
		{"assets/sky.png": []byte("not a PNG")},
		{"recipes.css": []byte(`:root { --theme-bg-default: red; }`)},
		{"theme.json": []byte(strings.Replace(validThemeManifest("sample", "Sample"), `"format_version": 2`, `"format_version": 1`, 1))},
		{"theme.json": []byte(strings.Replace(validThemeManifest("sample", "Sample"), `"format_version": 2,`, "", 1))},
	} {
		files := map[string][]byte{"theme.json": []byte(validThemeManifest("sample", "Sample")), "tokens.css": []byte(":root { --theme-bg-default: red; }")}
		for name, raw := range bad {
			files[name] = raw
		}
		archive, err := buildThemeArchive(files)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.InstallZip(archive); !errors.Is(err, ErrInvalidPackage) {
			t.Fatalf("invalid replacement: %v", err)
		}
		if _, _, err := store.Asset(first); err != nil {
			t.Fatalf("rejected replacement lost original image: %v", err)
		}
	}
	if next := install(255); next == first {
		t.Fatal("changed image reused URL")
	}
	if _, _, err := store.Asset(first); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("retired image: %v", err)
	}
}

func TestInvalidArchiveEntries(t *testing.T) {
	for _, tt := range []struct {
		name  string
		mode  os.FileMode
		count int
	}{
		{"assets/../sky.png", 0644, 1},
		{"assets/sky.png", os.ModeSymlink | 0644, 1},
		{"assets/sky.png", 0644, 2},
		{"assets/sky.svg", 0644, 1},
	} {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for range tt.count {
			entry := zip.FileHeader{Name: tt.name}
			entry.SetMode(tt.mode)
			if _, err := zw.CreateHeader(&entry); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := readZip(buf.Bytes()); err == nil {
			t.Fatalf("accepted %+v", tt)
		}
	}
}
