package normativa

// This file parses the fields that only live inside the PDF text (SPIKE-03
// §3, task T2): the approval with its organ and day («Texto definitivo
// aprobado por el Pleno de 27 de marzo de 2025»), the BOP reference
// («BOP: nº 82, de 2 de mayo de 2025») and the explicit in-force day. It
// answers the shapes the two engines of internal/pdftext extract from the
// captured PDFs and never invents a date (P-04): what does not match the
// documented shapes stays null.

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
)

// headerWindow is how far into the extracted text the approval and the
// publication block may sit: on the whole corpus it is the first screen of
// the document. An approval sentence deeper in the body is prose, not the
// publication block, and must not manufacture a date.
const headerWindow = 4000

// coverWindow is how far into the text the BOP cover may sit: the
// instruction PDF is the boletín page itself and its cover carries the
// issue number and date in the first lines.
const coverWindow = 800

// approvalRe matches the two approval shapes of the corpus: «aprobado por
// el Pleno de 27 de marzo de 2025» and the elevation shape «se dio cuenta
// al Pleno de 17 de diciembre de 2020». The organ is captured without the
// article and must start with a capital letter, so a lowercase mention in
// prose never matches. Groups: 1 organ, 2 day, 3 month name, 4 year.
var approvalRe = regexp.MustCompile(
	`(?i)(?:aprobad[oa]s?\s+por|dio\s+cuenta\s+al)\s+(?:el\s+|la\s+)?` +
		`([A-ZÁÉÍÓÚÑÜ][a-záéíóúñü]{1,20}(?:\s+[a-záéíóúñü]{1,20})*)` +
		`\s+de\s+(\d{1,2})\s+de\s+([a-záéíóúñü]{3,12})\s+de\s+(\d{4})`)

// bulletinRe matches the publication line of the corpus: «BOP: nº 82, de 2
// de mayo de 2025», with the loose whitespace the Go engine extracts
// («BOP: nº  93, de ...»). Groups: 1 number, 2 day, 3 month name, 4 year.
var bulletinRe = regexp.MustCompile(
	`(?i)BOP:\s*n[ºo°]?\s*(\d{1,4})\s*,\s*de\s+(\d{1,2})\s+de\s+([a-záéíóúñü]{3,12})\s+de\s+(\d{4})`)

// bopCoverRe matches the cover of a PDF that is the boletín page itself
// (the instruction shape): «Nº 77 de 24/04/2017» on its own line. Groups:
// 1 number, 2 day, 3 month, 4 year.
var bopCoverRe = regexp.MustCompile(
	`(?m)^N[ºo°]\s*(\d{1,4})\s+de\s+(\d{1,2})/(\d{1,2})/(\d{4})\s*$`)

// inForceRe matches an explicit in-force day with a calendar date. A
// relative sentence («a partir del día siguiente al de su publicación»)
// names no day, so it never matches: in_force_from stays null (P-04).
// First alternative (groups 1-3): «Entrará en vigor el 12 de mayo de 2025»
// and «... el día 1 de marzo de 2024». Second (groups 4-6):
// «Entrada en vigor: 20/05/2009».
var inForceRe = regexp.MustCompile(
	`(?i)(?:entrar[áa]|entra)\s+en\s+vigor\s+(?:el\s+d[íi]a|el)\s+(\d{1,2})\s+de\s+([a-záéíóúñü]{3,12})\s+de\s+(\d{4})` +
		`|(?i)entrada\s+en\s+vigor:?\s*(\d{1,2})/(\d{1,2})/(\d{4})`)

// spanishMonths is the month table of the corpus: the Spanish names the PDF
// texts use, lower-case keys so the match is case-insensitive.
var spanishMonths = map[string]time.Month{
	"enero": time.January, "febrero": time.February, "marzo": time.March,
	"abril": time.April, "mayo": time.May, "junio": time.June,
	"julio": time.July, "agosto": time.August, "septiembre": time.September,
	"setiembre": time.September, "octubre": time.October,
	"noviembre": time.November, "diciembre": time.December,
}

// regTextFacts is what the extracted text answers about the publication
// block (S4): everything the text does not give stays null.
type regTextFacts struct {
	ApprovedBy  *string
	ApprovedAt  *model.Date
	Bulletin    *model.BulletinRef
	InForceFrom *model.Date
}

// parseRegulationText reads the publication block of an extracted PDF text
// (SPIKE-03 §3). The definitive approval wins over the initial one: the
// shape «aprobado, inicialmente, ... de cuya elevación a definitivo se dio
// cuenta al Pleno de <day>» answers the definitive day.
func parseRegulationText(text string) regTextFacts {
	var facts regTextFacts
	header := text
	if len(header) > headerWindow {
		header = header[:headerWindow]
	}
	facts.ApprovedBy, facts.ApprovedAt = parseApproval(header)
	facts.Bulletin = parseBulletin(header)
	if facts.Bulletin == nil {
		cover := text
		if len(cover) > coverWindow {
			cover = cover[:coverWindow]
		}
		facts.Bulletin = parseBoletinCover(cover)
	}
	facts.InForceFrom = parseInForce(text)
	return facts
}

// parseApproval reads the organ and the day of the approval. Among the
// matches of the header, the one whose preceding context names the
// definitive text wins («definitivo»): the initial approval of the iae
// shape is never the answer.
func parseApproval(header string) (*string, *model.Date) {
	locs := approvalRe.FindAllStringSubmatchIndex(header, -1)
	if len(locs) == 0 {
		return nil, nil
	}
	pick := -1
	for i, loc := range locs {
		contextStart := loc[0] - 120
		if contextStart < 0 {
			contextStart = 0
		}
		if strings.Contains(strings.ToLower(header[contextStart:loc[0]]), "definitivo") {
			pick = i
		}
	}
	if pick < 0 {
		pick = 0
	}
	loc := locs[pick]
	organ := strings.TrimSpace(header[loc[2]:loc[3]])
	day, ok := monthDate(header[loc[4]:loc[5]], header[loc[6]:loc[7]], header[loc[8]:loc[9]])
	if !ok {
		return nil, nil
	}
	return &organ, &day
}

// parseBulletin reads the «BOP: nº X, de <day>» line of the header.
func parseBulletin(header string) *model.BulletinRef {
	m := bulletinRe.FindStringSubmatch(header)
	if m == nil {
		return nil
	}
	day, ok := monthDate(m[2], m[3], m[4])
	if !ok {
		return nil
	}
	number := strings.TrimSpace(m[1])
	return &model.BulletinRef{
		Name:   "BOP",
		Number: &number,
		Date:   &day,
	}
}

// parseBoletinCover reads the issue number and date of a PDF that is the
// boletín page itself (NORM-03 T2: the instruction capture).
func parseBoletinCover(cover string) *model.BulletinRef {
	m := bopCoverRe.FindStringSubmatch(cover)
	if m == nil {
		return nil
	}
	day, ok := slashDate(m[2], m[3], m[4])
	if !ok {
		return nil
	}
	number := strings.TrimSpace(m[1])
	return &model.BulletinRef{
		Name:   "BOP",
		Number: &number,
		Date:   &day,
	}
}

// parseInForce reads an explicit in-force day anywhere in the text: the
// clause usually closes the document, not the header. The regex carries two
// alternatives with disjoint group numbers, so the non-empty group pair
// decides which shape matched.
func parseInForce(text string) *model.Date {
	m := inForceRe.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	if m[4] != "" {
		return slashDatePtr(m[4], m[5], m[6])
	}
	return monthDatePtr(m[1], m[2], m[3])
}

// monthDate turns the day/month-name/year captures into a calendar day. An
// unknown month or a day outside the calendar is a non-match, never a
// clamped date (P-04).
func monthDate(day, name, year string) (model.Date, bool) {
	d, err := strconv.Atoi(day)
	if err != nil {
		return model.Date{}, false
	}
	month, ok := spanishMonths[strings.ToLower(name)]
	if !ok {
		return model.Date{}, false
	}
	y, err := strconv.Atoi(year)
	if err != nil {
		return model.Date{}, false
	}
	if d < 1 || d > daysIn(month, y) {
		return model.Date{}, false
	}
	return model.NewDate(y, month, d), true
}

func monthDatePtr(day, name, year string) *model.Date {
	d, ok := monthDate(day, name, year)
	if !ok {
		return nil
	}
	return &d
}

// slashDate turns the dd/mm/yyyy captures into a calendar day, with the
// same no-invention rule (P-04).
func slashDate(day, month, year string) (model.Date, bool) {
	d, err := strconv.Atoi(day)
	if err != nil {
		return model.Date{}, false
	}
	mm, err := strconv.Atoi(month)
	if err != nil {
		return model.Date{}, false
	}
	y, err := strconv.Atoi(year)
	if err != nil {
		return model.Date{}, false
	}
	if mm < 1 || mm > 12 || d < 1 || d > daysIn(time.Month(mm), y) {
		return model.Date{}, false
	}
	return model.NewDate(y, time.Month(mm), d), true
}

func slashDatePtr(day, month, year string) *model.Date {
	d, ok := slashDate(day, month, year)
	if !ok {
		return nil
	}
	return &d
}

// daysIn answers the number of days of one month, so «31 de febrero» never
// becomes a date.
func daysIn(m time.Month, year int) int {
	if m == time.February && isLeap(year) {
		return 29
	}
	return []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[m-1]
}

func isLeap(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
