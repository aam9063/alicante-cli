package store

// RegulationRow is the stored form of ARRANQUE §4 `Regulation`. The bulletin
// is flattened into three columns; the articles live in their own table.
type RegulationRow struct {
	ID             string
	Title          string
	Kind           string
	Subkind        string
	Area           string
	ApprovedBy     string
	ApprovedAt     string
	BulletinName   string
	BulletinNumber string
	BulletinDate   string
	InForceFrom    string
	PDFURL         string
	SHA256         string
	Source         string
	SourceURL      string
	RetrievedAt    string
}

// ArticleRow is the stored form of ARRANQUE §4 `Article`, minus the
// regulation it belongs to (ReplaceArticles takes it as a parameter).
type ArticleRow struct {
	Number  string
	Heading string
	Text    string
	Path    string
}

// ArticleHit is one search result: the article it points at plus a fragment
// of the original (not folded) text around the first match.
type ArticleHit struct {
	RegulationID  string
	ArticleNumber string
	Heading       string
	Path          string
	Fragment      string
}

// JobStatusRow is one observed state of a job call (oposición) in
// job_status_history.
type JobStatusRow struct {
	JobYear    int
	Nconv      string
	Status     string
	ObservedAt string
}

// FacilityRow is the stored form of one facility sheet `places sync`
// indexed (DIA-02, SRC-EQUIP): the address and the schedule exactly as the
// sheet divides them (the schedule as one verbatim line per block
// element), plus the sha256 of the body the incremental walk compares.
type FacilityRow struct {
	Slug        string
	Title       string
	Kind        string
	Lineage     string
	Address     string
	Phones      string
	Email       string
	Schedule    string
	Description string
	District    string
	GuideURL    string
	Latitude    *float64
	Longitude   *float64
	PublishedAt string
	ChangedAt   string
	SourceURL   string
	RetrievedAt string
	SHA256      string
}
