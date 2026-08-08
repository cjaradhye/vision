# Integration Tests

This directory holds end-to-end and cross-package tests that exercise the built
`vision` binary or multiple internal packages together, such as CLI smoke tests,
storage contract tests, task lifecycle tests, PTY runner tests, and export/TUI
fixture tests. Tests here should build or invoke the real binary via `os/exec`
where practical and remain hermetic, using `t.TempDir()` for any on-disk state.
