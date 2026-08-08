package claudehooks

import "testing"

func withEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func TestResolve_EnvVarsPresentAndMatching_IsCorrelated(t *testing.T) {
	withEnv(t, map[string]string{
		EnvRepositoryID: "repo_01jexamplerepo",
		EnvTaskID:       "task_01jexampletask",
		EnvSessionID:    "sess_01jexamplesess",
	})

	ctx := Resolve("repo_01jexamplerepo")

	if !ctx.Correlated {
		t.Fatal("Correlated = false, want true")
	}
	if ctx.RepositoryID != "repo_01jexamplerepo" {
		t.Errorf("RepositoryID = %q", ctx.RepositoryID)
	}
	if ctx.TaskID == nil || *ctx.TaskID != "task_01jexampletask" {
		t.Errorf("TaskID = %v, want task_01jexampletask", ctx.TaskID)
	}
	if ctx.SessionID == nil || *ctx.SessionID != "sess_01jexamplesess" {
		t.Errorf("SessionID = %v, want sess_01jexamplesess", ctx.SessionID)
	}
}

func TestResolve_EnvVarsAbsent_UncorrelatedButKeepsFallbackRepository(t *testing.T) {
	ctx := Resolve("repo_fallback")

	if ctx.Correlated {
		t.Fatal("Correlated = true, want false")
	}
	if ctx.RepositoryID != "repo_fallback" {
		t.Errorf("RepositoryID = %q, want repo_fallback", ctx.RepositoryID)
	}
	if ctx.TaskID != nil {
		t.Errorf("TaskID = %v, want nil", ctx.TaskID)
	}
	if ctx.SessionID != nil {
		t.Errorf("SessionID = %v, want nil", ctx.SessionID)
	}
}

func TestResolve_MalformedRepositoryEnvVar_TreatedAsAbsent(t *testing.T) {
	withEnv(t, map[string]string{
		EnvRepositoryID: "not-a-real-id",
		EnvTaskID:       "task_01jexampletask",
		EnvSessionID:    "sess_01jexamplesess",
	})

	ctx := Resolve("repo_fallback")

	if ctx.Correlated {
		t.Fatal("Correlated = true, want false for a malformed VISION_REPOSITORY_ID")
	}
	if ctx.RepositoryID != "repo_fallback" {
		t.Errorf("RepositoryID = %q, want repo_fallback", ctx.RepositoryID)
	}
	if ctx.TaskID != nil || ctx.SessionID != nil {
		t.Errorf("TaskID/SessionID must be nil when repository correlation fails, got %v / %v", ctx.TaskID, ctx.SessionID)
	}
}

func TestResolve_AmbiguousRepositoryEnvVar_DoesNotCorrelateToWrongRepository(t *testing.T) {
	withEnv(t, map[string]string{
		EnvRepositoryID: "repo_some_other_repository",
		EnvTaskID:       "task_should_not_be_used",
		EnvSessionID:    "sess_should_not_be_used",
	})

	ctx := Resolve("repo_the_one_actually_open")

	if ctx.Correlated {
		t.Fatal("Correlated = true, want false when VISION_REPOSITORY_ID names a different repository")
	}
	if ctx.RepositoryID != "repo_the_one_actually_open" {
		t.Errorf("RepositoryID = %q, want repo_the_one_actually_open", ctx.RepositoryID)
	}
	if ctx.TaskID != nil || ctx.SessionID != nil {
		t.Error("TaskID/SessionID must not leak from a mismatched repository's environment")
	}
}

func TestResolve_MalformedTaskAndSessionEnvVars_TreatedAsAbsentButRepositoryStaysCorrelated(t *testing.T) {
	withEnv(t, map[string]string{
		EnvRepositoryID: "repo_ok",
		EnvTaskID:       "   ",
		EnvSessionID:    "wrong-prefix-id",
	})

	ctx := Resolve("repo_ok")

	if !ctx.Correlated {
		t.Fatal("Correlated = false, want true (repository matched)")
	}
	if ctx.TaskID != nil {
		t.Errorf("TaskID = %v, want nil for a blank env var", ctx.TaskID)
	}
	if ctx.SessionID != nil {
		t.Errorf("SessionID = %v, want nil for a malformed prefix", ctx.SessionID)
	}
}

func TestResolve_EmptyFallbackRepository_NeverCrashes(t *testing.T) {
	ctx := Resolve("")
	if ctx.Correlated {
		t.Fatal("Correlated = true, want false")
	}
	if ctx.RepositoryID != "" {
		t.Errorf("RepositoryID = %q, want empty", ctx.RepositoryID)
	}
}
