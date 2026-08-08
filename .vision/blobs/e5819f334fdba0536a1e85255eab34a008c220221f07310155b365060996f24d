package authdemo

import "testing"

// TestIsTimedOut is the fixture's only test. It fails against
// authfix_broken.go.txt (the comparison operator is inverted, so a
// genuinely expired session is reported as still active) and passes against
// authfix_fixed.go.txt. tests/integration/e2e_macos_claude_test.go copies
// one template or the other into auth.go (which is not checked in itself)
// to deterministically flip this test between failing and passing, standing
// in for a real "failing test, human edit, passing test" cycle without
// depending on any specific real-world bug or tool.
func TestIsTimedOut(t *testing.T) {
	if !IsTimedOut(45, 30) {
		t.Fatalf("IsTimedOut(45, 30) = false, want true: a 45s operation exceeds a 30s timeout")
	}
	if IsTimedOut(10, 30) {
		t.Fatalf("IsTimedOut(10, 30) = true, want false: a 10s operation is within a 30s timeout")
	}
}
