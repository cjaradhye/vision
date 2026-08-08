package workspace

// Label returns the Attribution for a file change observed during one
// capture cycle. correlated indicates whether there was an observable
// session correlation at capture time — the same evidence-based signal
// used by internal/claudehooks/correlation.go (a well-formed session
// identifier that Vision itself observed, e.g. because the change was
// captured while a `vision run` session was active for this repository).
//
// Per the constitution's Evidence Over Inference principle, this is the
// ONLY signal Label uses. It never inspects file contents, tool-call
// history, timing heuristics, or anything else to guess whether a human
// or Claude produced a given change, and it never returns a value other
// than the two Attribution constants: there is no partial-confidence or
// percentage-based attribution anywhere in Vision.
func Label(correlated bool) Attribution {
	if correlated {
		return AttributionSessionAssociated
	}
	return AttributionUnattributed
}
