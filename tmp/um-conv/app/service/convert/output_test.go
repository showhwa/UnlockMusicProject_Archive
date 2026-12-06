package convert

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.um-react.app/um/um-conv/app/protocol"
)

func TestUniquePath(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.mp3")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := uniquePath(src, src)
	if err != nil {
		t.Fatal(err)
	}
	if got == src {
		t.Fatalf("should avoid source path, got %q", got)
	}
	want := filepath.Join(dir, "a_1.mp3")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestUniquePathReturnsStatErrors(t *testing.T) {
	// A NUL byte makes os.Stat fail with something other than ErrNotExist on
	// every platform; the old loop retried it forever.
	bad := filepath.Join(t.TempDir(), "a\x00.mp3")
	got, err := uniquePath(bad, filepath.Join(t.TempDir(), "src.mp3"))
	if err == nil || os.IsNotExist(err) {
		t.Fatalf("uniquePath(%q) = (%q, %v), want a non-ErrNotExist error", bad, got, err)
	}
	if got != "" {
		t.Fatalf("got path %q with error", got)
	}

	// The avoidSrc branch also has to surface the error rather than loop.
	if got, err := uniquePath(bad, bad); err == nil {
		t.Fatalf("uniquePath(avoid=self) = (%q, nil), want error", got)
	}

	settings := protocol.Settings{ExistingOutputMode: protocol.ExistingOutputRename}
	if _, _, err := resolveOutputPath(filepath.Join(t.TempDir(), "song.mflac"), settings, "mp3\x00"); err == nil {
		t.Fatal("resolveOutputPath must propagate uniquePath errors")
	}
}

func TestResolveOutputPath_CustomOverwriteRejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "song.mflac")
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(filepath.Join(outDir, "song.mp3"), 0o755); err != nil {
		t.Fatal(err)
	}
	settings := protocol.Settings{
		OutputTarget:       protocol.OutputTargetCustom,
		OutputDir:          outDir,
		ExistingOutputMode: protocol.ExistingOutputOverwrite,
	}
	got, skipped, err := resolveOutputPath(src, settings, "mp3")
	if err == nil || skipped {
		t.Fatalf("got (%q, %t, %v), want a directory error", got, skipped, err)
	}
}

func TestResolveOutputPath_Custom(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "song.mflac")
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	settings := protocol.Settings{
		OutputTarget:       protocol.OutputTargetCustom,
		OutputDir:          outDir,
		ExistingOutputMode: protocol.ExistingOutputSkip,
	}
	got, skipped, err := resolveOutputPath(src, settings, "flac")
	if err != nil {
		t.Fatal(err)
	}
	if skipped {
		t.Fatal("expected not skipped")
	}
	want := filepath.Join(outDir, "song.flac")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestResolveOutputPath_StripsQMCFlacSuffix(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "song.MFLAC0.FLAC")
	settings := protocol.Settings{ExistingOutputMode: protocol.ExistingOutputSkip}
	got, skipped, err := resolveOutputPath(src, settings, "mp3")
	want := filepath.Join(dir, "song.mp3")
	if err != nil || skipped || got != want {
		t.Fatalf("got (%q, %t, %v), want (%q, false, nil)", got, skipped, err, want)
	}
}

func TestResolveOutputPath_SkipExisting(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "song.mflac")
	out := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(out, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := protocol.Settings{
		OutputTarget:       protocol.OutputTargetSource,
		ExistingOutputMode: protocol.ExistingOutputSkip,
	}
	got, skipped, err := resolveOutputPath(src, settings, "mp3")
	if err != nil {
		t.Fatal(err)
	}
	if !skipped {
		t.Fatalf("expected skipped, got path %q", got)
	}
	if got != out {
		t.Fatalf("got %q want %q", got, out)
	}
}

func TestResolveOutputPath_RenameExisting(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "song.mflac")
	out := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(out, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := protocol.Settings{
		OutputTarget:       protocol.OutputTargetSource,
		ExistingOutputMode: protocol.ExistingOutputRename,
	}
	got, skipped, err := resolveOutputPath(src, settings, "mp3")
	if err != nil {
		t.Fatal(err)
	}
	if skipped {
		t.Fatal("expected not skipped")
	}
	want := filepath.Join(dir, "song_1.mp3")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestResolveOutputPath_OverwriteExisting(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "song.mflac")
	out := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(out, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := protocol.Settings{
		OutputTarget:       protocol.OutputTargetSource,
		ExistingOutputMode: protocol.ExistingOutputOverwrite,
	}
	got, skipped, err := resolveOutputPath(src, settings, "mp3")
	if err != nil {
		t.Fatal(err)
	}
	if skipped {
		t.Fatal("expected not skipped")
	}
	if got != out {
		t.Fatalf("got %q want %q", got, out)
	}
}

func TestResolveOutputPath_SameAsSourceAlwaysRenames(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "song_1.mp3")
	for _, mode := range []protocol.ExistingOutputMode{
		protocol.ExistingOutputSkip,
		protocol.ExistingOutputRename,
		protocol.ExistingOutputOverwrite,
	} {
		settings := protocol.Settings{
			OutputTarget:       protocol.OutputTargetSource,
			ExistingOutputMode: mode,
		}
		got, skipped, err := resolveOutputPath(src, settings, "mp3")
		if err != nil {
			t.Fatalf("mode=%q: %v", mode, err)
		}
		if skipped {
			t.Fatalf("mode=%q: should not skip when candidate equals source", mode)
		}
		if got != want {
			t.Fatalf("mode=%q: got %q want %q", mode, got, want)
		}
	}
}

func TestResolveOutputPath_AliasOfSourceAlwaysRenames(t *testing.T) {
	dir := t.TempDir()
	src := writePlaceholderExecutable(t, dir, "song.wav")
	alias := filepath.Join(dir, "song.flac")
	if err := os.Link(src, alias); err != nil {
		t.Skipf("hard links are unavailable: %v", err)
	}

	settings := protocol.Settings{ExistingOutputMode: protocol.ExistingOutputSkip}
	got, skipped, err := resolveOutputPath(src, settings, "flac")
	want := filepath.Join(dir, "song_1.flac")
	if err != nil || skipped || got != want {
		t.Fatalf("got (%q, %t, %v), want (%q, false, nil)", got, skipped, err, want)
	}
}

func TestResolveOutputPath_StripsKGGFlacSuffix(t *testing.T) {
	dir := t.TempDir()
	settings := protocol.Settings{ExistingOutputMode: protocol.ExistingOutputSkip}
	got, skipped, err := resolveOutputPath(filepath.Join(dir, "song.kgg.flac"), settings, "mp3")
	want := filepath.Join(dir, "song.mp3")
	if err != nil || skipped || got != want {
		t.Fatalf("kgg.flac got (%q, %t, %v), want (%q, false, nil)", got, skipped, err, want)
	}
	got, skipped, err = resolveOutputPath(filepath.Join(dir, "song.flac"), settings, "mp3")
	if err != nil || skipped || got != want {
		t.Fatalf("flac got (%q, %t, %v), want (%q, false, nil)", got, skipped, err, want)
	}
}

func TestInputFilterIncludesEncryptedFormats(t *testing.T) {
	glob := inputFilterGlob()
	for _, part := range []string{"*.ncm", "*.mflac", "*.mgg", "*.mp3"} {
		if !strings.Contains(glob, part) {
			t.Fatalf("glob missing %s: %s", part, glob)
		}
	}
}

type failingMidCopyReader struct {
	prefix []byte
	offset int
	err    error
}

func (r *failingMidCopyReader) Read(p []byte) (int, error) {
	if r.offset < len(r.prefix) {
		n := copy(p, r.prefix[r.offset:])
		r.offset += n
		return n, nil
	}
	return 0, r.err
}

func assertNoCopyTempFiles(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".um-conv-copy-") {
			t.Fatalf("unexpected leftover temp file: %s", entry.Name())
		}
	}
}

func TestCopyFile_NewDestination(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.flac")
	dest := filepath.Join(dir, "nested", "dest.flac")
	want := []byte("audio-payload-12345")
	if err := os.WriteFile(src, want, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := copyFile(src, dest); err != nil {
		t.Fatalf("copyFile: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", dest, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("dest bytes = %q, want %q", got, want)
	}
	assertNoCopyTempFiles(t, filepath.Dir(dest))
}

func TestCopyFile_ReplacesExistingDestination(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.mp3")
	dest := filepath.Join(dir, "dest.mp3")
	if err := os.WriteFile(src, []byte("new-content"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("old-content-longer"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := copyFile(src, dest); err != nil {
		t.Fatalf("copyFile: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", dest, err)
	}
	if string(got) != "new-content" {
		t.Fatalf("dest = %q, want %q", got, "new-content")
	}
	assertNoCopyTempFiles(t, dir)
}

func TestCopyReaderToFile_MidCopyFailurePreservesExistingDest(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "dest.flac")
	original := []byte("existing-intact-content")
	if err := os.WriteFile(dest, original, 0o644); err != nil {
		t.Fatal(err)
	}

	readErr := errors.New("simulated read error")
	r := io.Reader(&failingMidCopyReader{
		prefix: []byte("partial-new-bytes"),
		err:    readErr,
	})
	err := copyReaderToFile(r, dest)
	if !errors.Is(err, readErr) {
		t.Fatalf("copyReaderToFile error = %v, want %v", err, readErr)
	}

	got, readDestErr := os.ReadFile(dest)
	if readDestErr != nil {
		t.Fatalf("ReadFile(%s): %v", dest, readDestErr)
	}
	if !bytes.Equal(got, original) {
		t.Fatalf("dest modified after failed copy: got %q, want %q", got, original)
	}
	assertNoCopyTempFiles(t, dir)
}

func TestCopyFile_MissingSourceDoesNotCreateOrCorruptDest(t *testing.T) {
	dir := t.TempDir()
	missingSrc := filepath.Join(dir, "missing.mp3")

	newDest := filepath.Join(dir, "new.mp3")
	if err := copyFile(missingSrc, newDest); err == nil {
		t.Fatal("expected error for missing source")
	}
	if _, err := os.Stat(newDest); !os.IsNotExist(err) {
		t.Fatalf("newDest should not exist, stat err = %v", err)
	}

	existingDest := filepath.Join(dir, "existing.mp3")
	want := []byte("keep-me")
	if err := os.WriteFile(existingDest, want, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(missingSrc, existingDest); err == nil {
		t.Fatal("expected error for missing source with existing dest")
	}
	got, err := os.ReadFile(existingDest)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("existingDest corrupted: got %q, want %q", got, want)
	}
	assertNoCopyTempFiles(t, dir)
}
