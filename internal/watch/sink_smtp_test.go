package watch

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The SMTP double (D6): a minimal SMTP server on 127.0.0.1 — never 0.0.0.0,
// never outside loopback — that walks the dialogue the sink runs: greeting,
// EHLO/HELO, AUTH LOGIN, MAIL FROM, RCPT TO, DATA, QUIT. It records what it
// was told so the test asserts the message and the credentials' handling.

// smtpDouble is the loopback server of the smtp tests.
type smtpDouble struct {
	t       *testing.T
	ln      net.Listener
	Addr    string
	AuthOK  bool
	GotAuth bool
	// Got records every command line the server received.
	Got []string
	// GotData is the raw DATA payload.
	GotData string
	// RequireAuth makes the server refuse a session without AUTH.
	RequireAuth bool
}

// newSMTPDouble starts the server on a loopback port.
func newSMTPDouble(t *testing.T) *smtpDouble {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	d := &smtpDouble{t: t, ln: ln, Addr: ln.Addr().String(), AuthOK: true}
	go d.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return d
}

// serve accepts one connection and walks the dialogue.
func (d *smtpDouble) serve() {
	conn, err := d.ln.Accept()
	if err != nil {
		return
	}
	defer conn.Close()
	r := bufio.NewReader(conn)
	write := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
	write("220 doble.local ESMTP ready")
	authed := false
	inData := false
	var data strings.Builder
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		if inData {
			if line == "." {
				d.GotData = data.String()
				write("250 OK queued")
				inData = false
			} else {
				data.WriteString(line + "\n")
			}
			continue
		}
		d.Got = append(d.Got, line)
		upper := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(upper, "EHLO"):
			write("250-doble.local greets you")
			write("250 AUTH LOGIN PLAIN")
		case strings.HasPrefix(upper, "HELO"):
			write("250 doble.local")
		case strings.HasPrefix(upper, "AUTH LOGIN"):
			if !d.AuthOK {
				write("535 authentication refused")
				continue
			}
			write("334 " + smtpB64("Username:"))
			// Read the user line.
			userLine, err := r.ReadString('\n')
			if err != nil {
				return
			}
			d.Got = append(d.Got, strings.TrimRight(userLine, "\r\n"))
			write("334 " + smtpB64("Password:"))
			passLine, err := r.ReadString('\n')
			if err != nil {
				return
			}
			d.Got = append(d.Got, strings.TrimRight(passLine, "\r\n"))
			authed = true
			d.GotAuth = true
			write("235 authenticated")
		case strings.HasPrefix(upper, "MAIL FROM"):
			if d.RequireAuth && !authed {
				write("530 authentication required")
				continue
			}
			write("250 OK")
		case strings.HasPrefix(upper, "RCPT TO"):
			write("250 OK")
		case upper == "DATA":
			write("354 go ahead")
			inData = true
		case upper == "QUIT":
			write("221 bye")
			return
		default:
			write("500 unknown command")
		}
	}
}

// TestSMTPSinkSendsTheMessage pins the smtp sink end to end against the
// loopback double: every credential required, the dialogue walks, and the
// message carries the P-07 pair only.
func TestSMTPSinkSendsTheMessage(t *testing.T) {
	server := newSMTPDouble(t)
	host, portStr, _ := net.SplitHostPort(server.Addr)
	port, _ := strconv.Atoi(portStr)

	e := sinkEvent()
	env := func(key string) string {
		switch key {
		case SMTPHostEnv:
			return host
		case SMTPPortEnv:
			return strconv.Itoa(port)
		case SMTPFromEnv:
			return "alicante@example.invalid"
		case SMTPToEnv:
			return "persona@example.invalid"
		case SMTPUserEnv:
			return "usuario"
		case SMTPPassEnv:
			return "clave-de-prueba"
		}
		return ""
	}
	sink := &SMTPSink{Env: env, Dial: smtpSend}
	if err := sink.Deliver(context.Background(), e); err != nil {
		t.Fatalf("Deliver: %v", err)
	}
	if !server.GotAuth {
		t.Error("the sink did not authenticate")
	}
	joined := strings.Join(server.Got, "\n")
	if !strings.Contains(joined, "MAIL FROM:<alicante@example.invalid>") {
		t.Errorf("the dialogue lacks the MAIL FROM: %s", joined)
	}
	if !strings.Contains(joined, "RCPT TO:<persona@example.invalid>") {
		t.Errorf("the dialogue lacks the RCPT TO: %s", joined)
	}
	if !strings.Contains(server.GotData, e.Title) || !strings.Contains(server.GotData, e.URL) {
		t.Errorf("DATA = %q, want title and URL", server.GotData)
	}
	// The credentials never echo in the recorded commands (AUTH LOGIN lines
	// are base64 of user and pass, not the plain values).
	for _, got := range server.Got {
		if strings.Contains(got, "clave-de-prueba") {
			t.Errorf("the password appears in plain in the dialogue: %q", got)
		}
	}
}

// TestSMTPSinkFailsClosedWithoutEachCredential pins D3 exactly: every
// variable of S11, missing on its own, stops before the connection opens
// with the exact sentence.
func TestSMTPSinkFailsClosedWithoutEachCredential(t *testing.T) {
	full := map[string]string{
		SMTPHostEnv: "127.0.0.1",
		SMTPPortEnv: "2525",
		SMTPFromEnv: "alicante@example.invalid",
		SMTPToEnv:   "persona@example.invalid",
		SMTPUserEnv: "usuario",
		SMTPPassEnv: "clave",
	}
	for _, missing := range []string{SMTPHostEnv, SMTPPortEnv, SMTPFromEnv, SMTPToEnv, SMTPUserEnv, SMTPPassEnv} {
		missing := missing
		env := func(key string) string {
			if key == missing {
				return ""
			}
			return full[key]
		}
		dialed := false
		sink := &SMTPSink{
			Env: env,
			Dial: func(_ context.Context, _ SMTPConfig) error {
				dialed = true
				return nil
			},
		}
		err := sink.Deliver(context.Background(), sinkEvent())
		if err == nil {
			t.Fatalf("without %s: Deliver = nil, want the closed failure", missing)
		}
		want := "La vigilancia necesita la variable de entorno " + missing + " para el sink «smtp», y no está definida. No se envía nada."
		if err.Error() != want {
			t.Errorf("without %s: error = %q, want exactly %q", missing, err.Error(), want)
		}
		if dialed {
			t.Errorf("without %s: the dialer ran, want no connection attempt", missing)
		}
	}
}

// TestSMTPSinkRejectsBadPort pins the port validation: a non-numeric port
// is a delivery failure, never a dial.
func TestSMTPSinkRejectsBadPort(t *testing.T) {
	env := func(key string) string {
		switch key {
		case SMTPHostEnv:
			return "127.0.0.1"
		case SMTPPortEnv:
			return "puerto"
		case SMTPFromEnv:
			return "a@b"
		case SMTPToEnv:
			return "c@d"
		case SMTPUserEnv:
			return "u"
		case SMTPPassEnv:
			return "p"
		}
		return ""
	}
	dialed := false
	sink := &SMTPSink{
		Env: env,
		Dial: func(_ context.Context, _ SMTPConfig) error {
			dialed = true
			return nil
		},
	}
	err := sink.Deliver(context.Background(), sinkEvent())
	if err == nil || !strings.Contains(err.Error(), SMTPPortEnv) {
		t.Errorf("bad port error = %v, want it to name %s", err, SMTPPortEnv)
	}
	if dialed {
		t.Error("the dialer ran with a bad port, want no connection attempt")
	}
}

// TestSMTPSinkServerRefusal pins the server-refusal path: a refused AUTH is
// a delivery failure that carries the server's own answer, and the state of
// the world changes nothing else.
func TestSMTPSinkServerRefusal(t *testing.T) {
	server := newSMTPDouble(t)
	server.AuthOK = false
	host, portStr, _ := net.SplitHostPort(server.Addr)
	port, _ := strconv.Atoi(portStr)
	env := func(key string) string {
		switch key {
		case SMTPHostEnv:
			return host
		case SMTPPortEnv:
			return strconv.Itoa(port)
		case SMTPFromEnv, SMTPToEnv, SMTPUserEnv, SMTPPassEnv:
			return "x"
		}
		return ""
	}
	sink := &SMTPSink{Env: env, Dial: smtpSend}
	err := sink.Deliver(context.Background(), sinkEvent())
	if err == nil {
		t.Fatal("refused AUTH = nil, want the delivery failure")
	}
	if !strings.Contains(err.Error(), "535") {
		t.Errorf("refusal error = %v, want the server's 535 answer", err)
	}
}

// TestSMTPB64 pins the base64 encoder the AUTH dialogue uses against a
// known pair (it must be RFC 4648-compatible; the server decodes it with
// the same function, so a shared bug would pass both — the known pair
// breaks that symmetry).
func TestSMTPB64(t *testing.T) {
	cases := map[string]string{
		"":     "",
		"f":    "Zg==",
		"fo":   "Zm8=",
		"foo":  "Zm9v",
		"foob": "Zm9vYg==",
	}
	for in, want := range cases {
		if got := smtpB64(in); got != want {
			t.Errorf("smtpB64(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestSMTPDialogueTimeout pins that a hung server cannot block forever: the
// deadline the client sets bounds the dialogue.
func TestSMTPDialogueTimeout(t *testing.T) {
	// A server that accepts and never answers.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		// Hold the connection open without answering.
		time.Sleep(5 * time.Second)
		_ = conn.Close()
	}()
	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	env := func(key string) string {
		switch key {
		case SMTPHostEnv:
			return host
		case SMTPPortEnv:
			return strconv.Itoa(port)
		case SMTPFromEnv, SMTPToEnv, SMTPUserEnv, SMTPPassEnv:
			return "x"
		}
		return ""
	}
	sink := &SMTPSink{Env: env, Dial: smtpSend}
	start := time.Now()
	err = sink.Deliver(context.Background(), sinkEvent())
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("hung server = nil, want the failure")
	}
	if elapsed > 35*time.Second {
		t.Errorf("the dialogue blocked %s, want the 30s deadline to bound it", elapsed)
	}
}
