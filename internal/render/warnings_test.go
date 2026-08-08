package render

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestPrintCaptureWarningContent(t *testing.T) {
	var buf bytes.Buffer
	PrintCaptureWarning(&buf)

	out := buf.String()
	for _, want := range []string{"raw terminal input/output", "no automatic", "secret redaction", "no production privacy"} {
		if !strings.Contains(out, want) {
			t.Errorf("capture warning %q does not mention %q", out, want)
		}
	}
}

func TestPrintCaptureWarningOnOSFileDoesNotPanic(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "warning")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	defer f.Close()

	PrintCaptureWarning(f) // must not panic when Sync-ing a real *os.File

	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("Seek: %v", err)
	}
	buf := make([]byte, len(CaptureWarning))
	if _, err := f.Read(buf); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(buf) != CaptureWarning {
		t.Fatalf("file content = %q, want %q", buf, CaptureWarning)
	}
}
