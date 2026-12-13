package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestReadBlacklist checks that blanks and '#' lines are skipped and entries are lowercased.
func TestReadBlacklist(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "blacklist.txt")
	const data = "# komentar\nevil.com\n\n  Phish.Example.ID  \n   # komentar menjorok\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("tulis fixture: %v", err)
	}

	got, err := readBlacklist(path)
	if err != nil {
		t.Fatalf("readBlacklist() error: %v", err)
	}
	want := []string{"evil.com", "phish.example.id"}
	if !slices.Equal(got, want) {
		t.Errorf("readBlacklist() = %v, ingin %v", got, want)
	}

	if _, err := readBlacklist(filepath.Join(dir, "tidak-ada.txt")); err == nil {
		t.Error("readBlacklist() pada file tidak ada = nil error, ingin error")
	}
}
