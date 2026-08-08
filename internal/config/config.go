// Package config resolves repository-local configuration for Vision.
package config

import "path/filepath"

// Version is the current Vision release version string.
const Version = "0.1.0-dev"

// VisionDirName is the name of the repository-local storage directory.
const VisionDirName = ".vision"

// dbFileName is the SQLite metadata database file, relative to VisionDir.
const dbFileName = "vision.db"

// blobDirName is the content-addressed blob root, relative to VisionDir.
const blobDirName = "blobs"

// diagnosticsFileName is the fail-open diagnostics log, relative to VisionDir.
const diagnosticsFileName = "diagnostics.log"

// Config resolves every repository-local filesystem path Vision needs to
// operate. All paths are derived deterministically from RepoRoot so callers
// never need to duplicate path-joining logic.
type Config struct {
	// RepoRoot is the canonical absolute root of the Git working tree.
	RepoRoot string
	// VisionDir is the repository-local Vision storage directory.
	VisionDir string
	// DBPath is the SQLite metadata database path.
	DBPath string
	// BlobRoot is the content-addressed blob storage root.
	BlobRoot string
	// DiagnosticsPath is the fail-open diagnostics log destination.
	DiagnosticsPath string
}

// Resolve computes the full repository-local Config for the given
// canonical repository root path. It performs no filesystem I/O; callers
// are responsible for creating any directories they need (see
// internal/storage.Initialize).
func Resolve(repoRoot string) *Config {
	visionDir := filepath.Join(repoRoot, VisionDirName)
	return &Config{
		RepoRoot:        repoRoot,
		VisionDir:       visionDir,
		DBPath:          filepath.Join(visionDir, dbFileName),
		BlobRoot:        filepath.Join(visionDir, blobDirName),
		DiagnosticsPath: filepath.Join(visionDir, diagnosticsFileName),
	}
}
