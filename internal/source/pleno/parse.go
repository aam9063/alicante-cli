package pleno

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
)

// bytesReader is the io.ReaderAt wrapper the PDF extraction needs; isolated
// here so client.go keeps only fetch logic.
func bytesReader(b []byte) io.ReaderAt {
	return bytes.NewReader(b)
}

// newDate builds a model.Date from its parts.
func newDate(year int, month time.Month, day int) model.Date {
	return model.NewDate(year, month, day)
}

// The shape of the index page (SPIKE-05 §5.2, captures
// `testdata/publicaciones/pleno/w3_plenos.txt` and `w3_plenos_fila.html`):
// a heading «Plenos celebrados en el año AAAA», one card per session with a
// `card-title fecha_pleno` (the day), a `card-subtitle ... caracter_pleno`
// (the class) and up to three links (extracto, orden del día, acta) whose
// href carries the identity: `fecha=DD%2FMM%2FYYYY&sesion=N`.

// yearHeadingRe matches the year the page names in its heading. The year
// comes from the page, never from the query that was sent.
var yearHeadingRe = regexp.MustCompile(`Plenos celebrados en el año\s*(\d{4})`)

// dateTitleRe matches the date title of one session card; each match opens
// the chunk of HTML that holds the rest of the card.
var dateTitleRe = regexp.MustCompile(`<p class="card-title fecha_pleno">\s*(.*?)\s*</p>`)

// kindRe matches the class subtitle of the card inside its chunk.
var kindRe = regexp.MustCompile(`caracter_pleno">\s*(.*?)\s*</p>`)

// cardLinkRe matches every link of the card with its href and title.
var cardLinkRe = regexp.MustCompile(`<a href="([^"]+)"[^>]*title="([^"]*)"`)

// documentParamsRe extracts the identity parameters of a card link:
// fecha=DD%2FMM%2FYYYY, sesion=N and tipo=N, URL-encoded inside the href.
var documentParamsRe = regexp.MustCompile(`[?&](fecha|sesion|tipo)=([^&"]+)`)

// The two document kinds of the links: tipo=1 is the orden del día, tipo=2
// the acta (SPIKE-05 §5.2, captured in `pleno/tipo1.headers` and
// `pleno/tipo2.headers`).
const (
	tipoOrdenDelDia = "1"
	tipoActa        = "2"
)

// kindByText are the class strings the index publishes, mapped onto the
// closed §4 vocabulary. Any other value means the index changed shape and
// stops the parse instead of being guessed into the model (P-04).
var kindByText = map[string]model.CouncilKind{
	"Ordinario":                model.KindOrdinaria,
	"Extraordinario":           model.KindExtraordinaria,
	"Extraordinario y Urgente": model.KindUrgente,
}

// parseSessionsPage parses one index page into its year and its session
// cards. The identity of every card comes from the href (fecha and sesion,
// SPIKE-05 §5.2: never counted); a card without an identity in its links is
// a page that changed shape and stops the parse. Document URLs are resolved
// against indexURL, the canonical page the capture documents.
func parseSessionsPage(body []byte, indexURL string) (int, []Session, error) {
	htmlText := string(body)
	yearMatch := yearHeadingRe.FindStringSubmatch(htmlText)
	if yearMatch == nil {
		return 0, nil, changed("el índice de sesiones no lleva el encabezado «Plenos celebrados en el año …»")
	}
	year, err := strconv.Atoi(yearMatch[1])
	if err != nil {
		return 0, nil, changed(fmt.Sprintf("el año del encabezado del índice no es un número: %q", yearMatch[1]))
	}
	base := strings.TrimSuffix(indexURL, "/") + "/"

	var sessions []Session
	cardChunks := dateTitleRe.FindAllStringSubmatchIndex(htmlText, -1)
	for i, loc := range cardChunks {
		dateText := htmlText[loc[2]:loc[3]]
		chunkEnd := len(htmlText)
		if i+1 < len(cardChunks) {
			chunkEnd = cardChunks[i+1][0]
		}
		chunk := htmlText[loc[0]:chunkEnd]
		s, err := parseCard(chunk, base)
		if err != nil {
			return 0, nil, err
		}
		_ = dateText
		sessions = append(sessions, s)
	}
	if len(sessions) == 0 {
		return 0, nil, changed("el índice de sesiones no lleva ninguna tarjeta de sesión")
	}
	return year, sessions, nil
}

// parseCard reads one card chunk: the class, and the identity (fecha,
// sesion) and document links the card carries. The day title of the card is
// decorative: the href carries the complete date (SPIKE-05 §5.2).
func parseCard(chunk, base string) (Session, error) {
	var s Session
	kindMatch := kindRe.FindStringSubmatch(chunk)
	if kindMatch == nil {
		return s, changed("una tarjeta de sesión del índice no lleva su clase (caracter_pleno)")
	}
	kindText := strings.Join(strings.Fields(kindMatch[1]), " ")
	kind, ok := kindByText[kindText]
	if !ok {
		return s, changed(fmt.Sprintf("clase de sesión desconocida en el índice: %q", kindText))
	}
	var fecha, sesion, extracto, orden, acta string
	for _, link := range cardLinkRe.FindAllStringSubmatch(chunk, -1) {
		href, title := link[1], strings.TrimSpace(link[2])
		params := map[string]string{}
		for _, p := range documentParamsRe.FindAllStringSubmatch(href, -1) {
			decoded, err := url.QueryUnescape(p[2])
			if err != nil {
				return s, changed(fmt.Sprintf("el enlace de la tarjeta lleva una fecha ilegible: %q", p[2]))
			}
			params[p[1]] = decoded
		}
		if params["fecha"] != "" {
			fecha = params["fecha"]
		}
		if params["sesion"] != "" {
			sesion = params["sesion"]
		}
		absolute := base + href
		switch {
		case strings.Contains(href, "extracto.php"):
			extracto = absolute
		case strings.Contains(href, "descarga-documento.php") && title != "":
			// The two document kinds share the same path; the tipo
			// parameter decides (tipo=1 orden del día, tipo=2 acta).
			switch params["tipo"] {
			case tipoOrdenDelDia:
				orden = absolute
			case tipoActa:
				acta = absolute
			default:
				return s, changed(fmt.Sprintf("el enlace de la tarjeta lleva un tipo de documento desconocido: %q", href))
			}
		}
	}
	if fecha == "" || sesion == "" {
		return s, changed("una tarjeta de sesión no lleva fecha ni número de sesión en sus enlaces")
	}
	day, month, year, err := parseSlashDate(fecha)
	if err != nil {
		return s, changed(fmt.Sprintf("la fecha de una tarjeta de sesión es ilegible: %q", fecha))
	}
	n, err := strconv.Atoi(sesion)
	if err != nil {
		return s, changed(fmt.Sprintf("el número de sesión de una tarjeta no es un número: %q", sesion))
	}
	id, err := sessionID(year, month, day, n)
	if err != nil {
		return s, err
	}
	return Session{
		ID:          id,
		Date:        newDate(year, time.Month(month), day),
		Kind:        kind,
		Sesion:      n,
		ExtractoURL: extracto,
		AgendaURL:   orden,
		MinutesURL:  acta,
	}, nil
}

// sessionID builds the stable identifier of a session from what the source
// publishes: `pleno-AAAA-MM-DD-sN` (S6: derivable from the fecha and the
// sesion of the href, never a position index).
func sessionID(year, month, day, sesion int) (string, error) {
	if year < 2000 || year > 2999 || month < 1 || month > 12 || day < 1 || day > 31 || sesion < 1 || sesion > 99 {
		return "", changed(fmt.Sprintf("los datos de la tarjeta no forman una fecha de sesión: %04d-%02d-%02d sesion=%d", year, month, day, sesion))
	}
	return fmt.Sprintf("pleno-%04d-%02d-%02d-s%d", year, month, day, sesion), nil
}

// parseSlashDate reads the DD/MM/YYYY date the card href carries
// (fecha=26%2F11%2F2026).
func parseSlashDate(text string) (day, month, year int, err error) {
	parts := strings.Split(text, "/")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("fecha sin tres partes: %q", text)
	}
	day, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0, err
	}
	month, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0, err
	}
	year, err = strconv.Atoi(parts[2])
	if err != nil {
		return 0, 0, 0, err
	}
	return day, month, year, nil
}
