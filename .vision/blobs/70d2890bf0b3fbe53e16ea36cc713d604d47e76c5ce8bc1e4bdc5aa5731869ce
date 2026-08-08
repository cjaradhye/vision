package query

import (
	"testing"
	"time"

	"vision/internal/recorder"
	"vision/internal/repository"
)

func TestTimelineOrdersByTimestampSequenceEventID(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	// Force three events to share the exact same timestamp, so ordering can
	// only be decided by sequence (which is itself allocated in insertion
	// order here), proving the tie-break chain works end to end.
	shared := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	id1 := insertRawEvent(t, db, repoID, nil, shared, "task_started", `{"n":1}`, nil)
	id2 := insertRawEvent(t, db, repoID, nil, shared, "task_started", `{"n":2}`, nil)
	id3 := insertRawEvent(t, db, repoID, nil, shared, "task_started", `{"n":3}`, nil)

	entries, limitations, err := Timeline(db, repoID, Filter{})
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	if len(limitations) != 0 {
		t.Fatalf("expected no limitations, got %v", limitations)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
	got := []string{entries[0].Event.EventID, entries[1].Event.EventID, entries[2].Event.EventID}
	want := []string{id1, id2, id3}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entry %d: got event_id %s, want %s (got order %v)", i, got[i], want[i], got)
		}
	}
}

func TestTimelineFiltersByTask(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	taskA := startTask(t, db, repoID, "task A")
	if _, err := repository.StopTask(db, repoID); err != nil {
		t.Fatalf("stop task A: %v", err)
	}
	taskB := startTask(t, db, repoID, "task B")

	appendEvent(t, db, recorder.AppendParams{
		RepositoryID: repoID, TaskID: &taskA.TaskID, Actor: recorder.ActorVision,
		EventType: "custom_a", Status: recorder.StatusObserved,
	})
	appendEvent(t, db, recorder.AppendParams{
		RepositoryID: repoID, TaskID: &taskB.TaskID, Actor: recorder.ActorVision,
		EventType: "custom_b", Status: recorder.StatusObserved,
	})

	entries, _, err := Timeline(db, repoID, Filter{TaskID: &taskB.TaskID})
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}

	for _, e := range entries {
		if e.Event.TaskID == nil || *e.Event.TaskID != taskB.TaskID {
			t.Fatalf("expected only task B events, got event with task_id %v", e.Event.TaskID)
		}
	}
	found := false
	for _, e := range entries {
		if e.Event.EventType == "custom_b" {
			found = true
			if e.TaskTitle == nil || *e.TaskTitle != "task B" {
				t.Fatalf("expected resolved TaskTitle 'task B', got %v", e.TaskTitle)
			}
		}
		if e.Event.EventType == "custom_a" {
			t.Fatal("task A event leaked into task B filtered timeline")
		}
	}
	if !found {
		t.Fatal("expected to find custom_b event in task B timeline")
	}
}

func TestTimelineReportsMissingBlobLimitation(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	// The schema enforces a foreign key from events.blob_digest to
	// blobs.digest, so Vision's own write path can never itself produce a
	// dangling reference. This simulates the only way one could arise in
	// practice (e.g. external interference with the metadata store) by
	// briefly disabling FK enforcement on this single connection to insert
	// an event that references a digest with no blobs row, then restoring
	// enforcement so the rest of the test suite's guarantees still hold.
	if _, err := db.Exec(`PRAGMA foreign_keys = OFF;`); err != nil {
		t.Fatalf("disable foreign_keys: %v", err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
			t.Fatalf("re-enable foreign_keys: %v", err)
		}
	})

	missingDigest := "0000000000000000000000000000000000000000000000000000000000000000"
	insertRawEvent(t, db, repoID, nil, time.Now().UTC(), "hook_unknown", `{}`, &missingDigest)

	entries, limitations, err := Timeline(db, repoID, Filter{})
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected the event itself to still be returned, got %d entries", len(entries))
	}
	if len(limitations) != 1 {
		t.Fatalf("expected exactly one limitation, got %d: %v", len(limitations), limitations)
	}
	if limitations[0].Kind != LimitationMissingBlob {
		t.Fatalf("expected LimitationMissingBlob, got %v", limitations[0].Kind)
	}
	if limitations[0].Digest == nil || *limitations[0].Digest != missingDigest {
		t.Fatalf("expected limitation to reference digest %s, got %v", missingDigest, limitations[0].Digest)
	}
}

func TestTimelineSkipsCorruptPayloadWithoutLosingOtherEvents(t *testing.T) {
	store := newTestStore(t)
	db := store.DB
	repoID := store.RepositoryID

	now := time.Now().UTC()
	goodID := insertRawEvent(t, db, repoID, nil, now, "task_started", `{"ok":true}`, nil)
	corruptID := insertRawEvent(t, db, repoID, nil, now.Add(time.Second), "task_started", `{not valid json`, nil)
	goodID2 := insertRawEvent(t, db, repoID, nil, now.Add(2*time.Second), "task_started", `{"ok":true}`, nil)

	entries, limitations, err := Timeline(db, repoID, Filter{})
	if err != nil {
		t.Fatalf("Timeline: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 readable entries (corrupt one skipped), got %d", len(entries))
	}
	for _, e := range entries {
		if e.Event.EventID == corruptID {
			t.Fatal("corrupt event should have been excluded from entries")
		}
	}
	if entries[0].Event.EventID != goodID || entries[1].Event.EventID != goodID2 {
		t.Fatalf("expected the two good events in order, got %s then %s", entries[0].Event.EventID, entries[1].Event.EventID)
	}

	if len(limitations) != 1 {
		t.Fatalf("expected exactly one limitation for the corrupt payload, got %d: %v", len(limitations), limitations)
	}
	if limitations[0].Kind != LimitationCorruptPayload {
		t.Fatalf("expected LimitationCorruptPayload, got %v", limitations[0].Kind)
	}
	if limitations[0].EventID == nil || *limitations[0].EventID != corruptID {
		t.Fatalf("expected limitation to reference the corrupt event %s, got %v", corruptID, limitations[0].EventID)
	}
}
