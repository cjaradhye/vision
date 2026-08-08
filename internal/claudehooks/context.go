package claudehooks

import (
	"os"
	"strings"
)

// Environment variable names Vision passes to `vision run -- <command>`'s
// child process (see contracts/hook-contract.md's "Vision-Owned
// Correlation Context"). Documented hook commands invoked by that child
// (e.g. Claude Code invoking its own configured hook command) inherit
// these via normal OS process environment inheritance.
const (
	EnvRepositoryID = "VISION_REPOSITORY_ID"
	EnvTaskID       = "VISION_TASK_ID"
	EnvSessionID    = "VISION_SESSION_ID"
	EnvHookIngest   = "VISION_HOOK_INGEST"
)

// Context is the resolved correlation context for one `vision hook ingest`
// invocation. RepositoryID is always populated when a repository could be
// resolved at all (from the environment or, failing that, from the current
// working directory); TaskID and SessionID are nil whenever Vision cannot
// observe a trustworthy relationship, per the contract's "never guess a
// relationship" rule.
type Context struct {
	RepositoryID string
	TaskID       *string
	SessionID    *string
	// Correlated is true only when TaskID/SessionID were sourced from
	// Vision-owned environment variables that were present, well-formed,
	// and consistent with RepositoryID. It is false for a fully
	// uncorrelated event, even if RepositoryID was resolved via the cwd
	// fallback.
	Correlated bool
}

// envID reads name from the process environment and reports it only if it
// is non-empty after trimming whitespace and has the given ID prefix
// (e.g. "repo", "task", "sess"; see storage.NewID). Anything else —
// missing, blank, or an unexpected shape — is treated as "absent", never
// as a crash or a guessed value.
func envID(name, prefix string) (value string, ok bool) {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return "", false
	}
	if !strings.HasPrefix(v, prefix+"_") || len(v) <= len(prefix)+1 {
		return "", false
	}
	return v, true
}
