package render

import (
	"fmt"
	"io"
	"os"
)

// CaptureWarning is the constitution-mandated notice printed once before
// `vision run` launches a wrapped command: raw terminal input/output is
// captured and stored locally without automatic secret redaction, and this
// prototype makes no production privacy or security guarantee (see
// spec.md FR-020 and the constitution's Project Constraints).
const CaptureWarning = "vision: recording raw terminal input/output locally for this session.\n" +
	"This is a local prototype: captured bytes are stored as-is, with no automatic\n" +
	"secret redaction and no production privacy or security guarantee.\n"

// PrintCaptureWarning writes CaptureWarning to w and, if w is backed by an
// *os.File, synchronously flushes it to the OS before returning. Callers
// must call this and let it return before starting the PTY child, so the
// warning can never interleave mid-line with the wrapped command's own
// output on the same terminal.
func PrintCaptureWarning(w io.Writer) {
	fmt.Fprint(w, CaptureWarning)
	if f, ok := w.(*os.File); ok {
		_ = f.Sync()
	}
}
