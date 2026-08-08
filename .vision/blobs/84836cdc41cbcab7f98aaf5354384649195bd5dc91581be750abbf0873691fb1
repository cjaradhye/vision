// Command interactive-cli is a deterministic fixture used to exercise
// internal/pty and `vision run` through a real pseudo-terminal without
// depending on any real-world interactive program.
//
// It reads a simple line-based command protocol from stdin:
//
//	echo:<text>       write <text> followed by a newline to stdout
//	nonewline:<text>  write <text> to stdout with NO trailing newline
//	binary:<n>        write n deterministic binary bytes (0..255 repeating)
//	longline:<n>      write a single line of n 'x' characters plus a newline
//	size              write "size:rows=<r>,cols=<c>" plus a newline
//	exit:<n>          exit immediately with status n
//
// Unrecognized lines are echoed back prefixed with "unknown:" so protocol
// mistakes are visible rather than silently swallowed.
//
// SIGINT and SIGTERM are caught (not left as the Go runtime default) so the
// fixture can prove that signals delivered by a wrapper reach the child: on
// receipt it prints a message to stdout and exits with the conventional
// 128+signal status (130 for SIGINT, 143 for SIGTERM).
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/term"
)

func main() {
	sigCh := make(chan os.Signal, 4)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		switch sig {
		case syscall.SIGINT:
			fmt.Println("interactive-cli: received SIGINT")
			os.Exit(130)
		case syscall.SIGTERM:
			fmt.Println("interactive-cli: received SIGTERM")
			os.Exit(143)
		}
	}()

	if code := os.Getenv("VISION_FIXTURE_EXIT_CODE"); code != "" {
		if n, err := strconv.Atoi(code); err == nil {
			os.Exit(n)
		}
	}

	reader := bufio.NewReader(os.Stdin)
	writer := os.Stdout
	for {
		line, err := reader.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if line != "" {
			handleLine(writer, line)
		}
		if err != nil {
			// EOF or read error on stdin: nothing more can be driven, exit
			// cleanly rather than spinning.
			return
		}
	}
}

func handleLine(w *os.File, line string) {
	verb, arg, _ := strings.Cut(line, ":")
	switch verb {
	case "echo":
		fmt.Fprintln(w, arg)
	case "nonewline":
		fmt.Fprint(w, arg)
	case "binary":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 {
			fmt.Fprintf(w, "unknown:%s\n", line)
			return
		}
		buf := make([]byte, n)
		for i := range buf {
			buf[i] = byte(i % 256)
		}
		w.Write(buf)
	case "longline":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 {
			fmt.Fprintf(w, "unknown:%s\n", line)
			return
		}
		fmt.Fprintln(w, strings.Repeat("x", n))
	case "size":
		cols, rows, err := term.GetSize(int(w.Fd()))
		if err != nil {
			fmt.Fprintf(w, "size:error=%v\n", err)
			return
		}
		fmt.Fprintf(w, "size:rows=%d,cols=%d\n", rows, cols)
	case "exit":
		n, err := strconv.Atoi(arg)
		if err != nil {
			n = 1
		}
		os.Exit(n)
	default:
		fmt.Fprintf(w, "unknown:%s\n", line)
	}
}
