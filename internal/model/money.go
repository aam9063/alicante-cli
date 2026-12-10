package model

import "time"

// Tender is a public contract published on PLACSP (ARRANQUE §4, SRC-TRANSP).
type Tender struct {
	Base
	PlacspID string     `json:"placsp_id"`
	Title    string     `json:"title"`
	Type     *string    `json:"type"`
	Status   *string    `json:"status"`
	Budget   *float64   `json:"budget"`
	Deadline *time.Time `json:"deadline"`
	Awardee  *string    `json:"awardee"`
	URL      string     `json:"url"`
}

func (Tender) isEntity() {}

// Grant is a subsidy published with a BDNS code (ARRANQUE §4).
type Grant struct {
	Base
	BDNSCode      string   `json:"bdns_code"`
	Title         string   `json:"title"`
	Budget        *float64 `json:"budget"`
	OpenFrom      *Date    `json:"open_from"`
	OpenTo        *Date    `json:"open_to"`
	Beneficiaries []string `json:"beneficiaries"`
	URL           string   `json:"url"`
}

func (Grant) isEntity() {}

// TaxPeriod is a voluntary collection period of the tributos calendar
// (ARRANQUE §4, SRC-TRIB).
type TaxPeriod struct {
	Base
	Tax             string  `json:"tax"`
	From            *Date   `json:"from"`
	To              *Date   `json:"to"`
	DirectDebitDate *Date   `json:"direct_debit_date"`
	RuleNote        *string `json:"rule_note"`
}

func (TaxPeriod) isEntity() {}

// HolidayScope is how far a non-working day reaches (ARRANQUE §4).
type HolidayScope string

// The scopes of a holiday.
const (
	ScopeNacional   HolidayScope = "nacional"
	ScopeAutonomico HolidayScope = "autonomico"
	ScopeLocal      HolidayScope = "local"
)

// Holiday is an official non-working day (ARRANQUE §4, SRC-SEDE). The page
// publishes the date and the name in prose; the scope is only filled when
// the page marks the day itself (T2), so it stays explicit null otherwise
// (P-04).
type Holiday struct {
	Base
	Date  Date          `json:"date"`
	Scope *HolidayScope `json:"scope"`
	Name  string        `json:"name"`
}

func (Holiday) isEntity() {}

// HolidayCheckView is the JSON shape of one `holidays check` answer
// (SEDE-02): the checked date, the verdict the published calendar supports,
// the weekend mark of the rule the page states and the listed day when the
// date is one (null otherwise, P-04).
type HolidayCheckView struct {
	Date    string   `json:"date"`
	Verdict string   `json:"verdict"`
	Weekend bool     `json:"weekend"`
	Holiday *Holiday `json:"holiday"`
}

// DeadlineStatus is the vocabulary of tramites-cli docs/plazos.md, shared so
// both CLIs speak the same language (ARRANQUE §4): assumed, provisional,
// pending_human_decision...
type DeadlineStatus string

// The statuses named by the shared vocabulary.
const (
	DeadlineAssumed              DeadlineStatus = "assumed"
	DeadlineProvisional          DeadlineStatus = "provisional"
	DeadlinePendingHumanDecision DeadlineStatus = "pending_human_decision"
)

// Deadline is a legal deadline (ARRANQUE §4). It reuses the vocabulary of
// tramites-cli docs/plazos.md; Date and Time stay null when only the day or
// nothing at all is known.
type Deadline struct {
	Base
	Title  string         `json:"title"`
	Date   *Date          `json:"date"`
	Time   *Clock         `json:"time"`
	Status DeadlineStatus `json:"status"`
}

func (Deadline) isEntity() {}
