package settingstore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.um-react.app/um/um-conv/app/protocol"
)

func TestProfiles_CatalogOrderAndNoneProfile(t *testing.T) {
	st := New(Default(), "")
	profiles := st.Profiles()

	wantOrder := []string{"mp3_cbr", "aac", "ogg", "flac", "wav", "none"}
	if len(profiles) != len(wantOrder) {
		t.Fatalf("len(profiles) = %d, want %d: %+v", len(profiles), len(wantOrder), profiles)
	}
	for i, wantID := range wantOrder {
		if profiles[i].ID != wantID {
			t.Fatalf("profiles[%d].ID = %q, want %q", i, profiles[i].ID, wantID)
		}
	}

	last := profiles[len(profiles)-1]
	wantLast := protocol.OutputProfile{
		ID:          "none",
		Name:        "只解锁",
		Description: "不进行格式转换，原汁原味",
		Format:      protocol.FormatNone,
		IsLossless:  false,
	}
	if last != wantLast {
		t.Fatalf("last profile = %+v, want %+v", last, wantLast)
	}

	known := KnownFormatIDs()
	if _, ok := known["none"]; !ok {
		t.Fatalf("KnownFormatIDs() missing \"none\": %v", known)
	}
}

func TestStore_NoneOutputFormatValidationAndDefault(t *testing.T) {
	if got := Default().OutputFormat; got != "mp3_cbr" {
		t.Fatalf("Default().OutputFormat = %q, want \"mp3_cbr\"", got)
	}

	noneInit := Default()
	noneInit.OutputFormat = "none"
	if got := New(noneInit, "").Snapshot().OutputFormat; got != "none" {
		t.Fatalf("New with OutputFormat=\"none\" got %q, want \"none\"", got)
	}

	invalidInit := Default()
	invalidInit.OutputFormat = "nope"
	if got := New(invalidInit, "").Snapshot().OutputFormat; got != "mp3_cbr" {
		t.Fatalf("New with OutputFormat=\"nope\" got %q, want \"mp3_cbr\"", got)
	}
}

func TestStore_NoneOutputFormatPatchAndTOMLRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "um-conv.toml")
	st := New(Default(), path)

	state, err := st.PatchState(map[string]any{"outputFormat": "none"})
	if err != nil {
		t.Fatalf("PatchState(outputFormat=none): %v", err)
	}
	if state.Settings.OutputFormat != "none" {
		t.Fatalf("state.Settings.OutputFormat = %q, want \"none\"", state.Settings.OutputFormat)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	if !strings.Contains(string(data), `output_format = 'none'`) && !strings.Contains(string(data), `output_format = "none"`) {
		t.Fatalf("expected TOML to contain output_format = none, got:\n%s", string(data))
	}

	loaded := LoadFile(path, KnownFormatIDs())
	if loaded.OutputFormat != "none" {
		t.Fatalf("LoadFile().OutputFormat = %q, want \"none\"", loaded.OutputFormat)
	}

	reloaded := New(loaded, path)
	if got := reloaded.Snapshot().OutputFormat; got != "none" {
		t.Fatalf("reloaded Snapshot().OutputFormat = %q, want \"none\"", got)
	}
}
