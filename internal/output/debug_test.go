package output

import (
	"io"
	"os"
	"strings"
	"testing"
)

// The debug log of AGENTS.md §2 (DEUDA-01 S1): `ALICANTE_DEBUG=1` writes
// diagnostic lines to stderr and never to stdout; with the variable unset
// — or with any value that is not 1 or true — nothing is written at all.

// captureStderrAndStdout swaps both process streams for pipes, runs the
// given function and returns what each stream received. Debugf writes to
// the process stderr, so the test observes the real bytes the run would
// produce.
func captureStderrAndStdout(t *testing.T, run func()) (stderr, stdout string) {
	t.Helper()
	stderrR, stderrW, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe (stderr): %v", err)
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe (stdout): %v", err)
	}
	oldErr, oldOut := os.Stderr, os.Stdout
	os.Stderr, os.Stdout = stderrW, stdoutW
	defer func() {
		os.Stderr, os.Stdout = oldErr, oldOut
	}()
	run()
	_ = stderrW.Close()
	_ = stdoutW.Close()
	errBytes, _ := io.ReadAll(stderrR)
	outBytes, _ := io.ReadAll(stdoutR)
	return string(errBytes), string(outBytes)
}

// TestDebugEnabledParsesTheVariable pins the values that count as enabled:
// 1 and true (case-insensitive); everything else — unset, 0, false, yes, 2 —
// is off.
func TestDebugEnabledParsesTheVariable(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"1", true},
		{"true", true},
		{"TRUE", true},
		{"True", true},
		{"", false},
		{"0", false},
		{"false", false},
		{"FALSE", false},
		{"yes", false},
		{"2", false},
		{" true ", false},
	} {
		t.Setenv(debugEnvVar, tc.value)
		if got := DebugEnabled(); got != tc.want {
			t.Errorf("DebugEnabled with ALICANTE_DEBUG=%q = %v, want %v", tc.value, got, tc.want)
		}
	}
	// Unset means off.
	os.Unsetenv(debugEnvVar)
	if DebugEnabled() {
		t.Error("DebugEnabled with the variable unset = true, want false")
	}
}

// TestDebugfWritesStderrOnlyWhenEnabled: with the variable on the line
// reaches stderr with the debug prefix; with it unset not a single byte
// reaches stderr, and stdout never receives anything in either case (S1,
// S8: stdout carries the result alone).
func TestDebugfWritesStderrOnlyWhenEnabled(t *testing.T) {
	t.Setenv(debugEnvVar, "1")
	stderr, stdout := captureStderrAndStdout(t, func() {
		Debugf("ruta de datos %s", "/tmp/datos")
	})
	if !strings.Contains(stderr, "debug: ruta de datos /tmp/datos\n") {
		t.Errorf("stderr %q does not carry the debug line", stderr)
	}
	if stdout != "" {
		t.Errorf("stdout %q received bytes, want none ever", stdout)
	}

	os.Unsetenv(debugEnvVar)
	stderr, stdout = captureStderrAndStdout(t, func() {
		Debugf("ruta de datos %s", "/tmp/datos")
	})
	if stderr != "" {
		t.Errorf("stderr %q received bytes with the variable off, want none", stderr)
	}
	if stdout != "" {
		t.Errorf("stdout %q received bytes, want none ever", stdout)
	}
}

// TestDebugfAddsTheNewline pins the Warnf convention: a format without a
// trailing newline still produces one line.
func TestDebugfAddsTheNewline(t *testing.T) {
	t.Setenv(debugEnvVar, "1")
	stderr, _ := captureStderrAndStdout(t, func() {
		Debugf("sin salto")
	})
	if stderr != "debug: sin salto\n" {
		t.Errorf("stderr = %q, want exactly one line", stderr)
	}
}
