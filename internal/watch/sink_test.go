package watch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// The D6 doubles: webhook, telegram and ntfy against httptest servers on
// 127.0.0.1 (method, route, headers and body asserted); desktop with a fake
// notifier the injected plumbing runs; smtp against a minimal server. No
// test dials anything outside loopback.

// sinkEvent is the event the sink tests deliver.
func sinkEvent() Event {
	return Notice("vig-1", "notice", "Edicto de prueba", "https://example.invalid/edicto-1", noticeGoldenTime)
}

// TestWebhookSinkPostsTheEvent pins the webhook sink against an httptest
// double: POST, JSON body with the P-07 pair, no credential needed beyond
// the URL, and the closed failure without the variable.
func TestWebhookSinkPostsTheEvent(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotBody   []byte
		gotCT     string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotCT = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		gotBody = body
		w.WriteHeader(200)
	}))
	defer server.Close()

	e := sinkEvent()
	env := func(key string) string {
		if key == WebhookEnv {
			return server.URL + "/gancho"
		}
		return ""
	}

	// The typed sender: capture the request shape the sink builds and post
	// it through the server with http itself (the sender boundary).
	sink2 := &WebhookSink{
		Env: env,
		Send: func(_ context.Context, req httpx.Request) error {
			gotMethod = req.Method
			resp, err := http.Post(req.URL, req.ContentType, strings.NewReader(string(req.Body)))
			if err != nil {
				return err
			}
			resp.Body.Close()
			return nil
		},
	}
	if err := sink2.Deliver(context.Background(), e); err != nil {
		t.Fatalf("Deliver: %v", err)
	}
	if gotMethod != "POST" {
		t.Errorf("webhook method = %q, want POST", gotMethod)
	}
	if gotPath != "/gancho" {
		t.Errorf("webhook path = %q, want /gancho", gotPath)
	}
	var payload map[string]any
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("webhook body is not JSON: %v (%s)", err, gotBody)
	}
	if payload["title"] != e.Title || payload["url"] != e.URL {
		t.Errorf("webhook payload title/url = %v/%v, want %s/%s", payload["title"], payload["url"], e.Title, e.URL)
	}
	if !strings.Contains(gotCT, "application/json") {
		t.Errorf("webhook content type = %q, want application/json", gotCT)
	}

	// The closed failure (D3): without the variable, nothing is sent and the
	// exact sentence names the variable.
	emptyEnv := func(string) string { return "" }
	missed := 0
	sink3 := &WebhookSink{
		Env: emptyEnv,
		Send: func(_ context.Context, _ httpx.Request) error {
			missed++
			return nil
		},
	}
	err := sink3.Deliver(context.Background(), e)
	if err == nil {
		t.Fatal("Deliver without credential = nil, want the closed failure")
	}
	if !strings.Contains(err.Error(), WebhookEnv) || !strings.Contains(err.Error(), "No se envía nada") {
		t.Errorf("closed failure = %v, want the exact D3 sentence naming %s", err, WebhookEnv)
	}
	if missed != 0 {
		t.Errorf("the sender was called %d times without credential, want 0", missed)
	}
}

// TestTelegramSink pins the telegram sink: token + chat, POST to
// api.telegram.org, the P-07 text; both credentials fail closed.
func TestTelegramSink(t *testing.T) {
	var gotPath string
	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = body
		w.WriteHeader(200)
	}))
	defer server.Close()

	// The API host is fixed in production; the sender boundary lets the
	// test point the post at the loopback double.
	e := sinkEvent()
	sink := &TelegramSink{
		Env: func(key string) string {
			switch key {
			case TelegramTokenEnv:
				return "123:test-token"
			case TelegramChatEnv:
				return "42"
			}
			return ""
		},
		Send: func(_ context.Context, req httpx.Request) error {
			// The production URL must target the Telegram API host; the
			// test posts the same body to the loopback double.
			if !strings.HasPrefix(req.URL, telegramAPI+"/bot123:test-token/sendMessage") {
				return fmt.Errorf("telegram URL = %q, want the sendMessage call", req.URL)
			}
			resp, err := http.Post(server.URL+"/bot123/sendMessage", req.ContentType, strings.NewReader(string(req.Body)))
			if err != nil {
				return err
			}
			resp.Body.Close()
			gotPath = "/sendMessage"
			return nil
		},
	}
	if err := sink.Deliver(context.Background(), e); err != nil {
		t.Fatalf("Deliver: %v", err)
	}
	if gotPath != "/sendMessage" {
		t.Errorf("telegram path = %q, want /sendMessage", gotPath)
	}
	var payload map[string]string
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("telegram body is not JSON: %v", err)
	}
	if payload["chat_id"] != "42" {
		t.Errorf("telegram chat_id = %q, want 42", payload["chat_id"])
	}
	if payload["text"] != e.Title+"\n"+e.URL {
		t.Errorf("telegram text = %q, want title + newline + url", payload["text"])
	}

	// Each missing credential fails closed with its own name: with the
	// token present the chat is demanded, and with the chat present the
	// token is demanded.
	for _, envKey := range []string{TelegramTokenEnv, TelegramChatEnv} {
		envKey := envKey
		sinkMiss := &TelegramSink{
			Env: func(key string) string {
				if key != envKey {
					return "present"
				}
				return ""
			},
			Send: func(_ context.Context, _ httpx.Request) error { return nil },
		}
		err := sinkMiss.Deliver(context.Background(), e)
		if err == nil || !strings.Contains(err.Error(), envKey) || !strings.Contains(err.Error(), "No se envía nada") {
			t.Errorf("missing %s: error = %v, want the D3 sentence", envKey, err)
		}
	}
}

// TestNtfySink pins the ntfy sink: topic credential, default server, the
// title in the ntfy Title header and the URL as the body; a missing topic
// fails closed.
func TestNtfySink(t *testing.T) {
	var (
		gotTitle  string
		gotClick  string
		gotBody   []byte
		gotCT     string
		gotHeader map[string]string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTitle = r.Header.Get("Title")
		gotClick = r.Header.Get("Click")
		gotCT = r.Header.Get("Content-Type")
		if auth := r.Header.Get("Authorization"); auth != "" {
			gotHeader = map[string]string{"Authorization": auth}
		}
		body, _ := io.ReadAll(r.Body)
		gotBody = body
		w.WriteHeader(200)
	}))
	defer server.Close()

	e := sinkEvent()
	sink := &NtfySink{
		Env: func(key string) string {
			if key == NtfyTopicEnv {
				return "mi-tema"
			}
			return ""
		},
		Send: func(_ context.Context, req httpx.Request) error {
			// The production URL must be the default server + topic; the
			// test posts to the loopback double with the same headers.
			if !strings.HasPrefix(req.URL, NtfyDefaultServer+"/mi-tema") {
				return fmt.Errorf("ntfy URL = %q, want default server + topic", req.URL)
			}
			httpReq, err := http.NewRequest("POST", server.URL+"/mi-tema", strings.NewReader(string(req.Body)))
			if err != nil {
				return err
			}
			for k, v := range req.Headers {
				httpReq.Header.Set(k, v)
			}
			httpReq.Header.Set("Content-Type", req.ContentType)
			resp, err := http.DefaultClient.Do(httpReq)
			if err != nil {
				return err
			}
			resp.Body.Close()
			return nil
		},
	}
	if err := sink.Deliver(context.Background(), e); err != nil {
		t.Fatalf("Deliver: %v", err)
	}
	if gotTitle != e.Title {
		t.Errorf("ntfy Title header = %q, want %q", gotTitle, e.Title)
	}
	if gotClick != e.URL {
		t.Errorf("ntfy Click header = %q, want %q", gotClick, e.URL)
	}
	if string(gotBody) != e.URL {
		t.Errorf("ntfy body = %q, want the URL only (P-07)", gotBody)
	}
	if !strings.Contains(gotCT, "text/plain") {
		t.Errorf("ntfy content type = %q, want text/plain", gotCT)
	}
	if gotHeader["Authorization"] != "" {
		t.Errorf("ntfy sent an Authorization header without a token: %q", gotHeader["Authorization"])
	}

	// Missing topic fails closed.
	sinkMiss := &NtfySink{
		Env:  func(string) string { return "" },
		Send: func(_ context.Context, _ httpx.Request) error { return nil },
	}
	err := sinkMiss.Deliver(context.Background(), e)
	if err == nil || !strings.Contains(err.Error(), NtfyTopicEnv) || !strings.Contains(err.Error(), "No se envía nada") {
		t.Errorf("missing topic: error = %v, want the D3 sentence", err)
	}

	// The optional token rides the Authorization header.
	sinkToken := &NtfySink{
		Env: func(key string) string {
			switch key {
			case NtfyTopicEnv:
				return "mi-tema"
			case NtfyTokenEnv:
				return "tk-test"
			}
			return ""
		},
		Send: func(_ context.Context, req httpx.Request) error {
			if req.Headers["Authorization"] != "Bearer tk-test" {
				return fmt.Errorf("ntfy Authorization = %q, want Bearer token", req.Headers["Authorization"])
			}
			return nil
		},
	}
	if err := sinkToken.Deliver(context.Background(), e); err != nil {
		t.Errorf("Deliver with token: %v", err)
	}
}

// TestDesktopSinkFakeNotifier pins the desktop sink with the injected
// plumbing: the notifier of each OS is named, the args carry title and URL,
// and a missing notifier fails closed naming the binary.
func TestDesktopSinkFakeNotifier(t *testing.T) {
	e := sinkEvent()
	var (
		gotBinary string
		gotArgs   []string
	)
	cases := []struct {
		os      string
		binary  string
		wantSub string
	}{
		{"linux", "notify-send", "Edicto de prueba"},
		{"darwin", "osascript", "display notification"},
		{"windows", "powershell", "-Command"},
	}
	for _, c := range cases {
		gotBinary = ""
		gotArgs = nil
		sink := DesktopSink{
			OS: c.os,
			LookPath: func(binary string) (string, error) {
				if binary == c.binary {
					return "/usr/bin/" + c.binary, nil
				}
				return "", fmt.Errorf("not found")
			},
			RunCommand: func(path string, args []string) error {
				gotBinary = filepath.Base(path)
				gotArgs = args
				return nil
			},
		}
		if err := sink.Deliver(context.Background(), e); err != nil {
			t.Fatalf("%s: Deliver: %v", c.os, err)
		}
		if gotBinary != c.binary {
			t.Errorf("%s: notifier = %q, want %q", c.os, gotBinary, c.binary)
		}
		joined := strings.Join(gotArgs, " ")
		if !strings.Contains(joined, e.Title) || !strings.Contains(joined, e.URL) {
			t.Errorf("%s: notifier args %q do not carry title and URL", c.os, joined)
		}
		if c.os == "linux" {
			if len(gotArgs) < 2 || gotArgs[0] != "-a" {
				t.Errorf("linux: notify-send args = %v, want the app name flag first", gotArgs)
			}
		}
	}

	// Missing notifier: closed failure naming the binary.
	sink := DesktopSink{
		OS: "linux",
		LookPath: func(string) (string, error) {
			return "", fmt.Errorf("exec: not found")
		},
		RunCommand: func(string, []string) error { return nil },
	}
	err := sink.Deliver(context.Background(), e)
	if err == nil || !strings.Contains(err.Error(), "notify-send") {
		t.Errorf("missing notifier error = %v, want it to name notify-send", err)
	}

	// A failing notifier is a delivery failure, never a silent drop.
	sinkFail := DesktopSink{
		OS:         "linux",
		LookPath:   func(string) (string, error) { return "/usr/bin/notify-send", nil },
		RunCommand: func(string, []string) error { return fmt.Errorf("exit status 1") },
	}
	err = sinkFail.Deliver(context.Background(), e)
	if err == nil || !strings.Contains(err.Error(), "notify-send") {
		t.Errorf("failing notifier error = %v, want it to name the binary", err)
	}
}

// TestFileSinkJSONL pins the file sink: one JSON object per line, appended
// across deliveries, with a P-07 body and 0600 permissions.
func TestFileSinkJSONL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "avisos.jsonl")
	sink := FileSink{Path: path}
	e := sinkEvent()
	if err := sink.Deliver(context.Background(), e); err != nil {
		t.Fatalf("first Deliver: %v", err)
	}
	second := Notice("vig-1", "contracts", "Licitación de prueba", "https://example.invalid/t-1", noticeGoldenTime)
	if err := sink.Deliver(context.Background(), second); err != nil {
		t.Fatalf("second Deliver: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read sink file: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("sink file carries %d lines, want 2", len(lines))
	}
	var first map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("line 1 is not JSON: %v", err)
	}
	if first["title"] != e.Title || first["url"] != e.URL {
		t.Errorf("line 1 = %v, want the event", first)
	}
	// 0600 on the file nobody else may read. On Windows the POSIX bits do
	// not exist and access is governed by ACLs (the same rule config.Load
	// applies), so the assertion runs on POSIX only.
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat sink file: %v", err)
	}
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			t.Errorf("sink file permissions = %04o, want no group/world bits (0600)", perm)
		}
	}
}

// TestFileSinkEmptyPath pins the closed failure without a path: it is a
// missing credential (D3), so the answer names ALICANTE_WATCH_FILE and the
// use-case layer reports a usage error, not a source failure.
func TestFileSinkEmptyPath(t *testing.T) {
	sink := FileSink{}
	err := sink.Deliver(context.Background(), sinkEvent())
	if err == nil {
		t.Fatal("Deliver returned nil: a file sink without a path must fail closed")
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error = %T, want *watch.Error", err)
	}
	if e.Code != ErrMissingCredential {
		t.Errorf("code = %q, want %q", e.Code, ErrMissingCredential)
	}
	if !strings.Contains(e.Message, FileEnv) {
		t.Errorf("message %q does not name %s", e.Message, FileEnv)
	}
}

// TestStdoutSink pins the legible line of the stdout sink.
func TestStdoutSink(t *testing.T) {
	var buf strings.Builder
	sink := StdoutSink{Out: &buf}
	e := sinkEvent()
	if err := sink.Deliver(context.Background(), e); err != nil {
		t.Fatalf("Deliver: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, e.Title) || !strings.Contains(out, e.URL) {
		t.Errorf("stdout sink wrote %q, want title and URL", out)
	}
}

// TestHTTPSinksFailClosedWithoutTheirCredential pins D3 for the three HTTP
// sinks: without its variable the sink sends nothing and the answer names the
// exact variable that is missing, never a silent success (owner decision,
// WATCH-01 S6).
func TestHTTPSinksFailClosedWithoutTheirCredential(t *testing.T) {
	noEnv := func(string) string { return "" }
	webhook := NewWebhookSink(nil)
	webhook.Env = noEnv
	telegram := NewTelegramSink(nil)
	telegram.Env = noEnv
	ntfy := NewNtfySink(nil)
	ntfy.Env = noEnv

	cases := []struct {
		sink     string
		variable string
		deliver  func(context.Context, Event) error
	}{
		{"webhook", WebhookEnv, webhook.Deliver},
		{"telegram", TelegramTokenEnv, telegram.Deliver},
		{"ntfy", NtfyTopicEnv, ntfy.Deliver},
	}
	for _, tc := range cases {
		t.Run(tc.sink, func(t *testing.T) {
			err := tc.deliver(context.Background(), sinkEvent())
			if err == nil {
				t.Fatal("Deliver returned nil: a sink without its credential must fail closed")
			}
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("Deliver error = %T, want *watch.Error", err)
			}
			if e.Code != ErrMissingCredential {
				t.Errorf("code = %q, want %q", e.Code, ErrMissingCredential)
			}
			if !strings.Contains(e.Message, tc.variable) {
				t.Errorf("message %q does not name %s", e.Message, tc.variable)
			}
		})
	}
}

// TestDesktopArgsPerOS pins the shape of the notifier invocation on each
// operating system (JD-A-004): Windows takes one -Command script with the
// title and URL inside it (a second argument would be appended to the
// command and PowerShell would reject it), and that script fills the two
// text nodes of the toast template, so the notification is not empty.
func TestDesktopArgsPerOS(t *testing.T) {
	const title, url = "Edicto de prueba", "https://example.invalid/edicto"

	windows, ok := desktopFor("windows")
	if !ok {
		t.Fatal("windows has no desktop notifier")
	}
	args := windows.Args(title, url)
	if len(args) != 3 || args[0] != "-NoProfile" || args[1] != "-Command" {
		t.Fatalf("windows args = %q, want -NoProfile -Command <one script>", args)
	}
	script := args[2]
	for _, want := range []string{"ToastText02", "AppendChild", "GetElementsByTagName('text')[0]", "GetElementsByTagName('text')[1]", url, title} {
		if !strings.Contains(script, want) {
			t.Errorf("windows script does not contain %q", want)
		}
	}

	darwin, ok := desktopFor("darwin")
	if !ok {
		t.Fatal("darwin has no desktop notifier")
	}
	if got := darwin.Args(title, url); len(got) != 2 || got[0] != "-e" {
		t.Errorf("darwin args = %q, want -e <script>", got)
	} else if !strings.Contains(got[1], title) || !strings.Contains(got[1], url) {
		t.Errorf("darwin script %q does not carry the title and the URL", got[1])
	}

	linux, ok := desktopFor("linux")
	if !ok {
		t.Fatal("linux has no desktop notifier")
	}
	if got := linux.Args(title, url); len(got) != 4 || got[0] != "-a" || got[2] != title || got[3] != url {
		t.Errorf("linux args = %q, want -a alicante-cli <title> <url>", got)
	}
}

// TestPSSingleQuoteEscapesTheQuotes: the title and the URL land inside a
// PowerShell literal, so a quote becomes two and a line break never reaches
// the script.
func TestPSSingleQuoteEscapesTheQuotes(t *testing.T) {
	if got := psSingleQuote("O'Brien"); got != "'O''Brien'" {
		t.Errorf("psSingleQuote = %q, want the doubled quote", got)
	}
	if got := psSingleQuote("dos\nlineas"); strings.Contains(got, "\n") {
		t.Errorf("psSingleQuote = %q, want no line break", got)
	}
}
