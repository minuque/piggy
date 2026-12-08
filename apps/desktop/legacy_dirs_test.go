package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyDirsKeepsOldDataAndNeverOverwrites(t *testing.T) {
	base := t.TempDir()
	oldDir := filepath.Join(base, "pig")
	newDir := filepath.Join(base, "piggy")
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldDir, "preferences.json"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	migrateLegacyDirs([]dirMove{{from: oldDir, to: newDir}})

	data, err := os.ReadFile(filepath.Join(newDir, "preferences.json"))
	if err != nil || string(data) != "old" {
		t.Fatalf("old data not moved: %q %v", data, err)
	}

	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldDir, "preferences.json"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}

	migrateLegacyDirs([]dirMove{{from: oldDir, to: newDir}})

	data, _ = os.ReadFile(filepath.Join(newDir, "preferences.json"))
	if string(data) != "old" {
		t.Fatalf("existing new data overwritten: %q", data)
	}
}
