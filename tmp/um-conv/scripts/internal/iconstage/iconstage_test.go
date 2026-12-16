package iconstage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStage(t *testing.T) {
	root := t.TempDir()
	assetsDir := filepath.Join(root, "app", "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	wantPNG := []byte("fake-png-bytes")
	wantSVG := []byte("<svg><path/></svg>")
	if err := os.WriteFile(filepath.Join(assetsDir, "icon.png"), wantPNG, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "icon.svg"), wantSVG, 0o644); err != nil {
		t.Fatal(err)
	}

	// Pre-populate stale Wails default icon files to confirm Stage replaces them.
	staleAssets := filepath.Join(root, "build", "appicon.icon", "Assets")
	if err := os.MkdirAll(staleAssets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staleAssets, "wails_icon_vector.svg"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Stage(root); err != nil {
		t.Fatalf("Stage failed: %v", err)
	}

	gotPNG, err := os.ReadFile(filepath.Join(root, "build", "appicon.png"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotPNG, wantPNG) {
		t.Fatalf("appicon.png = %q, want %q", gotPNG, wantPNG)
	}

	gotSVG, err := os.ReadFile(filepath.Join(root, "build", "appicon.icon", "Assets", "icon.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotSVG, wantSVG) {
		t.Fatalf("icon.svg = %q, want %q", gotSVG, wantSVG)
	}

	if _, err := os.Stat(filepath.Join(staleAssets, "wails_icon_vector.svg")); !os.IsNotExist(err) {
		t.Fatalf("stale wails_icon_vector.svg should have been removed")
	}

	rawJSON, err := os.ReadFile(filepath.Join(root, "build", "appicon.icon", "icon.json"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(rawJSON, &parsed); err != nil {
		t.Fatalf("invalid icon.json: %v", err)
	}
	if bytes.Contains(rawJSON, []byte("wails_icon_vector")) {
		t.Fatalf("icon.json should not reference wails_icon_vector")
	}
}
