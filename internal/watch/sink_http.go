package watch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// This file holds the HTTP sinks (WATCH-01): webhook, telegram and ntfy.
// They build their load as pure data — URL, headers, body — and hand it to
// httpx.Request, which owns the network stack (D1: the one pinned exception
// to only-source-imports-httpx). The credentials come from the environment
// (S11) and a missing one fails closed with the exact D3 sentence: the
// variable is named, and nothing is sent through any other channel.

// envLookup is the environment read, injectable for tests (D6: tests set
// the variables themselves, never real credentials).
type envLookup func(key string) string

// osEnv is the production lookup.
func osEnv(key string) string { return os.Getenv(key) }

// httpSender sends one prepared httpx.Request. The app layer wires the real
// httpx client; the tests wire a recorder against httptest (D6). The sender
// owns no retry policy of its own: httpx never retries a POST (P-06/P-11).
type httpSender func(ctx context.Context, req httpx.Request) error

// defaultHTTPClient builds the client the HTTP sinks use when the caller
// passes none: a short timeout, because a sink that hangs must not block the
// run, and httpx never retries a POST (P-06/P-11). It lives here, with the
// sinks, because internal/watch is the one pinned httpx allowance (D1).
func defaultHTTPClient() *httpx.Client {
	return httpx.New(httpx.Options{Version: "dev", Timeout: 15 * time.Second})
}

// httpClientSender is the production sender over one httpx client.
func httpClientSender(client *httpx.Client) httpSender {
	return func(ctx context.Context, req httpx.Request) error {
		_, err := client.Fetch(ctx, req)
		return err
	}
}

// allowedHostOf extracts the host (and, when present, the port) of one URL
// for the request allowlist: the sink may only dial its own host, never a
// redirect away from it.
func allowedHostOf(rawURL string) []string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	if u.Port() != "" {
		return []string{u.Hostname() + ":" + u.Port()}
	}
	return []string{u.Hostname()}
}

// jsonBody marshals one value without HTML escaping, so titles with «&»
// stay readable on the wire.
func jsonBody(v any) ([]byte, error) {
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return []byte(strings.TrimRight(buf.String(), "\n")), nil
}

// WebhookEnv is the environment variable of the generic webhook sink (S11).
const WebhookEnv = "ALICANTE_WATCH_WEBHOOK_URL"

// WebhookSink posts one JSON object per event to the URL the environment
// carries. The URL is the credential: without it the sink fails closed (D3)
// and nothing is sent.
type WebhookSink struct {
	Env    envLookup
	Send   httpSender
	Client *httpx.Client
}

// NewWebhookSink builds the production webhook sink over one httpx client.
func NewWebhookSink(client *httpx.Client) *WebhookSink {
	if client == nil {
		client = defaultHTTPClient()
	}
	return &WebhookSink{Env: osEnv, Send: httpClientSender(client), Client: client}
}

// eventPayload is the JSON body every HTTP sink posts: the P-07 event and
// nothing else.
type eventPayload struct {
	WatchID  string `json:"watch_id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	ServedAt string `json:"served_at"`
}

// payloadOf renders the event for the wire.
func payloadOf(e Event) eventPayload {
	return eventPayload{
		WatchID:  e.WatchID,
		Type:     string(e.Kind),
		Title:    e.Title,
		URL:      e.URL,
		ServedAt: e.ServedAt.Format(time.RFC3339),
	}
}

// Deliver posts the event JSON to the webhook URL. The request never
// retries, never follows a redirect away from its host and never carries a
// credential: the webhook URL is read from the environment at delivery time
// (S11: no credential is assumed).
func (s *WebhookSink) Deliver(ctx context.Context, e Event) error {
	rawURL := strings.TrimSpace(s.Env(WebhookEnv))
	if rawURL == "" {
		return missingCredential(WebhookEnv, "webhook")
	}
	body, err := jsonBody(payloadOf(e))
	if err != nil {
		return delivery("webhook", fmt.Sprintf("no se pudo serializar el aviso: %v.", err))
	}
	req := httpx.Request{
		Source:       "watch-webhook",
		URL:          rawURL,
		Method:       "POST",
		Body:         body,
		ContentType:  "application/json",
		AllowedHosts: allowedHostOf(rawURL),
	}
	if err := s.Send(ctx, req); err != nil {
		return delivery("webhook", err.Error())
	}
	return nil
}

// Telegram credentials (S11).
const (
	TelegramTokenEnv = "ALICANTE_WATCH_TELEGRAM_TOKEN"
	TelegramChatEnv  = "ALICANTE_WATCH_TELEGRAM_CHAT"
)

// telegramAPI is the base URL of the Bot API.
const telegramAPI = "https://api.telegram.org"

// TelegramSink sends one message per event with the Bot API sendMessage.
// Both the token and the chat id are credentials: either missing fails
// closed (D3) naming the variable.
type TelegramSink struct {
	Env    envLookup
	Send   httpSender
	Client *httpx.Client
}

// NewTelegramSink builds the production Telegram sink.
func NewTelegramSink(client *httpx.Client) *TelegramSink {
	if client == nil {
		client = defaultHTTPClient()
	}
	return &TelegramSink{Env: osEnv, Send: httpClientSender(client), Client: client}
}

// Deliver posts the sendMessage call: text is title and URL, one line each
// (P-07: nothing else of the source travels).
func (s *TelegramSink) Deliver(ctx context.Context, e Event) error {
	token := strings.TrimSpace(s.Env(TelegramTokenEnv))
	if token == "" {
		return missingCredential(TelegramTokenEnv, "telegram")
	}
	chat := strings.TrimSpace(s.Env(TelegramChatEnv))
	if chat == "" {
		return missingCredential(TelegramChatEnv, "telegram")
	}
	text := e.Title + "\n" + e.URL
	body, err := jsonBody(map[string]string{
		"chat_id": chat,
		"text":    text,
	})
	if err != nil {
		return delivery("telegram", fmt.Sprintf("no se pudo serializar el aviso: %v.", err))
	}
	req := httpx.Request{
		Source:       "watch-telegram",
		URL:          telegramAPI + "/bot" + token + "/sendMessage",
		Method:       "POST",
		Body:         body,
		ContentType:  "application/json",
		AllowedHosts: allowedHostOf(telegramAPI),
	}
	if err := s.Send(ctx, req); err != nil {
		return delivery("telegram", err.Error())
	}
	return nil
}

// ntfy credentials (S11): the topic is required, the server and the token
// are optional with their documented defaults.
const (
	NtfyTopicEnv  = "ALICANTE_WATCH_NTFY_TOPIC"
	NtfyServerEnv = "ALICANTE_WATCH_NTFY_SERVER"
	NtfyTokenEnv  = "ALICANTE_WATCH_NTFY_TOKEN"
)

// NtfyDefaultServer is the public server the topic publishes to when the
// environment names none.
const NtfyDefaultServer = "https://ntfy.sh"

// NtfySink publishes one message per event to an ntfy topic (§5.3). The
// topic is the credential: without it the sink fails closed (D3). The
// server and the token are optional (S11).
type NtfySink struct {
	Env    envLookup
	Send   httpSender
	Client *httpx.Client
}

// NewNtfySink builds the production ntfy sink.
func NewNtfySink(client *httpx.Client) *NtfySink {
	if client == nil {
		client = defaultHTTPClient()
	}
	return &NtfySink{Env: osEnv, Send: httpClientSender(client), Client: client}
}

// Deliver PUTs the event: the title rides the ntfy Title header, the URL
// the Click header, and the body is the URL itself — the channel shows a
// notification the person can tap to the official source. Nothing of the
// source body travels (P-07).
func (s *NtfySink) Deliver(ctx context.Context, e Event) error {
	topic := strings.TrimSpace(s.Env(NtfyTopicEnv))
	if topic == "" {
		return missingCredential(NtfyTopicEnv, "ntfy")
	}
	if strings.ContainsAny(topic, "/?#") {
		return delivery("ntfy", fmt.Sprintf("el tema %q no es un tema válido: usa un nombre simple, sin barras.", topic))
	}
	server := strings.TrimSpace(s.Env(NtfyServerEnv))
	if server == "" {
		server = NtfyDefaultServer
	}
	server = strings.TrimRight(server, "/")
	reqURL := server + "/" + url.PathEscape(topic)
	body := []byte(e.URL)
	req := httpx.Request{
		Source:      "watch-ntfy",
		URL:         reqURL,
		Method:      "POST",
		Body:        body,
		ContentType: "text/plain; charset=utf-8",
		Headers: map[string]string{
			"Title": e.Title,
			"Click": e.URL,
			"Tags":  "alicante",
		},
		AllowedHosts: allowedHostOf(reqURL),
	}
	if token := strings.TrimSpace(s.Env(NtfyTokenEnv)); token != "" {
		req.Headers["Authorization"] = "Bearer " + token
	}
	if err := s.Send(ctx, req); err != nil {
		return delivery("ntfy", err.Error())
	}
	return nil
}

// SMTP credentials (S11): every one is required for the sink to send.
const (
	SMTPHostEnv = "ALICANTE_WATCH_SMTP_HOST"
	SMTPPortEnv = "ALICANTE_WATCH_SMTP_PORT"
	SMTPFromEnv = "ALICANTE_WATCH_SMTP_FROM"
	SMTPToEnv   = "ALICANTE_WATCH_SMTP_TO"
	SMTPUserEnv = "ALICANTE_WATCH_SMTP_USER"
	SMTPPassEnv = "ALICANTE_WATCH_SMTP_PASS"
)

// SMTPDialer opens the mail connection: host, port, credentials, from, to.
// internal/watch imports no net/smtp directly beyond what the dialer needs:
// the connection itself is the minimal SMTP client below (net/textproto
// over a loopback-capable dialer), kept here so the package stays the only
// sink owner and the tests can double it (D6).
type SMTPDialer func(ctx context.Context, cfg SMTPConfig) error

// SMTPConfig is the resolved mail configuration the dialer receives.
type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
	To   string
	// Subject, Text are the message content.
	Subject string
	Text    string
}

// SMTPSink sends one mail per event. Every variable of S11 is required:
// host, port, from and to fail closed naming the variable (D3, the exact
// sentence of D3 uses SMTP_HOST as its example); user and pass fail closed
// the same way when the server needs them — the sink cannot know, so it
// requires them always: no credential is assumed (S11).
type SMTPSink struct {
	Env  envLookup
	Dial SMTPDialer
}

// NewSMTPSink builds the production SMTP sink with the real dialer.
func NewSMTPSink() *SMTPSink {
	return &SMTPSink{Env: osEnv, Dial: smtpSend}
}

// envMissing returns the first unset variable of the list.
func (s *SMTPSink) envMissing(names ...string) (string, bool) {
	for _, n := range names {
		if strings.TrimSpace(s.Env(n)) == "" {
			return n, true
		}
	}
	return "", false
}

// Deliver mails the event: subject is the title, body is title + URL (P-07
// pair only). Every prerequisite is checked before the connection opens, so
// a missing credential never reaches the network.
func (s *SMTPSink) Deliver(ctx context.Context, e Event) error {
	if variable, missing := s.envMissing(SMTPHostEnv, SMTPPortEnv, SMTPFromEnv, SMTPToEnv, SMTPUserEnv, SMTPPassEnv); missing {
		return missingCredential(variable, "smtp")
	}
	port, err := strconv.Atoi(strings.TrimSpace(s.Env(SMTPPortEnv)))
	if err != nil || port <= 0 || port > 65535 {
		return delivery("smtp", fmt.Sprintf("la variable %s no lleva un puerto válido: usa un número entre 1 y 65535.", SMTPPortEnv))
	}
	cfg := SMTPConfig{
		Host: strings.TrimSpace(s.Env(SMTPHostEnv)),
		Port: port,
		User: strings.TrimSpace(s.Env(SMTPUserEnv)),
		Pass: s.Env(SMTPPassEnv),
		From: strings.TrimSpace(s.Env(SMTPFromEnv)),
		To:   strings.TrimSpace(s.Env(SMTPToEnv)),
		// The P-07 pair: the subject is the trimmed title, the body is the
		// title and the URL, nothing else of the source.
		Subject: e.Title,
		Text:    e.Title + "\n" + e.URL,
	}
	if err := s.Dial(ctx, cfg); err != nil {
		return delivery("smtp", err.Error())
	}
	return nil
}
