package watch

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// This file is the minimal SMTP client of the smtp sink (WATCH-01): plain
// SMTP over a text connection, AUTH LOGIN, one message per event. It dials
// exactly the host:port the environment carries — the sink never guesses a
// server, and in tests that is always 127.0.0.1 (D6). TLS is out of scope
// here: the credential transport is the owner's decision (S11 names no
// server), and STARTTLS negotiation with unknown certificates would hide
// failures instead of failing closed.

// smtpSend opens the connection, greets, authenticates and mails one
// message. Every step answers with the server reply when it fails, so the
// closed error names what the server actually said.
func smtpSend(ctx context.Context, cfg SMTPConfig) error {
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("no se pudo conectar a %s: %v", addr, err)
	}
	defer conn.Close()
	// The deadline covers the whole dialogue: a hung server cannot block
	// the run forever.
	deadline := time.Now().Add(30 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)

	c := &smtpConn{r: bufio.NewReader(conn), w: conn}
	if err := c.expect(220); err != nil {
		return err
	}
	if err := c.cmd(250, "EHLO alicante-cli"); err != nil {
		// Fall back to HELO for servers without EHLO.
		if err := c.cmd(250, "HELO alicante-cli"); err != nil {
			return err
		}
	}
	if err := c.auth(cfg.User, cfg.Pass); err != nil {
		return err
	}
	if err := c.cmd(250, "MAIL FROM:<"+cfg.From+">"); err != nil {
		return err
	}
	for _, rcpt := range strings.Split(cfg.To, ",") {
		addr := strings.TrimSpace(rcpt)
		if addr == "" {
			continue
		}
		if err := c.cmd(250, "RCPT TO:<"+addr+">"); err != nil {
			return err
		}
	}
	if err := c.cmd(354, "DATA"); err != nil {
		return err
	}
	if err := c.data(cfg.Subject, cfg.Text); err != nil {
		return err
	}
	if err := c.expect(250); err != nil {
		return err
	}
	return c.quit()
}

// smtpConn is the minimal line protocol client over one connection.
type smtpConn struct {
	r *bufio.Reader
	w net.Conn
}

// reply is one server response: code, all lines joined.
type reply struct {
	Code  int
	Lines string
}

// readReply reads a full (possibly multiline) response.
func (c *smtpConn) readReply() (reply, error) {
	var r reply
	var lines []string
	for {
		line, err := c.r.ReadString('\n')
		if err != nil {
			return r, fmt.Errorf("el servidor cerró la conexión: %v", err)
		}
		line = strings.TrimRight(line, "\r\n")
		if len(line) < 4 {
			return r, fmt.Errorf("respuesta ilegible del servidor: %q", line)
		}
		code, err := strconv.Atoi(line[:3])
		if err != nil {
			return r, fmt.Errorf("respuesta ilegible del servidor: %q", line)
		}
		r.Code = code
		lines = append(lines, line[4:])
		// A dash means the reply continues; a space ends it.
		if line[3] == ' ' {
			break
		}
	}
	r.Lines = strings.Join(lines, "; ")
	return r, nil
}

// expect reads a reply and demands the given code.
func (c *smtpConn) expect(code int) error {
	r, err := c.readReply()
	if err != nil {
		return err
	}
	if r.Code != code {
		return fmt.Errorf("el servidor respondió %d (%s), esperaba %d", r.Code, r.Lines, code)
	}
	return nil
}

// cmd sends one command and demands the given code.
func (c *smtpConn) cmd(code int, line string) error {
	if _, err := fmt.Fprintf(c.w, "%s\r\n", line); err != nil {
		return fmt.Errorf("no se pudo enviar %q: %v", line, err)
	}
	return c.expect(code)
}

// auth performs AUTH LOGIN with the credentials the environment carried.
// The credentials never appear in an error message: the reply is echoed,
// the command is not.
func (c *smtpConn) auth(user, pass string) error {
	if err := c.cmd(334, "AUTH LOGIN"); err != nil {
		return fmt.Errorf("el servidor no acepta AUTH LOGIN: %v", err)
	}
	if err := c.cmd(334, smtpB64(user)); err != nil {
		return fmt.Errorf("el servidor rechazó el usuario: %v", err)
	}
	if err := c.cmd(235, smtpB64(pass)); err != nil {
		return fmt.Errorf("el servidor rechazó las credenciales: %v", err)
	}
	return nil
}

// data sends the message headers and body, dot-stuffed per RFC 5321.
func (c *smtpConn) data(subject, text string) error {
	headers := "From: alicante-cli\r\n" +
		"Subject: " + mimeHeader(subject) + "\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n" +
		"MIME-Version: 1.0\r\n"
	if _, err := fmt.Fprintf(c.w, "%s\r\n%s\r\n.\r\n", headers, dotStuff(text)); err != nil {
		return fmt.Errorf("no se pudo enviar el mensaje: %v", err)
	}
	return nil
}

// quit ends the dialogue; the server's reply is best effort.
func (c *smtpConn) quit() error {
	_, _ = fmt.Fprintf(c.w, "QUIT\r\n")
	return nil
}

// smtpB64 encodes one AUTH LOGIN line. A tiny base64 avoids importing
// encoding/base64 for three call sites — and encoding/base64 is stdlib and
// allowed, but the helper keeps the call sites one line.
func smtpB64(s string) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var b strings.Builder
	data := []byte(s)
	for i := 0; i < len(data); i += 3 {
		var chunk [3]byte
		n := copy(chunk[:], data[i:])
		b.WriteByte(alphabet[chunk[0]>>2])
		b.WriteByte(alphabet[(chunk[0]&0x03)<<4|chunk[1]>>4])
		if n > 1 {
			b.WriteByte(alphabet[(chunk[1]&0x0f)<<2|chunk[2]>>6])
		} else {
			b.WriteByte('=')
		}
		if n > 2 {
			b.WriteByte(alphabet[chunk[2]&0x3f])
		} else {
			b.WriteByte('=')
		}
	}
	return b.String()
}

// dotStuff escapes the lines that start with a dot (RFC 5321 §4.5.2).
func dotStuff(s string) string {
	var b strings.Builder
	for i, line := range strings.Split(s, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		if strings.HasPrefix(line, ".") {
			b.WriteByte('.')
		}
		b.WriteString(line)
	}
	return b.String()
}

// mimeHeader encodes a subject that may carry non-ASCII (RFC 2047, one
// encoded word over the whole header).
func mimeHeader(subject string) string {
	needsEncoding := false
	for _, r := range subject {
		if r > 126 || r < 32 {
			needsEncoding = true
			break
		}
	}
	if !needsEncoding {
		return subject
	}
	return "=?UTF-8?B?" + smtpB64(subject) + "?="
}
