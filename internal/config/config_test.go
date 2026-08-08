package config

import (
	"path/filepath"
	"testing"
)

func TestResolve(t *testing.T) {
	root := "/tmp/example-repo"
	cfg := Resolve(root)

	if cfg.RepoRoot != root {
		t.Errorf("RepoRoot = %q, want %q", cfg.RepoRoot, root)
	}
	if want := filepath.Join(root, ".vision"); cfg.VisionDir != want {
		t.Errorf("VisionDir = %q, want %q", cfg.VisionDir, want)
	}
	if want := filepath.Join(root, ".vision", "vision.db"); cfg.DBPath != want {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, want)
	}
	if want := filepath.Join(root, ".vision", "blobs"); cfg.BlobRoot != want {
		t.Errorf("BlobRoot = %q, want %q", cfg.BlobRoot, want)
	}
	if want := filepath.Join(root, ".vision", "diagnostics.log"); cfg.DiagnosticsPath != want {
		t.Errorf("DiagnosticsPath = %q, want %q", cfg.DiagnosticsPath, want)
	}
}

func TestResolve_DifferentRootsAreIndependent(t *testing.T) {
	a := Resolve("/tmp/repo-a")
	b := Resolve("/tmp/repo-b")

	if a.DBPath == b.DBPath {
		t.Errorf("expected distinct DBPath for distinct roots, both got %q", a.DBPath)
	}
}
