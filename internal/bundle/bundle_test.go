package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func file(name, content string) File {
	s := sha256.Sum256([]byte(content))
	return File{name, hex.EncodeToString(s[:])}
}

func put(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRead(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	f := file("x.exe", "original")

	if _, err := Read(f, a, b); !errors.Is(err, ErrMissing) {
		t.Fatalf("no copy: got %v, want ErrMissing", err)
	}
	put(t, a, "x.exe", "tampered")
	if _, err := Read(f, a, b); !errors.Is(err, ErrChanged) {
		t.Fatalf("changed copy: got %v, want ErrChanged", err)
	}
	put(t, b, "x.exe", "original")
	got, err := Read(f, a, b)
	if err != nil || string(got) != "original" {
		t.Fatalf("intact second copy: got %q, %v", got, err)
	}
}

// The files that go into the release zip must match the pinned hashes.
func TestFetchedFiles(t *testing.T) {
	dir := filepath.Join("..", "..", "payload")
	if _, err := os.Stat(filepath.Join(dir, Files[0].Name)); err != nil {
		t.Skip("run scripts/fetch-goodbyedpi first")
	}
	for _, f := range Files {
		if _, err := Read(f, dir); err != nil {
			t.Error(err)
		}
	}
}
