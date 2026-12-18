package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// The debug log of AGENTS.md §2 (DEUDA-01 S1): with ALICANTE_DEBUG=1 the
// diagnostics go to stderr and never to stdout; with the variable unset the
// two streams stay byte for byte the ones of today.

// TestMainDebugStderrNeverStdout pins the contract through the real Main:
// the same command run twice — once with the variable on, once unset —
// prints exactly the same stdout, the stderr with the variable off stays
// empty, and the stderr with it on carries the debug lines (S1, S8: stdout
// carries the result alone).
func TestMainDebugStderrNeverStdout(t *testing.T) {
	t.Setenv("ALICANTE_DEBUG", "1")
	var (
		debugOut, debugErr bytes.Buffer
		plainOut, plainErr bytes.Buffer
	)
	if code := Main("0.1.0-test", []string{"help"}, &debugOut, &debugErr); code != 0 {
		t.Fatalf("help with debug: exit %d", code)
	}
	os.Unsetenv("ALICANTE_DEBUG")
	if code := Main("0.1.0-test", []string{"help"}, &plainOut, &plainErr); code != 0 {
		t.Fatalf("help without debug: exit %d", code)
	}
	if !bytes.Equal(debugOut.Bytes(), plainOut.Bytes()) {
		t.Errorf("stdout changed with ALICANTE_DEBUG=1:\n--- sin debug ---\n%s\n--- con debug ---\n%s", plainOut.String(), debugOut.String())
	}
	if plainErr.Len() != 0 {
		t.Errorf("stderr without the variable = %q, want byte for byte the stderr of today (empty for help)", plainErr.String())
	}
	if debugErr.Len() == 0 {
		t.Fatal("stderr with the variable on is empty, want the debug lines")
	}
	if !strings.Contains(debugErr.String(), "debug: alicante 0.1.0-test: argv [help]") {
		t.Errorf("stderr %q does not carry the startup debug line", debugErr.String())
	}
}
