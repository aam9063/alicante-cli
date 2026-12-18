package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file proves the resources of ARRANQUE §9 (MCP-02 S1, S4, S5): the two
// shapes `alicante://regs/<id>` and `alicante://regs/<id>/articles/<n>` read
// the local normativa index through internal/app — never the network — and
// serve the indexed text byte for byte, with an honest error when the index
// has nothing to serve: no empty content, no closest article, no rewritten
// text.

// testNormID is the id of the fixture norm, the id `regs sync` derives for a
// real norm of the portal.
const testNormID = "normativa-92"

// regsFixtureTexts are the stored texts of the fixture norm, byte for byte
// what the sync wrote: accents, guillemets, a tab, a backslash and an
// em dash, and the article header the partition keeps inside the text.
var regsFixtureTexts = []string{
	"Artículo 1.- Objeto.\n\nEsta ordenanza tiene por objeto «regular» las pruebas del servidor MCP con acentos: áéíóú y Ñ.",
	"Artículo 2.- Ámbito.\nprimera línea\n\tsegunda línea con tabulador, barra \\ y «comillas».",
	"Artículo 10.- Infracciones.\nEl texto con guiones —largos— y la palabra infracción.",
}

// memRegsIndex is the local index the resource tests read. The resources
// never search and never write, so the embedded interface stands in for the
// methods they do not use.
type memRegsIndex struct {
	app.RegsIndex
	rows map[string]app.RegsStored
}

func (m *memRegsIndex) Regulation(id string) (app.RegsStored, bool, error) {
	row, ok := m.rows[id]
	if !ok {
		return app.RegsStored{}, false, nil
	}
	return row, true, nil
}

func (m *memRegsIndex) Indexed(string, string) (bool, error) { return false, nil }

func (m *memRegsIndex) Put(model.Regulation) (bool, error) {
	return false, errors.New("memRegsIndex: the resource tests never write the index")
}

// regsIndexApp builds an app whose local index holds the fixture norm and
// nothing else: the resources must answer exactly what the index has.
func regsIndexApp(t *testing.T) *app.App {
	t.Helper()
	idx := &memRegsIndex{rows: map[string]app.RegsStored{
		testNormID: {
			Title:       "Ordenanza reguladora de las pruebas del servidor MCP",
			Kind:        "ordenanza",
			Area:        "espacios-urbanos",
			ApprovedBy:  "Pleno",
			ApprovedAt:  "2024-12-30",
			Bulletin:    "BOP",
			BulletinNum: "5",
			BulletinDay: "2025-01-09",
			PDFURL:      "https://www.alicante.es/sites/default/files/documentos/ordenanza-prueba.pdf",
			SHA256:      "29e53ecb6e1b8e8e69ff3b0d75ebafed743beb0e0ab5e3601a2273965898122b",
			// The stamp the sync writes, read back by the use case.
			RetrievedAt: "2026-12-11T10:00:00+01:00",
			Source:      "SRC-NORMA",
			SourceURL:   "https://www.alicante.es/es/normativa/prueba",
			Articles: []app.RegsStoredArticle{
				{Number: "1", Heading: "Objeto", Text: regsFixtureTexts[0]},
				{Number: "2", Text: regsFixtureTexts[1]},
				{Number: "10", Heading: "Infracciones", Text: regsFixtureTexts[2]},
			},
		},
	}}
	return app.New("test", app.WithRegsIndex(idx, idx))
}

// regsRegistry builds the registry over the fixture index.
func regsRegistry(t *testing.T) *Registry {
	t.Helper()
	r, err := NewRegistry(regsIndexApp(t))
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	return r
}

// readRegsResource reads one URI through the registry resource the test
// looks up by its template.
func readRegsResource(t *testing.T, r *Registry, uri string) (ResourceResult, error) {
	t.Helper()
	for _, res := range r.Resources() {
		if !strings.Contains(res.URITemplate, "articles") && strings.Contains(uri, "/articles/") {
			continue
		}
		if strings.Contains(res.URITemplate, "articles") && !strings.Contains(uri, "/articles/") {
			continue
		}
		return res.Handler(context.Background(), uri)
	}
	t.Fatalf("no resource template to answer %s", uri)
	return ResourceResult{}, nil
}

// TestArticleResourceServesTheIndexedTextByteForByte (S4): the text of
// `alicante://regs/<id>/articles/<n>` is byte for byte the text the index
// stores, with no rewriting, no trimming and no summarising.
func TestArticleResourceServesTheIndexedTextByteForByte(t *testing.T) {
	got, err := readRegsResource(t, regsRegistry(t), "alicante://regs/"+testNormID+"/articles/2")
	if err != nil {
		t.Fatalf("reading the article resource: %v", err)
	}
	if !bytes.Equal([]byte(got.Text), []byte(regsFixtureTexts[1])) {
		t.Errorf("the served text is not the indexed text byte for byte:\nserved  %q\nindexed %q", got.Text, regsFixtureTexts[1])
	}
	if got.MIMEType != "text/plain; charset=utf-8" {
		t.Errorf("mimeType = %q, want text/plain; charset=utf-8", got.MIMEType)
	}
	if got.URI != "alicante://regs/"+testNormID+"/articles/2" {
		t.Errorf("uri = %q, want the requested one echoed back", got.URI)
	}
}

// TestNormResourceServesEveryIndexedArticleVerbatim (S4): the whole norm is
// the indexed article texts, in the order the norm publishes them, joined
// with one blank line; every byte served comes from the index and the
// numeric order puts article 10 last, where the lexicographic order would
// not.
func TestNormResourceServesEveryIndexedArticleVerbatim(t *testing.T) {
	got, err := readRegsResource(t, regsRegistry(t), "alicante://regs/"+testNormID)
	if err != nil {
		t.Fatalf("reading the norm resource: %v", err)
	}
	want := strings.Join(regsFixtureTexts, "\n\n")
	if !bytes.Equal([]byte(got.Text), []byte(want)) {
		t.Errorf("the served text is not the indexed articles verbatim:\nserved:\n%s\n\nwant:\n%s", got.Text, want)
	}
}

// TestArticleResourceOutOfRangeIsAnHonestError (S5): an article number
// outside the indexed range answers a typed error that names the norm and
// the count, never the closest article and never an empty content.
func TestArticleResourceOutOfRangeIsAnHonestError(t *testing.T) {
	_, err := readRegsResource(t, regsRegistry(t), "alicante://regs/"+testNormID+"/articles/4")
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("the out-of-range article answered %v, want a typed error", err)
	}
	if e.Type != errs.TypeUsage {
		t.Errorf("error type = %q, want usage", e.Type)
	}
	if !strings.Contains(e.Message, "artículo 4") || !strings.Contains(e.Message, "3 artículos") {
		t.Errorf("the refusal does not name the article and the real count: %q", e.Message)
	}
}

// TestNormResourceUnknownNormIsAnHonestError (S4): a norm the index does not
// have answers the not-found error that tells the person to run `regs sync`,
// never an empty content.
func TestNormResourceUnknownNormIsAnHonestError(t *testing.T) {
	_, err := readRegsResource(t, regsRegistry(t), "alicante://regs/normativa-9999")
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("the unknown norm answered %v, want a typed error", err)
	}
	if e.Type != errs.TypeNotFound {
		t.Errorf("error type = %q, want not_found", e.Type)
	}
	if !strings.Contains(e.Message, "normativa-9999") || !strings.Contains(e.Message, "regs sync") {
		t.Errorf("the refusal does not name the norm and the sync that fills the index: %q", e.Message)
	}
}

// TestResourceURIsOutsideTheTwoShapesAreRefused: only the two shapes of §9
// are resources of this server; anything else answers an error, never a
// guess of what the client meant.
func TestResourceURIsOutsideTheTwoShapesAreRefused(t *testing.T) {
	for _, uri := range []string{
		"alicante://regs/",
		"alicante://regs/" + testNormID + "/articles",
		"alicante://regs/" + testNormID + "/articles/3/extra",
		"alicante://regs/" + testNormID + "/articles/0",
		"alicante://regs/" + testNormID + "/articles/tres",
		"alicante://regs/" + testNormID + "/secciones/2",
		"http://example.com/normativa-92",
	} {
		_, err := readRegsResource(t, regsRegistry(t), uri)
		if err == nil {
			t.Errorf("the URI %s answered a content, want an error", uri)
			continue
		}
		var e *errs.Error
		if !errors.As(err, &e) {
			t.Errorf("the URI %s answered %v, want a typed error", uri, err)
		}
	}
}

// TestResourceRegistrationSafeguards: a resource carries its name, its URI
// template, its description and its handler, and two resources cannot answer
// the same template.
func TestResourceRegistrationSafeguards(t *testing.T) {
	r := testRegistry(t)
	resources := r.Resources()
	if len(resources) != 2 {
		t.Fatalf("the registry registered %d resources, want the two shapes of §9", len(resources))
	}
	templates := map[string]bool{}
	for _, res := range resources {
		if res.Name == "" || res.Description == "" || res.MIMEType == "" || res.Handler == nil {
			t.Errorf("resource %q is incomplete", res.Name)
		}
		if res.URITemplate != "alicante://regs/{id}" && res.URITemplate != "alicante://regs/{id}/articles/{n}" {
			t.Errorf("resource template %q is not one of the two shapes of §9", res.URITemplate)
		}
		templates[res.URITemplate] = true
	}
	if len(templates) != 2 {
		t.Errorf("the two shapes of §9 are not both registered: %v", templates)
	}
	if err := r.addResource(Resource{URITemplate: "alicante://regs/{id}", Name: "dup", Description: "d", MIMEType: "text/plain", Handler: func(context.Context, string) (ResourceResult, error) { return ResourceResult{}, nil }}); err == nil {
		t.Error("the registry accepted a duplicate URI template")
	}
	if err := r.addResource(Resource{URITemplate: "alicante://regs/{otro}", Name: "sin handler", Description: "d", MIMEType: "text/plain"}); err == nil {
		t.Error("the registry accepted a resource with no handler")
	}
}

// TestResourcesOverStdio drives the real server with a real SDK client over
// pipes: initialize, resources/list, resources/templates/list, one read of
// each shape with the served text equal to the indexed text byte for byte,
// and the out-of-range article answering the resource-not-found error of
// SEP-2164 over the wire.
func TestResourcesOverStdio(t *testing.T) {
	session := serverOverPipes(t, regsIndexApp(t))
	ctx := context.Background()

	list, err := session.ListResources(ctx, nil)
	if err != nil {
		t.Fatalf("resources/list: %v", err)
	}
	if len(list.Resources) != 0 {
		t.Errorf("resources/list answered %d static resources, want none: the index is dynamic", len(list.Resources))
	}

	templates, err := session.ListResourceTemplates(ctx, nil)
	if err != nil {
		t.Fatalf("resources/templates/list: %v", err)
	}
	if len(templates.ResourceTemplates) != 2 {
		t.Fatalf("resources/templates/list answered %d templates, want the two shapes of §9", len(templates.ResourceTemplates))
	}
	seen := map[string]bool{}
	for _, tpl := range templates.ResourceTemplates {
		seen[tpl.URITemplate] = true
		if tpl.MIMEType != "text/plain; charset=utf-8" {
			t.Errorf("template %s has mimeType %q, want text/plain; charset=utf-8", tpl.URITemplate, tpl.MIMEType)
		}
	}
	if !seen["alicante://regs/{id}"] || !seen["alicante://regs/{id}/articles/{n}"] {
		t.Errorf("the two shapes of §9 are not both listed: %v", seen)
	}

	article, err := session.ReadResource(ctx, &mcp.ReadResourceParams{URI: "alicante://regs/" + testNormID + "/articles/2"})
	if err != nil {
		t.Fatalf("resources/read of one article: %v", err)
	}
	if len(article.Contents) != 1 {
		t.Fatalf("the read answered %d contents, want one", len(article.Contents))
	}
	if !bytes.Equal([]byte(article.Contents[0].Text), []byte(regsFixtureTexts[1])) {
		t.Errorf("the served article is not the indexed text byte for byte:\nserved:\n%s\n\nindexed:\n%s", article.Contents[0].Text, regsFixtureTexts[1])
	}
	if article.Contents[0].URI != "alicante://regs/"+testNormID+"/articles/2" {
		t.Errorf("content uri = %q, want the requested one echoed back", article.Contents[0].URI)
	}

	norm, err := session.ReadResource(ctx, &mcp.ReadResourceParams{URI: "alicante://regs/" + testNormID})
	if err != nil {
		t.Fatalf("resources/read of the whole norm: %v", err)
	}
	if !bytes.Equal([]byte(norm.Contents[0].Text), []byte(strings.Join(regsFixtureTexts, "\n\n"))) {
		t.Errorf("the served norm is not the indexed articles verbatim:\n%s", norm.Contents[0].Text)
	}

	_, err = session.ReadResource(ctx, &mcp.ReadResourceParams{URI: "alicante://regs/" + testNormID + "/articles/4"})
	if err == nil {
		t.Fatal("the out-of-range article answered a content over the wire, want the resource-not-found error")
	}
	var wireErr *jsonrpc.Error
	if !errors.As(err, &wireErr) {
		t.Fatalf("the out-of-range article answered %v, want a JSON-RPC error", err)
	}
	if wireErr.Code != jsonrpc.CodeInvalidParams {
		t.Errorf("error code = %d, want %d (invalid params, resource not found)", wireErr.Code, jsonrpc.CodeInvalidParams)
	}
	if !strings.Contains(wireErr.Message, "artículo 4") {
		t.Errorf("the wire error does not name the article: %q", wireErr.Message)
	}
	var data struct {
		URI string `json:"uri"`
	}
	if err := json.Unmarshal(wireErr.Data, &data); err != nil {
		t.Fatalf("the wire error carries no data: %v", err)
	}
	if data.URI != "alicante://regs/"+testNormID+"/articles/4" {
		t.Errorf("the wire error data carries uri %q, want the requested one", data.URI)
	}
}
