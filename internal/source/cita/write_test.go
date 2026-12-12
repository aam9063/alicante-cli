package cita

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// This file is the safety net of CITA-03: the fact that a simulation never
// puts a write on the wire is proven with a server that FAILS the test if it
// ever receives one. No test in this repository ever writes to the real
// citaprevia (AGENTS.md §2, L2 of the task): the servers here are loopback
// fakes and the bodies they answer are synthetic, because the real answers of
// the three write endpoints are unobserved.

// writeRefusingServer answers the reads of the source and fails the test if a
// write ever arrives.
func writeRefusingServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			t.Errorf("a write reached the network: %s %s (%s)", r.Method, r.URL.Path, "this test exists to prove that it never does")
			w.WriteHeader(http.StatusTeapot)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestBookingWithoutConfirmPutsNothingOnTheWire: the simulation of a booking
// returns the body it would send and never sends it (§5.1, T5).
func TestBookingWithoutConfirmPutsNothingOnTheWire(t *testing.T) {
	c := newTestClient(t, writeRefusingServer(t).URL)
	res, err := c.Booking(context.Background(), BookingRequest{
		AreaID: "R", QueueID: "A", Date: model.NewDate(2026, 12, 12), Time: "09:00",
		Person: Person{Document: "12345678Z", DocumentType: DocumentNIF, GivenName: "Ana", FamilyName: "Pérez"},
	}, ConfirmQuery{})
	if err != nil {
		t.Fatalf("Booking (simulation): %v", err)
	}
	if res.Sent {
		t.Error("the simulation reported a sent booking")
	}
	if res.Body.AreaID != "R" || res.Body.QueueID != "A" || res.Body.Date != "2026-12-12" || res.Body.Time != "09:00" {
		t.Errorf("the simulated body %+v does not carry the request", res.Body)
	}
	if res.Body.DocumentType != "1" {
		t.Errorf("tipoDocumento %q, want the id 1 of NIF (SPIKE-01 §3.3)", res.Body.DocumentType)
	}
}

// TestCancellationWithoutConfirmPutsNothingOnTheWire: same rule for the
// cancellation.
func TestCancellationWithoutConfirmPutsNothingOnTheWire(t *testing.T) {
	c := newTestClient(t, writeRefusingServer(t).URL)
	res, err := c.Cancellation(context.Background(), CancelRequest{
		Code: "202612120900R1", Document: "12345678Z", Type: DocumentNIF,
	}, ConfirmQuery{})
	if err != nil {
		t.Fatalf("Cancellation (simulation): %v", err)
	}
	if res.Sent || res.Body.Code != "202612120900R1" || res.Body.IdentDocument != "12345678Z" {
		t.Fatalf("the simulated cancellation %+v", res)
	}
}

// TestBookingConfirmedSendsTheDocumentedBodyOnce: with Confirm there is
// exactly one POST, its body has the field names of the captured bundle
// (S8), and a repeated call is a second deliberate request, never a retry of
// the first (so one call is one POST).
func TestBookingConfirmedSendsTheDocumentedBodyOnce(t *testing.T) {
	var posts []string
	var bodies []WriteBody
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/crear-cita-previa" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("reading the body: %v", err)
		}
		var body WriteBody
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("the sent body is not the documented JSON: %v (%s)", err, raw)
		}
		posts = append(posts, r.URL.Path)
		bodies = append(bodies, body)
		w.Header().Set("Content-Type", "application/json")
		// A synthetic answer: the real one is unobserved (L2).
		_, _ = w.Write([]byte(`{"codCita":"202612120900R1","idServicio":"R","idCola":"A","fecha":"2026-12-12","hora":"09:00","estado":"confirmada","documento":"12345678Z"}`))
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL)
	res, err := c.Booking(context.Background(), BookingRequest{
		AreaID: "R", QueueID: "A", Date: model.NewDate(2026, 12, 12), Time: "09:00",
		Person: Person{
			Document: "12345678Z", DocumentType: DocumentNIF, GivenName: "Ana",
			FamilyName: "Pérez", SecondFamily: "Gómez", Phone: "965123123",
			Email: "ana@ejemplo.es", Reason: "empadronamiento",
		},
	}, ConfirmQuery{Confirm: true})
	if err != nil {
		t.Fatalf("Booking (confirm): %v", err)
	}
	if len(posts) != 1 {
		t.Fatalf("the confirmed booking sent %d requests, want exactly one", len(posts))
	}
	sent := bodies[0]
	// The field names are the ones of testdata/cita/chunk-QQCODXCQ.js.
	if sent.AreaID != "R" || sent.QueueID != "A" || sent.Date != "2026-12-12" || sent.Time != "09:00" {
		t.Errorf("the body %+v does not carry the slot", sent)
	}
	if sent.Document != "12345678Z" || sent.DocumentType != "1" {
		t.Errorf("the body %+v does not carry the document and its kind", sent)
	}
	if sent.GivenName != "Ana" || sent.FamilyName != "Pérez" || sent.SecondFamily != "Gómez" {
		t.Errorf("the body %+v does not carry the name", sent)
	}
	if sent.Reason != "empadronamiento" {
		t.Errorf("the body %+v lost the motive", sent)
	}
	if !res.Sent {
		t.Error("the confirmed booking did not report being sent")
	}
	if res.Cita.Code == nil || *res.Cita.Code != "202612120900R1" {
		t.Errorf("the answer cita %+v did not keep the code", res.Cita)
	}
	if res.Cita.DocumentMasked == nil || *res.Cita.DocumentMasked != "***678Z*" {
		t.Errorf("the answer echoes the document as %v, want the mask (P-07)", res.Cita.DocumentMasked)
	}
}

// TestShowSendsTheDocumentInTheQueryAndMasksTheAnswer: the consultation is a
// GET with the triple the endpoint documents, and the document never comes
// back in clear.
func TestShowSendsTheDocumentInTheQueryAndMasksTheAnswer(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/consultar-cita-previa" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"codCita":"202612120900R1","estado":"confirmada"}`))
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL)
	res, err := c.Show(context.Background(), ConsultRequest{Code: "202612120900R1", Document: "12345678Z", Type: DocumentNIF}, Query{})
	if err != nil {
		t.Fatalf("Show: %v", err)
	}
	for _, want := range []string{"codigoCita=202612120900R1", "tipoDocumento=1", "documentoIdentidad=12345678Z"} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("the query %q does not carry %q", gotQuery, want)
		}
	}
	if res.Cita.Status == nil || *res.Cita.Status != "confirmada" {
		t.Errorf("the answer cita %+v lost the status", res.Cita)
	}
}

// TestConfirmedBookingWithUnreadableBodySaysItWasSent (review CITA-03,
// JD-B-005): once the POST was sent, an answer nobody can read — empty or
// not an object — can never read as a silent success: the error says the
// write left the process, that --confirm must not be repeated (a second
// booking could double), and that `cita ver` tells the result.
func TestConfirmedBookingWithUnreadableBodySaysItWasSent(t *testing.T) {
	for _, tc := range []struct {
		name string
		body []byte
	}{
		{name: "empty body", body: nil},
		{name: "blank body", body: []byte("   ")},
		{name: "not an object", body: []byte(`<html>sala de espera</html>`)},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(tc.body)
		}))
		t.Cleanup(srv.Close)
		c := newTestClient(t, srv.URL)
		_, err := c.Booking(context.Background(), BookingRequest{
			AreaID: "R", QueueID: "A", Date: model.NewDate(2026, 12, 12), Time: "09:00",
			Person: Person{Document: "12345678Z", DocumentType: DocumentNIF, GivenName: "Ana", FamilyName: "Pérez"},
		}, ConfirmQuery{Confirm: true})
		if err == nil {
			t.Fatalf("%s: a confirmed booking with an unreadable answer succeeded silently", tc.name)
		}
		var e *errs.Error
		if !errors.As(err, &e) {
			t.Fatalf("%s: error %v is not a typed error", tc.name, err)
		}
		for _, want := range []string{"se envió", "no repitas", "cita ver"} {
			if !strings.Contains(e.Message, want) {
				t.Errorf("%s: message %q does not say %q", tc.name, e.Message, want)
			}
		}
	}
}

// TestConfirmedCancellationWithUnreadableBodySaysItWasSent: the same rule for
// the cancellation.
func TestConfirmedCancellationWithUnreadableBodySaysItWasSent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(nil)
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL)
	_, err := c.Cancellation(context.Background(), CancelRequest{Code: "X1", Document: "12345678Z", Type: DocumentNIF}, ConfirmQuery{Confirm: true})
	if err == nil {
		t.Fatal("a confirmed cancellation with an empty answer succeeded silently")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v is not a typed error", err)
	}
	if !strings.Contains(e.Message, "no repitas") {
		t.Errorf("message %q does not warn against repeating --confirm", e.Message)
	}
}

// TestWriteRefusalDetailMasksPersonalValues (review CITA-03, JD-B-012): the
// detail of a refused write carries the source's body, and the source may
// echo the personal data of the request in it; the same masking the httpx
// queries apply keeps the values out of stderr while the names stay visible.
func TestWriteRefusalDetailMasksPersonalValues(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":400,"message":"datos no válidos","documentoIdentidad":"12345678Z","documento":"12345678Z","telefono":"965123123"}`))
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL)
	_, err := c.Booking(context.Background(), BookingRequest{
		AreaID: "R", QueueID: "A", Date: model.NewDate(2026, 12, 12), Time: "09:00",
		Person: Person{Document: "12345678Z", DocumentType: DocumentNIF, GivenName: "Ana", FamilyName: "Pérez"},
	}, ConfirmQuery{Confirm: true})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v is not a typed error", err)
	}
	for _, where := range []string{e.Message, e.Detail} {
		if strings.Contains(where, "12345678Z") || strings.Contains(where, "965123123") {
			t.Errorf("the error echoes personal data in clear: message %q detail %q", e.Message, e.Detail)
		}
	}
	if !strings.Contains(e.Detail, "documentoIdentidad") {
		t.Errorf("the detail should keep the field names visible: %q", e.Detail)
	}
}

// TestParseAppointmentNormalizesTheHour (review CITA-03, JD-B-008): the hora
// the body gives is normalized to the zero-padded HH:MM the contract uses,
// the same rule parseSlots applies to the availability hours.
func TestParseAppointmentNormalizesTheHour(t *testing.T) {
	cita, err := parseAppointment([]byte(`{"codCita":"X1","hora":"09:00:00"}`),
		model.Date{}, "", "R", "A", fixedTestTime(t))
	if err != nil {
		t.Fatalf("parseAppointment: %v", err)
	}
	if cita.Time == nil || *cita.Time != model.Clock("09:00") {
		t.Errorf("hora %v, want 09:00 normalized, not the raw 09:00:00", cita.Time)
	}
}

// TestParseAppointmentKeepsWhatTheBodyGives: the answers of the three write
// endpoints are unobserved, so the parse keeps what the body names under
// either documented spelling and leaves the rest null (P-04), and a body that
// is not an object is a changed source instead of an invented cita.
func TestParseAppointmentKeepsWhatTheBodyGives(t *testing.T) {
	cita, err := parseAppointment([]byte(`{"codigoCita":"X1","idServicio":"Y","idCola":"K","fecha":"2026-12-15","hora":"10:30:00","estado":"anulada"}`),
		model.NewDate(2026, 12, 12), "09:00", "R", "A", fixedTestTime(t))
	if err != nil {
		t.Fatalf("parseAppointment: %v", err)
	}
	if cita.Code == nil || *cita.Code != "X1" {
		t.Errorf("code %v, want the codigoCita the body named", cita.Code)
	}
	if cita.AreaID == nil || *cita.AreaID != "Y" {
		t.Errorf("area %v, want the idServicio the body named", cita.AreaID)
	}
	if cita.Date == nil || cita.Date.String() != "2026-12-15" {
		t.Errorf("date %v, want the fecha the body named, not the fallback", cita.Date)
	}
	if cita.Office != nil || cita.DocumentMasked != nil {
		t.Errorf("office/document %v/%v, want explicit null for what the body did not give", cita.Office, cita.DocumentMasked)
	}
	if _, err := parseAppointment([]byte(`"una cadena"`), model.NewDate(2026, 12, 12), "", "R", "A", fixedTestTime(t)); err == nil {
		t.Error("a body that is not an object was accepted as a cita")
	}
	// An empty body describes nothing, and that is not an error.
	empty, err := parseAppointment([]byte(``), model.NewDate(2026, 12, 12), "09:00", "R", "A", fixedTestTime(t))
	if err != nil {
		t.Fatalf("parseAppointment(empty): %v", err)
	}
	if empty.Code != nil {
		t.Errorf("an empty body invented code %v", empty.Code)
	}
}

// testRetrievedAt is the retrieved_at the parse tests pin, so no assertion
// depends on the wall clock.
var testRetrievedAt = time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)

// fixedTestTime is the retrieved_at of the parse tests.
func fixedTestTime(t *testing.T) time.Time {
	t.Helper()
	return testRetrievedAt
}

// TestShowRefusalIsNotFoundNotAChangedSource: the consultation answers a code
// or a document it does not know with a 4xx and its own message (observed on
// the real API: 400 {"message":"Código de cita inválido"}), so it is a
// not_found with that message, never a source_changed.
func TestShowRefusalIsNotFoundNotAChangedSource(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":400,"error":"Bad Request","message":"Código de cita inválido"}`))
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL)
	_, err := c.Show(context.Background(), ConsultRequest{Code: "X", Document: "12345678Z", Type: DocumentNIF}, Query{})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("error %v, want not_found", err)
	}
	if !strings.Contains(e.Message, "Código de cita inválido") {
		t.Errorf("message %q does not keep the sentence of the source", e.Message)
	}
}

// TestWriteRefusalIsNotFound: a booking the source refuses is a not_found with
// its message too, and the document never reaches the error text.
func TestWriteRefusalIsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"status":409,"message":"Ese hueco ya no está libre"}`))
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL)
	_, err := c.Booking(context.Background(), BookingRequest{
		AreaID: "R", QueueID: "A", Date: model.NewDate(2026, 12, 12), Time: "09:00",
		Person: Person{Document: "12345678Z", DocumentType: DocumentNIF, GivenName: "Ana", FamilyName: "Pérez"},
	}, ConfirmQuery{Confirm: true})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("error %v, want not_found", err)
	}
	if strings.Contains(e.Message, "12345678Z") || strings.Contains(e.Detail, "12345678Z") {
		t.Errorf("the refusal names the document: message %q, detail %q", e.Message, e.Detail)
	}
}
