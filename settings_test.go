package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJSONSettingsStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	store := NewJSONSettingsStore(path)

	initial, err := store.Load()
	if err != nil {
		t.Fatalf("Load missing file: %v", err)
	}
	if !initial.AutoRefresh {
		t.Fatal("missing settings should default to auto refresh enabled")
	}

	if err := store.Save(Settings{AutoRefresh: false}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load saved file: %v", err)
	}
	if loaded.AutoRefresh {
		t.Fatal("auto refresh setting did not persist as false")
	}

	if err := store.Save(Settings{AutoRefresh: true}); err != nil {
		t.Fatalf("Save true: %v", err)
	}
	loaded, err = store.Load()
	if err != nil {
		t.Fatalf("Load true: %v", err)
	}
	if !loaded.AutoRefresh {
		t.Fatal("auto refresh setting did not persist as true")
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "settings.json" {
		t.Fatalf("atomic save left unexpected files: %v", entries)
	}
}

func TestJSONSettingsStoreHandlesPartialAndCorruptData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	store := NewJSONSettingsStore(path)

	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	partial, err := store.Load()
	if err != nil {
		t.Fatalf("Load partial JSON: %v", err)
	}
	if !partial.AutoRefresh {
		t.Fatal("missing JSON field should preserve the default")
	}

	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	fallback, err := store.Load()
	if err == nil {
		t.Fatal("corrupt JSON should return an error")
	}
	if !fallback.AutoRefresh {
		t.Fatal("corrupt JSON should fall back to defaults")
	}
}

func TestMemorySettingsStoreTracksLoadedZeroValue(t *testing.T) {
	store := &MemorySettingsStore{}
	initial, err := store.Load()
	if err != nil || !initial.AutoRefresh {
		t.Fatalf("fresh memory store = %+v, %v", initial, err)
	}
	if err := store.Save(Settings{AutoRefresh: false}); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.AutoRefresh {
		t.Fatal("saved false value was mistaken for an unset store")
	}
}
