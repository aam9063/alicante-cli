package model

// BulletinName is the official bulletin an announcement was published in
// (ARRANQUE §4).
type BulletinName string

// The bulletins alicante-cli follows.
const (
	BulletinBOP  BulletinName = "BOP"
	BulletinBOE  BulletinName = "BOE"
	BulletinDOGV BulletinName = "DOGV"
)

// BulletinEntry is an announcement in an official bulletin (ARRANQUE §4).
type BulletinEntry struct {
	Base
	Bulletin BulletinName `json:"bulletin"`
	Number   *string      `json:"number"`
	Date     Date         `json:"date"`
	Issuer   *string      `json:"issuer"`
	Title    string       `json:"title"`
	Kind     *string      `json:"kind"`
	URL      string       `json:"url"`
	PDFURL   *string      `json:"pdf_url"`
}

func (BulletinEntry) isEntity() {}

// CouncilBody is the body that holds a session (ARRANQUE §4, SRC-PLENO).
type CouncilBody string

// The bodies of the municipal government.
const (
	BodyPleno CouncilBody = "pleno"
	BodyJGL   CouncilBody = "jgl"
)

// CouncilKind is the type of session (ARRANQUE §4).
type CouncilKind string

// The kinds of session.
const (
	KindOrdinaria      CouncilKind = "ordinaria"
	KindExtraordinaria CouncilKind = "extraordinaria"
	KindUrgente        CouncilKind = "urgente"
)

// CouncilSession is a Pleno or Junta de Gobierno Local session (ARRANQUE §4,
// SRC-PLENO).
type CouncilSession struct {
	Base
	Body       CouncilBody  `json:"body"`
	Number     *int         `json:"number"`
	Kind       *CouncilKind `json:"kind"`
	Date       Date         `json:"date"`
	Agenda     []string     `json:"agenda"`
	StreamURL  *string      `json:"stream_url"`
	MinutesURL *string      `json:"minutes_url"`
}

func (CouncilSession) isEntity() {}
