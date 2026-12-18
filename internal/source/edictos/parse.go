package edictos

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// The two category strings the feed publishes (SPIKE-02): exactly these,
// nothing else, so an unexpected value stops the parse instead of being
// guessed into the closed vocabulary of the model.
const (
	categoryMunicipalText = "Edictos Municipales"
	categoryOtherText     = "Edictos publicados por otros organismos"
)

// xmlDeclaration matches the encoding pseudo-attribute of the XML
// declaration, the place where the feed states its real encoding (SPIKE-02:
// ISO-8859-1 declared explicitly).
var xmlDeclaration = regexp.MustCompile(`<\?xml[^>]*encoding="([^"]+)"`)

// declaredEncoding replaces the encoding pseudo-attribute of the declaration
// with "UTF-8" once the bytes have been decoded, so encoding/xml reads the
// stream it is actually given instead of re-decoding it.
var encodingAttr = regexp.MustCompile(`(<\?xml[^>]*?encoding=")[^"]*(")`)

// The expediente families observed in the feed (SPIKE-02): a prefix of area
// letters with optional digits (OVSA, OVAA, MEJD, A01…), the four-digit year,
// the correlative, an optional notification suffix -189/26; and the slashed
// family (VPRI/2026/03/014/0008/00). Nothing outside these families counts.
var (
	expedientePlain = regexp.MustCompile(`\b[A-Z]{1,4}[0-9]{0,2}-?20[0-9]{2}[0-9]{3,}(?:-[0-9]{1,4}/[0-9]{2})?\b`)
	expedienteBars  = regexp.MustCompile(`\b[A-Z]{1,6}/20[0-9]{2}(?:/[0-9]{1,4}){2,}\b`)
)

// pubDateLayouts are the date forms the feed may publish, most specific
// first: an RFC 1123 date with numeric zone is what SPIKE-02 observed
// ("Thu, 10 Dec 2026 00:00:00 +0100").
var pubDateLayouts = []string{
	time.RFC1123Z,
	time.RFC1123,
	time.RFC3339,
	time.RFC822,
}

// parseFeed parses one RSS body into the feed header and its notices. The
// encoding declaration is honoured before anything else; retrievedAt stamps
// every notice and sourceURL is the canonical feed URL for attribution
// (P-05). The body text of the feed (descriptions) is parsed and discarded:
// edictos are shown on the fly and are never kept beyond this call (P-07).
func parseFeed(body []byte, retrievedAt time.Time, sourceURL string) (Channel, []model.Notice, error) {
	decoded, err := decodeDeclared(body)
	if err != nil {
		return Channel{}, nil, err
	}

	dec := xml.NewDecoder(bytes.NewReader(decoded))
	dec.CharsetReader = charsetReader

	var (
		channel      Channel
		notices      []model.Notice
		depth        []string
		inItem       int // stacking depth at which the current item opened, 0 = none
		field        string
		item         rawItem
		haveItem     bool
		channelTitle strings.Builder
		channelPub   string
	)
	flush := func() error {
		if !haveItem {
			return nil
		}
		n, err := buildNotice(item, retrievedAt, sourceURL)
		if err != nil {
			return err
		}
		notices = append(notices, n)
		item, haveItem, field = rawItem{}, false, ""
		return nil
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Channel{}, nil, changed(fmt.Sprintf("el XML del tablón no se pudo leer: %v", err))
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			depth = append(depth, name)
			switch {
			case name == "item":
				inItem = len(depth)
			case inItem > 0 && isItemField(name):
				field = name
			case inItem == 0 && len(depth) >= 2 && depth[len(depth)-2] == "channel" && (name == "title" || name == "pubdate"):
				// channel header title and pubDate, but never the <image> block:
				// its parent is image, not channel.
				field = name
			}
		case xml.CharData:
			text := string(t)
			switch {
			case field == "title" && inItem > 0:
				item.title += text
			case field == "title":
				channelTitle.WriteString(text)
			case field == "pubdate" && inItem > 0:
				item.pubDate += text
			case field == "pubdate":
				channelPub += text
			case inItem > 0:
				switch field {
				case "description":
					item.description += text
				case "link":
					item.link += text
				case "guid":
					item.guid += text
				case "category":
					item.category += text
				}
			}
		case xml.EndElement:
			name := strings.ToLower(t.Name.Local)
			if field != "" && field == name {
				field = ""
			}
			if name == "item" && inItem > 0 {
				haveItem = true
				inItem = 0
				if err := flush(); err != nil {
					return Channel{}, nil, err
				}
				depth = depth[:len(depth)-1]
				continue
			}
			if name == "channel" && inItem == 0 {
				channel.Title = strings.TrimSpace(channelTitle.String())
				pub, err := parsePubDate(strings.TrimSpace(channelPub))
				if err != nil {
					return Channel{}, nil, err
				}
				channel.PubDate = pub
				return channel, notices, nil
			}
			if len(depth) > 0 {
				depth = depth[:len(depth)-1]
			}
		}
	}
	if channel.Title == "" && len(notices) == 0 {
		return Channel{}, nil, changed("el XML del tablón no contiene ningún canal")
	}
	return channel, notices, nil
}

// rawItem holds the text of one <item> while it is being read.
type rawItem struct {
	title, description, link, guid, category, pubDate string
}

// isItemField reports whether a start element inside an item carries text the
// parser reads. The description is read only to be discarded (P-07).
func isItemField(name string) bool {
	switch name {
	case "title", "description", "link", "guid", "category", "pubdate":
		return true
	}
	return false
}

// buildNotice normalizes one raw item into a model.Notice: guid as stable id,
// the closed category vocabulary, the parsed pubDate and the expediente of
// the title when the title carries one (P-04). The feed splits long titles
// across lines: title reads as one line with the inner whitespace collapsed;
// raw_title keeps the original text byte for byte (outer whitespace apart),
// so nothing of the feed is rewritten (P-04).
func buildNotice(item rawItem, retrievedAt time.Time, sourceURL string) (model.Notice, error) {
	title := strings.TrimSpace(item.title)
	if title == "" {
		return model.Notice{}, changed("un item del tablón no tiene título")
	}
	collapsed := strings.Join(strings.Fields(title), " ")
	if collapsed == "" {
		return model.Notice{}, changed("un item del tablón no tiene título")
	}
	link := strings.TrimSpace(item.link)
	guid := strings.TrimSpace(item.guid)
	if guid == "" {
		guid = link
	}
	if link == "" && guid == "" {
		return model.Notice{}, changed(fmt.Sprintf("el item %q no tiene enlace ni guid", title))
	}
	category, err := mapCategory(strings.TrimSpace(item.category))
	if err != nil {
		return model.Notice{}, err
	}
	published, err := parsePubDate(strings.TrimSpace(item.pubDate))
	if err != nil {
		return model.Notice{}, err
	}
	return model.Notice{
		Base: model.Base{
			ID:          guid,
			Source:      SourceID,
			SourceURL:   sourceURL,
			RetrievedAt: retrievedAt,
		},
		Title:       collapsed,
		Category:    category,
		PublishedAt: published,
		URL:         link,
		Expediente:  extractExpediente(collapsed),
		RawTitle:    title,
	}, nil
}

// mapCategory maps the two category strings of the feed onto the model; any
// other value means the feed changed shape and stops the parse.
func mapCategory(text string) (model.NoticeCategory, error) {
	switch text {
	case categoryMunicipalText:
		return model.CategoryMunicipal, nil
	case categoryOtherText:
		return model.CategoryOtherBody, nil
	default:
		return "", changed(fmt.Sprintf("categoría desconocida en el tablón: %q", text))
	}
}

// parsePubDate parses the pubDate of the feed in its observed layouts. An
// empty date means no date (explicit null in the model, P-04); an unreadable
// date stops the parse instead of being guessed.
func parsePubDate(text string) (*time.Time, error) {
	if text == "" {
		return nil, nil
	}
	for _, layout := range pubDateLayouts {
		if t, err := time.Parse(layout, text); err == nil {
			return &t, nil
		}
	}
	return nil, changed(fmt.Sprintf("pubDate ilegible en el tablón: %q", text))
}

// extractExpediente returns the expediente of the title, or nil when the
// title carries none of the observed families (P-04: never invented).
func extractExpediente(title string) *string {
	best := ""
	bestAt := -1
	for _, re := range []*regexp.Regexp{expedientePlain, expedienteBars} {
		loc := re.FindStringIndex(title)
		if loc == nil {
			continue
		}
		if bestAt < 0 || loc[0] < bestAt {
			bestAt = loc[0]
			best = title[loc[0]:loc[1]]
		}
	}
	if bestAt < 0 {
		return nil
	}
	return &best
}

// charsetReader refuses every encoding but the ones decodeDeclared already
// normalized: the stream the decoder sees is always UTF-8 bytes.
func charsetReader(_ string, input io.Reader) (io.Reader, error) {
	return input, nil
}

// decodeDeclared honours the encoding the XML declaration states (SPIKE-02:
// the feed is ISO-8859-1 at declaration, header and bytes) and returns UTF-8
// bytes with a normalized declaration. Assuming UTF-8 here would produce
// mojibake for every accent of the feed. Under a Latin-1 declaration, bytes
// that look like UTF-8 (a 0xC2 or 0xC3 lead followed by a continuation byte)
// mean the feed changed its real encoding: the parse stops with
// source_changed instead of transcoding blindly into silent mojibake
// ("AprobaciÃ³n").
func decodeDeclared(body []byte) ([]byte, error) {
	m := xmlDeclaration.FindSubmatch(body)
	declared := "utf-8"
	if m != nil {
		declared = strings.ToLower(string(m[1]))
	}
	var decoded []byte
	switch declared {
	case "iso-8859-1", "iso8859-1", "latin1":
		if looksLikeUTF8(body) {
			return nil, changed("el cuerpo declara ISO-8859-1 pero trae bytes de UTF-8: la codificación ya no coincide con lo declarado")
		}
		decoded = make([]byte, 0, len(body)+len(body)/16)
		for _, b := range body {
			if b < 0x80 {
				decoded = append(decoded, b)
				continue
			}
			// Latin-1 code point b encodes in UTF-8 as two bytes.
			decoded = append(decoded, 0xC0|b>>6, 0x80|b&0x3F)
		}
	case "utf-8", "utf8", "":
		decoded = body
		if !utf8.Valid(decoded) {
			return nil, changed(`el cuerpo declara UTF-8 pero trae bytes que no lo son`)
		}
	default:
		return nil, changed(fmt.Sprintf("codificación declarada no soportada: %q", string(m[1])))
	}
	// The bytes are UTF-8 now: the declaration must say so, or encoding/xml
	// would try to decode them a second time.
	if m != nil {
		decoded = encodingAttr.ReplaceAll(decoded, []byte(`${1}UTF-8${2}`))
	}
	return decoded, nil
}

// looksLikeUTF8 is the cheap heuristic of the mojibake guard: a UTF-8
// two-byte sequence is a 0xC2 or 0xC3 lead byte followed by a continuation
// byte (0x80-0xBF). Real Latin-1 text can carry 0xC2 (Â) or 0xC3 (Ã), but
// never followed by one of the C1 controls and punctuation of 0x80-0xBF, so
// one such pair is enough evidence that the bytes are UTF-8, not Latin-1.
func looksLikeUTF8(body []byte) bool {
	for i := 0; i < len(body)-1; i++ {
		if (body[i] == 0xC2 || body[i] == 0xC3) && body[i+1] >= 0x80 && body[i+1] <= 0xBF {
			return true
		}
	}
	return false
}

// changed builds the typed error of a feed that no longer answers with the
// shape the source documents: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: el tablón de edictos ya no responde como antes.")
	e.Detail = detail
	return e
}
