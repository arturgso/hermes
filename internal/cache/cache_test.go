package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMatchingReturnsSavedEntryForSameDiff(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("TMPDIR", tempDir)

	files := []string{"b.go", "a.go"}
	diff := "diff --git a/a.go b/a.go"
	entry := NewEntry("feat: add cache", files, diff)

	if err := Save(entry); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, ok, err := LoadMatching([]string{"a.go", "b.go"}, diff)
	if err != nil {
		t.Fatalf("LoadMatching() error = %v", err)
	}
	if !ok {
		t.Fatal("LoadMatching() ok = false, want true")
	}
	if got.Message != entry.Message {
		t.Fatalf("message = %q, want %q", got.Message, entry.Message)
	}
}

func TestLoadMatchingRejectsDifferentDiff(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("TMPDIR", tempDir)

	entry := NewEntry("feat: add cache", []string{"a.go"}, "old diff")
	if err := Save(entry); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	_, ok, err := LoadMatching([]string{"a.go"}, "new diff")
	if err != nil {
		t.Fatalf("LoadMatching() error = %v", err)
	}
	if ok {
		t.Fatal("LoadMatching() ok = true, want false")
	}
}

func TestClearRemovesCacheFile(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("TMPDIR", tempDir)

	if err := Save(NewEntry("feat: add cache", []string{"a.go"}, "diff")); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if err := Clear(); err != nil {
		t.Fatalf("Clear() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(tempDir, cacheFileName)); !os.IsNotExist(err) {
		t.Fatalf("cache file still exists, stat err = %v", err)
	}
}
