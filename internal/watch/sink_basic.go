package watch

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// This file holds the sinks that need no HTTP (WATCH-01): the JSONL file,
// stdout and the desktop notification of the three OS families (S6). Every
// sink receives the same P-07 event and never invents content.

// KnownSinks lists the sink vocabulary of §5.3 + S6 in a stable order.
func KnownSinks() []string {
	return []string{"file", "stdout", "desktop", "smtp", "telegram", "ntfy", "webhook"}
}

// IsKnownSink reports whether name is a sink of the vocabulary.
func IsKnownSink(name string) bool {
	for _, s := range KnownSinks() {
		if s == name {
			return true
		}
	}
	return false
}

// FileEnv is the environment variable the file sink takes its path from
// when `watch add` did not pin one: the JSONL file the events append to.
const FileEnv = "ALICANTE_WATCH_FILE"

// FileSink appends one JSON line per event to a file. The file lives where
// the person points it; the parent directory is created 0700 when missing
// (P-07: the file holds what the sources published, and nobody else should
// read it). A relative path is resolved by the caller: the config stores
// what the person typed.
type FileSink struct {
	Path string
}

// Deliver appends the event as one JSON object plus newline (JSONL). An
// unwritable path fails closed with the detail.
func (s FileSink) Deliver(_ context.Context, e Event) error {
	if s.Path == "" {
		// D3: the file sink needs a destination, and the answer names the
		// variable that carries it, like every credential-dependent sink.
		return missingCredential(FileEnv, "file")
	}
	if dir := filepath.Dir(s.Path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return delivery("file", fmt.Sprintf("no se pudo crear la carpeta %s: %v.", dir, err))
		}
	}
	f, err := os.OpenFile(s.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return delivery("file", fmt.Sprintf("no se pudo abrir %s: %v.", s.Path, err))
	}
	defer f.Close()
	line, err := json.Marshal(e)
	if err != nil {
		return delivery("file", fmt.Sprintf("no se pudo serializar el aviso: %v.", err))
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		return delivery("file", fmt.Sprintf("no se pudo escribir en %s: %v.", s.Path, err))
	}
	return nil
}

// StdoutSink prints one legible line per event to the writer it is given
// (the run command wires stdout; a test wires a buffer). Diagnostics never
// ride this sink: it is itself the result channel.
type StdoutSink struct {
	Out io.Writer
}

// Deliver writes the event as one line: title — URL (watch, kind).
func (s StdoutSink) Deliver(_ context.Context, e Event) error {
	if s.Out == nil {
		return delivery("stdout", "el sink no tiene escritor conectado.")
	}
	_, err := fmt.Fprintf(s.Out, "%s\n  %s\n", e.Title, e.URL)
	return err
}

// desktopCommands maps the OS to the notifier binary and how it takes the
// title and URL (S6: notify-send, osascript, PowerShell/toast).
type desktopCommand struct {
	// Binary is the notifier the PATH must carry.
	Binary string
	// Args builds the invocation: title first, then URL (both sinks show
	// the pair).
	Args func(title, url string) []string
}

// psSingleQuote renders s as a PowerShell single-quoted literal: the quotes
// are doubled and a control character never reaches the script.
func psSingleQuote(s string) string {
	s = strings.ReplaceAll(s, "'", "''")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return "'" + s + "'"
}

// desktopFor returns the notifier of the running OS.
func desktopFor(goos string) (desktopCommand, bool) {
	switch goos {
	case "windows":
		// PowerShell with one -Command script: title and URL are interpolated
		// inside it (a second argument would be appended to the command and
		// PowerShell rejects it) and the script fills the two text nodes of
		// the ToastText02 template, so the toast is not empty.
		return desktopCommand{
			Binary: "powershell",
			Args: func(title, url string) []string {
				script := fmt.Sprintf(
					"$t=[Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02);"+
						"$t.GetElementsByTagName('text')[0].AppendChild($t.CreateTextNode(%s))>$null;"+
						"$t.GetElementsByTagName('text')[1].AppendChild($t.CreateTextNode(%s))>$null;"+
						"[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('alicante-cli').Show([Windows.UI.Notifications.ToastNotification]::new($t))",
					psSingleQuote(title), psSingleQuote(url))
				return []string{"-NoProfile", "-Command", script}
			},
		}, true
	case "darwin":
		return desktopCommand{
			Binary: "osascript",
			Args: func(title, url string) []string {
				script := fmt.Sprintf("display notification %q with title %q", url, title)
				return []string{"-e", script}
			},
		}, true
	default:
		return desktopCommand{
			Binary: "notify-send",
			Args: func(title, url string) []string {
				return []string{"-a", "alicante-cli", title, url}
			},
		}, true
	}
}

// DesktopSink notifies the OS desktop of the machine that runs `watch run`.
// It finds the notifier in the PATH (notify-send on Linux and friends,
// osascript on macOS, powershell on Windows); a missing notifier is a
// closed failure that names the binary and the OS, never a silent drop.
// The exec plumbing is injected (Execer) so tests drive a fake notifier
// from the PATH without leaving loopback or launching a real window (D6).
type DesktopSink struct {
	// OS is runtime.GOOS, injected.
	OS string
	// LookPath resolves the notifier binary (os.Executable's PATH walk).
	LookPath func(binary string) (string, error)
	// RunCommand runs the notifier with its arguments.
	RunCommand func(path string, args []string) error
}

// NewDesktopSink builds the production desktop sink over the real exec
// plumbing of the running OS.
func NewDesktopSink() DesktopSink {
	return DesktopSink{
		OS: runtime.GOOS,
		LookPath: func(binary string) (string, error) {
			return exec.LookPath(binary)
		},
		RunCommand: func(path string, args []string) error {
			cmd := exec.Command(path, args...)
			cmd.Stdout = nil
			cmd.Stderr = nil
			return cmd.Run()
		},
	}
}

// Deliver runs the notifier; the exec plumbing is injected, so the test
// fake never leaves loopback and a real window never opens in CI.
func (s DesktopSink) Deliver(ctx context.Context, e Event) error {
	cmd, ok := desktopFor(s.OS)
	if !ok {
		return delivery("desktop", fmt.Sprintf("el sistema operativo %q no tiene notificador conocido.", s.OS))
	}
	path, err := s.LookPath(cmd.Binary)
	if err != nil {
		return delivery("desktop", fmt.Sprintf("no se encontró %s en el PATH: instálalo para recibir avisos en el escritorio de %s.", cmd.Binary, s.OS))
	}
	if err := s.RunCommand(path, cmd.Args(e.Title, e.URL)); err != nil {
		return delivery("desktop", fmt.Sprintf("%s terminó con error: %v.", cmd.Binary, err))
	}
	return nil
}
