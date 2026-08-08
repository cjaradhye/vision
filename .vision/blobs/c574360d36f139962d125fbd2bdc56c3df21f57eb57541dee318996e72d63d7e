package storage

import (
	"os"
	"path/filepath"
	"testing"

	"vision/internal/config"
)

func TestInitialize_CreatesStorage(t *testing.T) {
	root := t.TempDir()
	cfg := config.Resolve(root)

	store, result, err := Initialize(cfg, filepath.Join(root, ".git"))
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	defer store.Close()

	if result.AlreadyInitialized {
		t.Error("expected first Initialize call to report AlreadyInitialized = false")
	}
	if result.RepositoryID == "" {
		t.Error("expected non-empty RepositoryID")
	}

	for _, path := range []string{cfg.VisionDir, cfg.BlobRoot} {
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			t.Errorf("expected directory at %s, err=%v", path, err)
		}
	}
	if _, err := os.Stat(cfg.DBPath); err != nil {
		t.Errorf("expected database file at %s: %v", cfg.DBPath, err)
	}
}

func TestInitialize_IsIdempotent(t *testing.T) {
	root := t.TempDir()
	cfg := config.Resolve(root)
	gitDir := filepath.Join(root, ".git")

	store1, result1, err := Initialize(cfg, gitDir)
	if err != nil {
		t.Fatalf("first Initialize: %v", err)
	}
	repoID := result1.RepositoryID
	store1.Close()

	store2, result2, err := Initialize(cfg, gitDir)
	if err != nil {
		t.Fatalf("second Initialize: %v", err)
	}
	defer store2.Close()

	if !result2.AlreadyInitialized {
		t.Error("expected second Initialize call to report AlreadyInitialized = true")
	}
	if result2.RepositoryID != repoID {
		t.Errorf("RepositoryID changed across calls: %q != %q", result2.RepositoryID, repoID)
	}

	var count int
	if err := store2.DB.QueryRow(`SELECT COUNT(*) FROM repositories`).Scan(&count); err != nil {
		t.Fatalf("count repositories: %v", err)
	}
	if count != 1 {
		t.Errorf("repositories row count = %d, want 1 (no duplication)", count)
	}
}

func TestInitialize_PreservesExistingEvidence(t *testing.T) {
	root := t.TempDir()
	cfg := config.Resolve(root)
	gitDir := filepath.Join(root, ".git")

	store1, _, err := Initialize(cfg, gitDir)
	if err != nil {
		t.Fatalf("first Initialize: %v", err)
	}
	digest, err := store1.Blobs.Write([]byte("evidence"), "hook-json")
	if err != nil {
		t.Fatalf("Write blob: %v", err)
	}
	store1.Close()

	store2, _, err := Initialize(cfg, gitDir)
	if err != nil {
		t.Fatalf("second Initialize: %v", err)
	}
	defer store2.Close()

	content, err := store2.Blobs.Read(digest)
	if err != nil {
		t.Fatalf("Read blob after re-init: %v", err)
	}
	if string(content) != "evidence" {
		t.Errorf("blob content changed: %q", content)
	}
}
