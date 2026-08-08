# e2e-demo fixture

A tiny, standalone Go module (its own `go.mod`, deliberately not part of the
`vision` module) that stands in for a small "app under test" for the
Phase 9 end-to-end harness (`tests/integration/e2e_macos_claude_test.go`).

It has exactly one exported function, `IsTimedOut`, and one test,
`TestIsTimedOut`. The function's source is not checked in directly as a
`.go` file; instead two plain-text templates are provided:

- `authfix_broken.go.txt`: an inverted comparison, so `TestIsTimedOut` fails.
- `authfix_fixed.go.txt`: the corrected comparison, so `TestIsTimedOut` passes.

The e2e harness copies `authfix_broken.go.txt` to `auth.go`, runs
`go test ./...` inside this module (observing failure), copies
`authfix_fixed.go.txt` over `auth.go` to simulate a human fix, and runs
`go test ./...` again (observing success) — all under `vision run` so both
invocations are recorded as evidence.

Kept deliberately minimal (a couple dozen lines total) since this fixture
exists only to produce a deterministic failing-then-passing test signal, not
to exercise anything about Go testing itself.
