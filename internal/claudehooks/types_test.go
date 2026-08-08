package claudehooks

import (
	"testing"

	"vision/internal/recorder"
)

func TestCategory_EventType(t *testing.T) {
	cases := []struct {
		category Category
		want     string
	}{
		{CategoryPromptSubmission, recorder.EventPromptSubmitted},
		{CategoryToolPreUse, recorder.EventToolPreUse},
		{CategoryToolPostUse, recorder.EventToolPostUse},
		{CategoryToolFailure, recorder.EventToolFailure},
		{CategoryFileChange, recorder.EventHookFileChanged},
		{CategoryPermissionDecision, recorder.EventPermissionDecision},
		{CategorySessionStart, recorder.EventSessionStarted},
		{CategorySessionEnd, recorder.EventSessionEnded},
		{CategoryUnknown, recorder.EventHookUnknown},
		{Category("something_made_up"), recorder.EventHookUnknown},
	}

	for _, tc := range cases {
		t.Run(string(tc.category), func(t *testing.T) {
			if got := tc.category.EventType(); got != tc.want {
				t.Errorf("Category(%q).EventType() = %q, want %q", tc.category, got, tc.want)
			}
		})
	}
}

func TestCategory_Status(t *testing.T) {
	cases := []struct {
		category Category
		want     recorder.Status
	}{
		{CategoryPromptSubmission, recorder.StatusObserved},
		{CategoryToolPreUse, recorder.StatusStarted},
		{CategoryToolPostUse, recorder.StatusCompleted},
		{CategoryToolFailure, recorder.StatusFailed},
		{CategoryFileChange, recorder.StatusObserved},
		{CategoryPermissionDecision, recorder.StatusObserved},
		{CategorySessionStart, recorder.StatusStarted},
		{CategorySessionEnd, recorder.StatusCompleted},
		{CategoryUnknown, recorder.StatusUnknown},
		{Category("something_made_up"), recorder.StatusUnknown},
	}

	for _, tc := range cases {
		t.Run(string(tc.category), func(t *testing.T) {
			if got := tc.category.Status(); got != tc.want {
				t.Errorf("Category(%q).Status() = %q, want %q", tc.category, got, tc.want)
			}
		})
	}
}

func TestAllCategories_CoversEveryEventTypeExceptUnknown(t *testing.T) {
	all := AllCategories()
	if len(all) != 8 {
		t.Fatalf("AllCategories() returned %d categories, want 8", len(all))
	}
	for _, c := range all {
		if c == CategoryUnknown {
			t.Errorf("AllCategories() must not include CategoryUnknown, got it at some position")
		}
		if c.EventType() == recorder.EventHookUnknown {
			t.Errorf("documented category %q unexpectedly maps to hook_unknown", c)
		}
	}
}
