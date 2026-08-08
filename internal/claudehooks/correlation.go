package claudehooks

// Resolve computes the correlation Context for one hook ingestion.
// fallbackRepositoryID is the repository Vision already resolved by
// discovering the enclosing Git repository from the current working
// directory and opening its Vision database (the same repository the
// event, if any, will actually be appended to) — the caller resolves this
// independently of environment variables, since `vision hook ingest` needs
// a repository to open regardless of correlation.
//
// If VISION_REPOSITORY_ID is present, well-formed, and matches
// fallbackRepositoryID, the event is correlated: VISION_TASK_ID and
// VISION_SESSION_ID are used when they are themselves present and
// well-formed. A VISION_REPOSITORY_ID that is absent, malformed, or names a
// different repository than the one actually open is treated as ambiguous
// — Vision will not attribute an event to a task/session belonging to a
// repository other than the one it is actually recording into — and the
// event is stored uncorrelated (repository resolved via the cwd fallback,
// task/session explicitly nil).
func Resolve(fallbackRepositoryID string) *Context {
	envRepo, ok := envID(EnvRepositoryID, "repo")
	if !ok || envRepo != fallbackRepositoryID {
		return &Context{RepositoryID: fallbackRepositoryID, Correlated: false}
	}

	ctx := &Context{RepositoryID: envRepo, Correlated: true}
	if taskID, ok := envID(EnvTaskID, "task"); ok {
		ctx.TaskID = &taskID
	}
	if sessionID, ok := envID(EnvSessionID, "sess"); ok {
		ctx.SessionID = &sessionID
	}
	return ctx
}
