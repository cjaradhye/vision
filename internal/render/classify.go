package render

import "vision/internal/recorder"

// EvidenceCategory labels how directly an event reflects what was actually
// observed, per the constitution's Evidence Over Inference and Capture
// Fidelity principles: raw evidence is preserved verbatim; a structured
// enrichment normalizes a raw observation into typed fields; a derived
// observation is computed from comparing multiple raw observations (e.g. a
// file diff between two snapshots); a vision observation is Vision's own
// direct record of a boundary it caused or watched happen (task/session/
// command lifecycle, a linked commit).
type EvidenceCategory string

const (
	CategoryRawEvidence        EvidenceCategory = "raw evidence"
	CategoryStructuredEnrich   EvidenceCategory = "structured enrichment"
	CategoryDerivedObservation EvidenceCategory = "derived observation"
	CategoryVisionObservation  EvidenceCategory = "vision observation"
)

// vision-caused or vision-watched lifecycle boundaries: Vision's own direct
// record that something started or stopped, not a normalization of some
// other raw record.
var lifecycleEventTypes = map[string]bool{
	recorder.EventTaskStarted:     true,
	recorder.EventTaskStopped:     true,
	recorder.EventSessionStarted:  true,
	recorder.EventSessionEnded:    true,
	recorder.EventCommandStarted:  true,
	recorder.EventCommandFinished: true,
	recorder.EventCommitCreated:   true,
}

// events derived by comparing recorded state across time (snapshots), or
// otherwise computed rather than directly observed as one atomic fact.
var derivedEventTypes = map[string]bool{
	recorder.EventWorkspaceSnapshot: true,
	recorder.EventFileChange:        true,
}

// events that are Vision's normalized/typed reading of a raw documented
// Claude Code hook payload (the raw payload itself is preserved separately
// as a hook-json blob, referenced by BlobDigest when persistence succeeded).
var enrichmentEventTypes = map[string]bool{
	recorder.EventPTYInput:           true,
	recorder.EventPTYOutput:          true,
	recorder.EventPromptSubmitted:    true,
	recorder.EventToolPreUse:         true,
	recorder.EventToolPostUse:        true,
	recorder.EventToolFailure:        true,
	recorder.EventHookFileChanged:    true,
	recorder.EventPermissionDecision: true,
	recorder.EventHookUnknown:        true,
}

// ClassifyEvent categorizes an event_type per the labels above. Unknown or
// future event types default to CategoryStructuredEnrich, the most common
// category for anything not an explicit Vision-caused lifecycle boundary or
// a derived diff, without ever claiming more certainty than observed.
func ClassifyEvent(eventType string) EvidenceCategory {
	switch {
	case lifecycleEventTypes[eventType]:
		return CategoryVisionObservation
	case derivedEventTypes[eventType]:
		return CategoryDerivedObservation
	case enrichmentEventTypes[eventType]:
		return CategoryStructuredEnrich
	default:
		return CategoryStructuredEnrich
	}
}
