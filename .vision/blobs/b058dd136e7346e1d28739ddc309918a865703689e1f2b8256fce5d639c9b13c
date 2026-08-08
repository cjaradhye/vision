package pty

import "testing"

func TestOptionsZeroValue(t *testing.T) {
	var opts Options
	if opts.Command != "" || len(opts.Args) != 0 || len(opts.Env) != 0 || opts.Dir != "" {
		t.Fatalf("zero-value Options should be entirely empty, got %+v", opts)
	}
	if opts.InitialSize != (Size{}) {
		t.Fatalf("zero-value Options.InitialSize should be zero, got %+v", opts.InitialSize)
	}
}

func TestOptionsConstruct(t *testing.T) {
	opts := Options{
		Command:     "echo",
		Args:        []string{"hello"},
		Env:         []string{"FOO=bar"},
		Dir:         "/tmp",
		InitialSize: Size{Rows: 24, Cols: 80},
	}
	if opts.Command != "echo" || len(opts.Args) != 1 || opts.Args[0] != "hello" {
		t.Fatalf("Options did not preserve fields: %+v", opts)
	}
	if opts.InitialSize.Rows != 24 || opts.InitialSize.Cols != 80 {
		t.Fatalf("Options.InitialSize not preserved: %+v", opts.InitialSize)
	}
}

func TestResultZeroValue(t *testing.T) {
	var res Result
	if res.ExitCode != 0 {
		t.Fatalf("zero-value Result.ExitCode = %d, want 0", res.ExitCode)
	}
	if !res.StartedAt.IsZero() || !res.EndedAt.IsZero() {
		t.Fatalf("zero-value Result timestamps should be zero: %+v", res)
	}
	if res.Duration != 0 {
		t.Fatalf("zero-value Result.Duration = %v, want 0", res.Duration)
	}
}
