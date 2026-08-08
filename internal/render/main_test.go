package render

import (
	"os"
	"testing"
	"time"
)

// TestMain pins DisplayLocation to UTC for this package's whole test run, so
// golden-string assertions (e.g. "2026-01-01T10:00:00Z") stay deterministic
// regardless of which timezone the machine running `go test` is configured
// for. Real usage leaves DisplayLocation at its default (time.Local), so
// this has no effect on the actual binary's user-facing output.
func TestMain(m *testing.M) {
	DisplayLocation = time.UTC
	os.Exit(m.Run())
}
