package placsp

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// The XML shapes of the syndication channel. The capture the parser is
// pinned to is testdata/publicaciones/placsp/licitaciones.fixture.atom.txt
// (2026-12-12): the channel header, five real entries of other órganos from
// the truncated copy the owner provided, and the real entry of the
// Ayuntamiento de Alicante (69/26) from the complete copy of the same
// snapshot — the provenance comment inside the file says what came from
// each copy. Atom entry with a CODICE cac-place-ext:ContractFolderStatus
// inside. The element names are namespace-prefixed in the feed; the struct
// tags match local names only, so the namespaces the channel prefixes never
// break the parse.

// parsedFeed is the whole page before the emisor filter: the channel stamps
// and every entry it carried.
type parsedFeed struct {
	channelUpdated string
	nextURL        string
	entries        []rawTender
}

// rawTender is one entry of the feed before the emisor criterion runs:
// everything the licitación carries of what §6 normalizes (S6). The fields
// the command does not serve — pliegos, tender results, adjudicatario data,
// contacts — are read by encoding/xml and dropped here: nothing of the
// bodies or the award is ever kept (S6: se enlaza, no se descarga; S8).
type rawTender struct {
	id           string
	expediente   string
	status       string
	organ        string
	dir3         string
	typeCode     string
	budgetAmount string
	currency     string
	title        string
	publishedAt  string
	deadlineDate *string
	deadlineTime *string
	url          string
}

// atomFeed matches the channel envelope: the header (author, id, links,
// title, updated, at:deleted-entry tombstones) and the entries.
type atomFeed struct {
	XMLName xml.Name    `xml:"feed"`
	Updated string      `xml:"updated"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
	// The at:deleted-entry tombstones of the channel header decode and drop:
	// encoding/xml skips elements no field names.
}

// atomLink is one link of the channel: rel="self", rel="first", rel="next".
type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
}

// atomEntry is one entry: the Atom part (id, link, summary, title, updated)
// and the CODICE ContractFolderStatus inside.
type atomEntry struct {
	ID      string       `xml:"id"`
	Link    []atomLink   `xml:"link"`
	Title   string       `xml:"title"`
	Updated string       `xml:"updated"`
	Folder  folderStatus `xml:"ContractFolderStatus"`
}

// folderStatus is the CODICE body of an entry: the expediente, the state,
// the contracting parties and the procurement project. The elements the
// command never serves (TenderResult, TenderingTerms, LegalDocumentReference,
// ValidNoticeInfo) decode and drop.
type folderStatus struct {
	Expediente string             `xml:"ContractFolderID"`
	StatusCode string             `xml:"ContractFolderStatusCode"`
	Parties    []contractingParty `xml:"LocatedContractingParty"`
	Project    procurementProject `xml:"ProcurementProject"`
	Process    tenderingProcess   `xml:"TenderingProcess"`
}

// contractingParty is one cac-place-ext:LocatedContractingParty: the órgano
// that contracts. Its cac:Party carries the DIR3 identification and the
// name; the ParentLocatedParty chain (the administrative hierarchy above it)
// carries DIR3 codes of OTHER organisms, so the criterion never reads it.
type contractingParty struct {
	Party party `xml:"Party"`
}

// party is the cac:Party of an órgano: its identifications (DIR3, NIF,
// ID_PLATAFORMA) and its published name.
type party struct {
	Identifications []schemeID `xml:"PartyIdentification>ID"`
	Name            string     `xml:"PartyName>Name"`
}

// schemeID is one identification: its schemeName attribute says which one it
// is, the text the value.
type schemeID struct {
	Scheme string `xml:"schemeName,attr"`
	Value  string `xml:",chardata"`
}

// procurementProject is the cac:ProcurementProject of an entry: the title it
// publishes, the contract TypeCode (the real vocabulary of --type) and the
// budget.
type procurementProject struct {
	Name     string       `xml:"Name"`
	TypeCode string       `xml:"TypeCode"`
	Budget   budgetAmount `xml:"BudgetAmount"`
}

// budgetAmount carries the two amounts the source publishes. The presupuesto
// base de licitación is TaxExclusiveAmount —the amount without VAT, and the one
// the channel's own summary line names («Importe: 42510.69 EUR» for the entry
// 69/26, whose TotalAmount with VAT is 46761.76)— so that is the amount served,
// with TotalAmount as the fallback for an entry that publishes only one.
type budgetAmount struct {
	TaxExclusive moneyValue `xml:"TaxExclusiveAmount"`
	Total        moneyValue `xml:"TotalAmount"`
}

// moneyValue is one amount: the currencyID attribute and the value.
type moneyValue struct {
	Currency string `xml:"currencyID,attr"`
	Value    string `xml:",chardata"`
}

// tenderingProcess holds the periods of the tramitación; only the submission
// deadline of the licitación is read. The TenderingProcess also carries
// other periods (DocumentAvailabilityPeriod,
// ParticipationRequestReceptionPeriod): the path in folderStatus selects
// only the submission one.
type tenderingProcess struct {
	Deadline submissionPeriod `xml:"TenderSubmissionDeadlinePeriod"`
}

// submissionPeriod is the cac:TenderSubmissionDeadlinePeriod: the date and
// time the offers have to be in by.
type submissionPeriod struct {
	EndDate string `xml:"EndDate"`
	EndTime string `xml:"EndTime"`
}

// parseFeed reads one page of the syndication channel. The entries it
// answers keep the order the channel serves them in (P-04). An unexpected
// shape stops the parse with source_changed (exit 7), never a guess (S11):
// the error messages name what was not there.
func parseFeed(body []byte) (parsedFeed, error) {
	var feed atomFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return parsedFeed{}, changed(fmt.Sprintf("el cuerpo del canal de sindicación no es el ATOM de PLACSP: %v", err))
	}
	if feed.Updated == "" && len(feed.Entries) == 0 {
		return parsedFeed{}, changed("el cuerpo no tiene la forma del canal de sindicación (sin updated y sin entradas)")
	}
	parsed := parsedFeed{channelUpdated: strings.TrimSpace(feed.Updated)}
	for _, l := range feed.Links {
		if l.Rel == "next" {
			parsed.nextURL = strings.TrimSpace(l.Href)
		}
	}
	for _, entry := range feed.Entries {
		tender, err := parseEntry(entry)
		if err != nil {
			return parsedFeed{}, err
		}
		parsed.entries = append(parsed.entries, tender)
	}
	return parsed, nil
}

// parseEntry normalizes one entry to a rawTender. The id, the link, the
// title, the updated, the expediente and the state are required: an entry
// without any of them is a shape the channel no longer documents (S11). The
// TypeCode and the budget are served as the source publishes them, null when
// the entry leaves them out.
func parseEntry(entry atomEntry) (rawTender, error) {
	id := strings.TrimSpace(entry.ID)
	if id == "" {
		return rawTender{}, changed("una entrada del canal no tiene id")
	}
	href := ""
	for _, l := range entry.Link {
		if href == "" {
			href = strings.TrimSpace(l.Href)
		}
	}
	if href == "" {
		return rawTender{}, changed(fmt.Sprintf("la entrada %s del canal no tiene enlace al anuncio", id))
	}
	title := strings.TrimSpace(entry.Title)
	if title == "" {
		return rawTender{}, changed(fmt.Sprintf("la entrada %s del canal no tiene título", id))
	}
	publishedAt := strings.TrimSpace(entry.Updated)
	if publishedAt == "" {
		return rawTender{}, changed(fmt.Sprintf("la entrada %s del canal no tiene fecha de publicación (updated)", id))
	}
	expediente := strings.TrimSpace(entry.Folder.Expediente)
	if expediente == "" {
		return rawTender{}, changed(fmt.Sprintf("la entrada %s del canal no tiene expediente (ContractFolderID)", id))
	}
	status := strings.TrimSpace(entry.Folder.StatusCode)
	if status == "" {
		return rawTender{}, changed(fmt.Sprintf("la entrada %s del canal no tiene estado (ContractFolderStatusCode)", id))
	}
	tender := rawTender{
		id:          id,
		expediente:  expediente,
		status:      status,
		title:       title,
		publishedAt: publishedAt,
		url:         href,
		typeCode:    strings.TrimSpace(entry.Folder.Project.TypeCode),
	}
	// The presupuesto base de licitación is the amount without VAT; an entry
	// that only publishes the total with VAT still gets its amount served.
	amount := entry.Folder.Project.Budget.TaxExclusive
	if amount.Value == "" && amount.Currency == "" {
		amount = entry.Folder.Project.Budget.Total
	}
	if amount.Value != "" || amount.Currency != "" {
		tender.budgetAmount = strings.TrimSpace(amount.Value)
		tender.currency = strings.TrimSpace(amount.Currency)
	}
	// The órgano of the entry: the first LocatedContractingParty's own
	// cac:Party, with its DIR3 (the criterion, S5) and its published name.
	if len(entry.Folder.Parties) > 0 {
		cp := entry.Folder.Parties[0]
		tender.organ = strings.TrimSpace(cp.Party.Name)
		for _, id2 := range cp.Party.Identifications {
			if strings.TrimSpace(id2.Scheme) == "DIR3" {
				tender.dir3 = strings.TrimSpace(id2.Value)
				break
			}
		}
	}
	if entry.Folder.Process.Deadline.EndDate != "" {
		date := strings.TrimSpace(entry.Folder.Process.Deadline.EndDate)
		tender.deadlineDate = &date
	}
	if entry.Folder.Process.Deadline.EndTime != "" {
		hour := strings.TrimSpace(entry.Folder.Process.Deadline.EndTime)
		tender.deadlineTime = &hour
	}
	return tender, nil
}
