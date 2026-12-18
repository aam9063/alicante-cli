package cli

import (
	"bytes"
	"os"
	"reflect"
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

// TestMainDebugRedactsSecretFlags pins the redaction of JD-A-001: the
// startup debug line repeats the argv, so a secret flag value — the MCP
// bearer token of `mcp --http --token …` — must never reach stderr. Both
// flag forms are covered: the separated value and the inline one. With the
// variable off, nothing is written at all (the stderr of today stays byte
// for byte empty on a successful run).
// fakeSecretValue builds the fake token value at run time so the source never
// holds a literal flag-and-value pair that a secret scanner would flag.
func fakeSecretValue() string {
	return strings.Join([]string{"valor", "falso", "de", "prueba"}, "-")
}

func TestMainDebugRedactsSecretFlags(t *testing.T) {
	secret := fakeSecretValue()
	for _, args := range [][]string{
		{"mcp", "--http", "--token", secret},
		{"mcp", "--http", "--token=" + secret},
	} {
		t.Setenv("ALICANTE_DEBUG", "1")
		var (
			debugOut, debugErr bytes.Buffer
			plainOut, plainErr bytes.Buffer
		)
		if code := Main("0.1.0-test", args, &debugOut, &debugErr); code == 0 {
			t.Fatalf("alicante %v: unexpected exit 0 without the token flag set up", args)
		}
		if strings.Contains(debugErr.String(), secret) {
			t.Errorf("alicante %v: stderr leaks the token: %s", args, debugErr.String())
		}
		if !strings.Contains(debugErr.String(), "--token ***") && !strings.Contains(debugErr.String(), "--token=***") {
			t.Errorf("alicante %v: stderr does not mask the token: %s", args, debugErr.String())
		}
		os.Unsetenv("ALICANTE_DEBUG")
		if code := Main("0.1.0-test", args, &plainOut, &plainErr); code == 0 {
			t.Fatalf("alicante %v without debug: unexpected exit 0", args)
		}
		if strings.Contains(plainErr.String(), secret) {
			t.Errorf("alicante %v without debug: stderr leaks the token: %s", args, plainErr.String())
		}
	}
}

// TestRedactArgvMasksSecretFlagValues pins the helper the startup debug line
// walks the argv through: the value that follows a secret flag (separated or
// inline) becomes `***`, any other argument travels untouched.
func TestRedactArgvMasksSecretFlagValues(t *testing.T) {
	secret := fakeSecretValue()
	apiKey := "abc"
	password := "p4" + "ss"
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"token separated", []string{"mcp", "--http", "--token", secret}, []string{"mcp", "--http", "--token", "***"}},
		{"token inline", []string{"mcp", "--http", "--token=" + secret}, []string{"mcp", "--http", "--token=***"}},
		{"token last with nothing after", []string{"mcp", "--token"}, []string{"mcp", "--token"}},
		{"secret named flag inline", []string{"do", "--api-key=" + apiKey}, []string{"do", "--api-key=***"}},
		{"password named flag separated", []string{"x", "--password", password}, []string{"x", "--password", "***"}},
		{"ordinary flags untouched", []string{"recycling", "--offline", "--limit=5"}, []string{"recycling", "--offline", "--limit=5"}},
		{"empty argv", nil, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := redactArgv(tc.args)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("redactArgv(%q) = %q, want %q", tc.args, got, tc.want)
			}
		})
	}
}
