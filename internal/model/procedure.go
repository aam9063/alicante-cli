package model

import "github.com/aam9063/alicante-cli/internal/output"

// ProcedureAuth is how a procedure asks the person to identify (ARRANQUE §4).
type ProcedureAuth string

// The identification methods a procedure may require.
const (
	AuthNone        ProcedureAuth = "none"
	AuthClave       ProcedureAuth = "clave"
	AuthCertificate ProcedureAuth = "certificate"
)

// DocumentRef is a form or annex attached to a procedure or a job call
// (ARRANQUE §4, documents[]).
type DocumentRef struct {
	Title string  `json:"title"`
	URL   *string `json:"url"`
}

// Procedure is a procedure of the sede electronica catalog (ARRANQUE §4,
// SRC-TRAMITES). Its Handoff is the object of §6.4, owned by internal/output:
// what only the person can do when the procedure needs identification or
// signing that this program never performs (P-10).
type Procedure struct {
	Base
	Title       string          `json:"title"`
	Area        *string         `json:"area"`
	Description *string         `json:"description"`
	Documents   []DocumentRef   `json:"documents"`
	Places      []string        `json:"places"`
	OnlineURL   *string         `json:"online_url"`
	Auth        *ProcedureAuth  `json:"auth"`
	Handoff     *output.Handoff `json:"handoff"`
}

func (Procedure) isEntity() {}
