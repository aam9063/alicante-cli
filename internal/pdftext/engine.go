package pdftext

import (
	"fmt"
	"io"

	"github.com/ledongthuc/pdf"
)

// textExtractor is one engine of the layered extraction (SPIKE-03 §5): it
// reads the PDF and returns one text per page (an empty text for a page it
// could not read, which is counted in failed, 1-based) or an error when the
// whole document is unreadable.
type textExtractor interface {
	name() string
	extract(in io.ReaderAt, size int64) (pages []string, failed []int, err error)
}

// goEngine is the pure Go engine: the ledongthuc/pdf reader, page by page
// (never the whole-document reader, which abandons the document at the first
// failing page) and with the CSV seal cleanup applied per page by the
// caller.
type goEngine struct{}

func (goEngine) name() string { return EngineGo }

func (goEngine) extract(in io.ReaderAt, size int64) (pages []string, failed []int, err error) {
	defer func() {
		// Resolving objects panics on malformed input (the library
		// documents it); a panic means the whole document is unreadable.
		if e := recover(); e != nil {
			pages, failed, err = nil, nil, fmt.Errorf("PDF mal formado: %v", e)
		}
	}()

	r, err := pdf.NewReader(in, size)
	if err != nil {
		return nil, nil, err
	}
	n := r.NumPage()
	fonts := map[string]*pdf.Font{}
	pages = make([]string, 0, n)
	for i := 1; i <= n; i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			pages = append(pages, "")
			continue
		}
		for _, name := range p.Fonts() {
			if _, ok := fonts[name]; !ok {
				f := p.Font(name)
				fonts[name] = &f
			}
		}
		text, pageErr := p.GetPlainText(fonts)
		if pageErr != nil {
			// One page fails without losing the rest: count it, keep
			// going (SPIKE-03 §5, point 2b).
			failed = append(failed, i)
			pages = append(pages, "")
			continue
		}
		pages = append(pages, text)
	}
	return pages, failed, nil
}
