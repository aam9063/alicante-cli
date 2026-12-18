package mcp

import (
	"context"
	"strconv"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// This file holds the resources of ARRANQUE §9 (MCP-02): the two URI shapes
// `alicante://regs/<id>` and `alicante://regs/<id>/articles/<n>`, the exact
// text of the local normativa index so an agent cites it verbatim. The
// resources read the index through internal/app (the same `RegsShow` use
// case `regs show` serves, which never downloads anything) and answer the
// indexed bytes without rewriting them (S4): no summary, no paraphrase, and
// an honest error — never a closest article, never an empty content — when
// the index has nothing to serve (S5).

// regsMIMEType is the MIME type of every normativa resource: the indexed
// text, UTF-8, as plain text.
const regsMIMEType = "text/plain; charset=utf-8"

// regsResourceScheme is the scheme of the §9 resources.
const regsResourceScheme = "alicante://regs/"

// regsArticlesSegment separates the article number in the second shape.
const regsArticlesSegment = "/articles/"

// Resource is one read-only resource of the server: a URI template whose
// reads answer through the use-case layer. Resources write nothing (S7).
type Resource struct {
	Name string
	// URITemplate is the RFC 6570 template the SDK matches the requested
	// URI against.
	URITemplate string
	Description string
	MIMEType    string
	// Handler answers one resources/read: it gets the URI the client asked
	// for and returns the text to serve, or an error — a typed error of
	// internal/errs becomes the resource-not-found protocol error (see
	// server.go), so the client never receives invented text.
	Handler ResourceHandler
}

// ResourceHandler answers one resources/read for a resource.
type ResourceHandler func(ctx context.Context, uri string) (ResourceResult, error)

// ResourceResult is what a resource handler answers: one text content.
type ResourceResult struct {
	URI      string
	MIMEType string
	Text     string
}

// addResource registers one resource under the same discipline as the
// tools: a resource always carries a name, a template, a description, a
// MIME type and a handler, and two resources cannot answer the same
// template.
func (r *Registry) addResource(res Resource) error {
	if res.Name == "" {
		return errs.New(errs.TypeInternal, "mcp: resource with no name")
	}
	if res.URITemplate == "" {
		return errs.New(errs.TypeInternal, "mcp: resource "+res.Name+" with no URI template")
	}
	if res.Description == "" {
		return errs.New(errs.TypeInternal, "mcp: resource "+res.Name+" with no description")
	}
	if res.MIMEType == "" {
		return errs.New(errs.TypeInternal, "mcp: resource "+res.Name+" with no MIME type")
	}
	if res.Handler == nil {
		return errs.New(errs.TypeInternal, "mcp: resource "+res.Name+" with no handler")
	}
	for _, existing := range r.resources {
		if existing.URITemplate == res.URITemplate {
			return errs.New(errs.TypeInternal, "mcp: duplicate resource template "+res.URITemplate)
		}
	}
	r.resources = append(r.resources, res)
	return nil
}

// Resources returns the registered resources in registration order.
func (r *Registry) Resources() []Resource {
	out := make([]Resource, len(r.resources))
	copy(out, r.resources)
	return out
}

// readResources lists the builders of every resource the server serves (S1):
// the article template registers first, so the article shape is matched
// before the single-segment norm shape.
func readResources() []func(*app.App) Resource {
	return []func(*app.App) Resource{
		resourceRegArticle,
		resourceReg,
	}
}

// resourceRegArticle is the template `alicante://regs/{id}/articles/{n}`:
// one indexed article, byte for byte.
func resourceRegArticle(a *app.App) Resource {
	return Resource{
		Name:        "Artículo de una norma municipal",
		URITemplate: "alicante://regs/{id}/articles/{n}",
		Description: "El texto indexado de un artículo de una norma municipal, tal cual: byte por byte el texto que el índice guarda para ese artículo, sin reescribir. El índice lo rellena `alicante regs sync`, que se ejecuta desde la CLI, nunca desde el servidor. Un número fuera de rango responde un error, nunca el artículo más cercano.",
		MIMEType:    regsMIMEType,
		Handler: func(ctx context.Context, uri string) (ResourceResult, error) {
			id, article, err := parseRegsURI(uri)
			if err != nil {
				return ResourceResult{}, err
			}
			res, err := a.RegsShow(ctx, app.RegsShowQuery{ID: id, Article: article})
			if err != nil {
				return ResourceResult{}, err
			}
			if res.Article == nil || res.Article.Text == "" {
				return ResourceResult{}, regsNoText(res.Norm.ID, res.Norm.Title, article)
			}
			return ResourceResult{URI: uri, MIMEType: regsMIMEType, Text: res.Article.Text}, nil
		},
	}
}

// resourceReg is the template `alicante://regs/{id}`: the whole indexed norm.
func resourceReg(a *app.App) Resource {
	return Resource{
		Name:        "Norma municipal",
		URITemplate: "alicante://regs/{id}",
		Description: "El texto indexado de una norma municipal, artículo a artículo en el orden de la norma: cada artículo es byte por byte el texto que el índice guarda, sin reescribir, y un artículo separa del siguiente con una línea en blanco. El índice lo rellena `alicante regs sync`, que se ejecuta desde la CLI, nunca desde el servidor.",
		MIMEType:    regsMIMEType,
		Handler: func(ctx context.Context, uri string) (ResourceResult, error) {
			id, article, err := parseRegsURI(uri)
			if err != nil {
				return ResourceResult{}, err
			}
			if article != 0 {
				return ResourceResult{}, regsURIUsage(uri, "El URI %s lleva el artículo en la segunda forma y una forma distinta a la vez: usa alicante://regs/%s o alicante://regs/%s/articles/<n>.", uri, id, id)
			}
			res, err := a.RegsShow(ctx, app.RegsShowQuery{ID: id})
			if err != nil {
				return ResourceResult{}, err
			}
			text, err := regsText(res.Norm)
			if err != nil {
				return ResourceResult{}, err
			}
			return ResourceResult{URI: uri, MIMEType: regsMIMEType, Text: text}, nil
		},
	}
}

// parseRegsURI splits one resource URI into its norm id and its optional
// article number: the two shapes of §9 and nothing else. Anything outside
// them is a usage error, never a guess of what the client meant.
func parseRegsURI(uri string) (id string, article int, err error) {
	rest, ok := strings.CutPrefix(uri, regsResourceScheme)
	if !ok {
		return "", 0, regsURIUsage(uri, "Los resources de este servidor son alicante://regs/<id> y alicante://regs/<id>/articles/<n>: el URI %s no tiene ninguna de las dos formas.", uri)
	}
	id, tail, hasArticles := strings.Cut(rest, regsArticlesSegment)
	if id == "" || strings.Contains(id, "/") {
		return "", 0, regsURIUsage(uri, "El URI %s no lleva un identificador de norma válido después de alicante://regs/.", uri)
	}
	if !hasArticles {
		return id, 0, nil
	}
	if tail == "" || strings.Contains(tail, "/") {
		return "", 0, regsURIUsage(uri, "El URI %s no lleva un número de artículo después de /articles/.", uri)
	}
	n, convErr := strconv.Atoi(tail)
	if convErr != nil || n < 1 {
		return "", 0, regsURIUsage(uri, "El URI %s lleva %q donde toca un número de artículo (1, 2, …).", uri, tail)
	}
	return id, n, nil
}

// regsURIUsage is the typed usage error of a URI outside the two shapes of
// §9; the detail names the URI, so the client can fix it.
func regsURIUsage(uri, format string, args ...any) *errs.Error {
	e := errs.Newf(errs.TypeUsage, format, args...)
	e.Detail = uri
	return e
}

// regsNoText is the honest refusal when the index holds the norm (or the
// article) but no text to serve: the resource has nothing verbatim to give,
// so it answers an error instead of an empty content (S4).
func regsNoText(id, title string, article int) *errs.Error {
	where := "la norma"
	if article > 0 {
		where = "el artículo " + strconv.Itoa(article) + " de la norma"
	}
	e := errs.Newf(errs.TypeSourceUnavailable, "El índice local guarda %s %s (%s) sin texto: no hay nada que servir. Ejecuta `alicante regs sync` para rellenar el índice.", where, id, title)
	return e
}

// regsText joins the indexed article texts with one blank line: every byte
// served comes from the index, in the order the norm publishes them, and
// nothing is rewritten, summarised or completed (S4). The partition keeps
// the article header inside the text, so the served text reads as the PDF
// printed it.
func regsText(norm model.Regulation) (string, error) {
	if len(norm.Articles) == 0 {
		return "", regsNoText(norm.ID, norm.Title, 0)
	}
	texts := make([]string, 0, len(norm.Articles))
	for _, a := range norm.Articles {
		if a.Text == "" {
			return "", regsNoText(norm.ID, norm.Title, 0)
		}
		texts = append(texts, a.Text)
	}
	return strings.Join(texts, "\n\n"), nil
}
