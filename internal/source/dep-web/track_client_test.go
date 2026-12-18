package depweb

// The tests of the track fetches (DEP-09) serve the committed captures of
// testdata/dep-pista from a local server on 127.0.0.1 — the only host a
// test may touch (AGENTS.md §5.1) — and point the client at it: no test
// reaches the real portal, and the PDF text comes out of the repo's own
// engine.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// trackCaptureServer serves the three committed captures of the track the
// way the portal serves them.
func trackCaptureServer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file, contentType string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "dep-pista", file))
			if err != nil {
				t.Fatalf("reading the committed capture %s: %v", file, err)
			}
			w.Header().Set("Content-Type", contentType)
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/equipamientos/estadio-atletismo-joaquin-villar", serve("ficha-estadio.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/es/contenidos/pista-atletismo", serve("pista-contenidos.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf", serve("protocolo-uso.pdf", "application/pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestFetchTrackFichaServesTheCapture: the fetch returns the parsed sheet
// with the freshness data of the response (P-08).
func TestFetchTrackFichaServesTheCapture(t *testing.T) {
	c := NewClient(trackCaptureServer(t), "test")
	ficha, err := c.FetchTrackFicha(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchTrackFicha: %v", err)
	}
	if ficha.SourceURL != TrackFichaURL {
		t.Errorf("SourceURL = %q, want the canonical URL", ficha.SourceURL)
	}
	if ficha.SHA256 == "" || ficha.RetrievedAt.IsZero() {
		t.Error("the fetch carries no freshness data (P-08)")
	}
	if ficha.AvisoDate != "2026-07-13" || len(ficha.Schedule) == 0 {
		t.Error("the parsed sheet misses the notice or the schedule")
	}
}

// TestFetchTrackFichaOfflineWithoutCacheFailsClosed: --offline without a
// cached body is the typed source_unavailable answer, never silence.
func TestFetchTrackFichaOfflineWithoutCacheFailsClosed(t *testing.T) {
	c := NewClient(trackCaptureServer(t), "test")
	_, err := c.FetchTrackFicha(context.Background(), Query{Offline: true})
	if err == nil {
		t.Fatal("an offline fetch without cache answered success")
	}
	if got := errType(err); got != "source_unavailable" {
		t.Fatalf("error type %q, want source_unavailable", got)
	}
}

// TestFetchTrackContentsServesTheCapture: the contents fetch returns the
// parsed page with its links and freshness data.
func TestFetchTrackContentsServesTheCapture(t *testing.T) {
	c := NewClient(trackCaptureServer(t), "test")
	contents, err := c.FetchTrackContents(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchTrackContents: %v", err)
	}
	if contents.SourceURL != TrackContentsURL {
		t.Errorf("SourceURL = %q, want the canonical URL", contents.SourceURL)
	}
	if contents.UpdatedAt != "2025-05-20" || len(contents.Links) < 4 {
		t.Error("the parsed page misses its day or its links")
	}
}

// TestFetchTrackProtocolReadsThePDFThroughTheRepoEngine: the protocol
// fetch reads the sheet first (the PDF URL changes suffix between
// seasons), downloads the PDF and parses the extracted text.
func TestFetchTrackProtocolReadsThePDFThroughTheRepoEngine(t *testing.T) {
	c := NewClient(trackCaptureServer(t), "test")
	protocol, err := c.FetchTrackProtocol(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchTrackProtocol: %v", err)
	}
	if protocol.SourceURL != "https://www.alicante.es/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf" {
		t.Errorf("SourceURL = %q, want the link the sheet publishes", protocol.SourceURL)
	}
	if protocol.EntryPrice == nil || *protocol.EntryPrice != 2.35 {
		t.Error("the parsed protocol misses the entry price")
	}
	if len(protocol.SignupPoints) != 10 {
		t.Errorf("SignupPoints = %d, want 10", len(protocol.SignupPoints))
	}
	if protocol.Quality == "" || protocol.Engine == "" {
		t.Error("the extraction marks are missing (P-05)")
	}
}

// TestFetchTrackProtocolFollowsTheSheetNotAHardCodedURL: a protocol link
// that points at another season's file is still read, because the URL
// comes from the sheet (L2).
func TestFetchTrackProtocolFollowsTheSheetNotAHardCodedURL(t *testing.T) {
	mux := http.NewServeMux()
	ficha := strings.Replace(string(trackCapture(t, "ficha-estadio.html")), "202601/protocolo_de_uso", "202701/protocolo_de_uso", 1)
	mux.HandleFunc("/es/equipamientos/estadio-atletismo-joaquin-villar", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(ficha))
	})
	mux.HandleFunc("/sites/default/files/documentos/202701/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(trackCapture(t, "protocolo-uso.pdf"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "test")
	protocol, err := c.FetchTrackProtocol(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchTrackProtocol over the next season's link: %v", err)
	}
	if !strings.Contains(protocol.SourceURL, "/202701/") {
		t.Errorf("SourceURL = %q, want the link the sheet carries", protocol.SourceURL)
	}
}

// TestFetchTrackProtocolWithoutATextLayerIsAChangedWeb: a scanned protocol
// is the source_changed error, never an empty tariff.
func TestFetchTrackProtocolWithoutATextLayerIsAChangedWeb(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/es/equipamientos/estadio-atletismo-joaquin-villar", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(trackCapture(t, "ficha-estadio.html"))
	})
	mux.HandleFunc("/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4 un pdf escaneado sin capa de texto"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "test")
	_, err := c.FetchTrackProtocol(context.Background(), Query{})
	if err == nil {
		t.Fatal("a textless protocol answered success")
	}
	if !strings.Contains(err.Error(), "ha cambiado") {
		t.Fatalf("the error is not the typed source_changed one: %v", err)
	}
}
