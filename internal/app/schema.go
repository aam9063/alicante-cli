package app

import (
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/schemas"
)

// This file holds the use case of the `schema` row (OPS-02, ARRANQUE §6.2):
// the JSON Schema of the contract, served from the files the binary carries.
// It reads no source, no cache and no store, and it does not wrap the answer
// in the §6.1 envelope: the schema itself is the document §6.2 promises.

// SchemaResult is the answer of `alicante schema NAME`.
type SchemaResult struct {
	// Name is the schema name the person asked for (the file without .json).
	Name string
	// Doc is the schema file, byte for byte as it is versioned.
	Doc []byte
}

// Schema returns the schema called name. An unknown name is a usage error that
// lists the ones the binary carries, so an agent can recover without guessing.
func (a *App) Schema(name string) (SchemaResult, error) {
	doc, err := schemas.Doc(name)
	if err != nil {
		return SchemaResult{}, unknownSchema(name)
	}
	return SchemaResult{Name: name, Doc: doc}, nil
}

// SchemaNames lists the schema names the binary carries, alphabetically.
func (a *App) SchemaNames() ([]string, error) {
	names, err := schemas.Names()
	if err != nil {
		return nil, err
	}
	return names, nil
}

// unknownSchema builds the usage error of a name that is not in the binary.
func unknownSchema(name string) *errs.Error {
	names, err := schemas.Names()
	if err != nil || len(names) == 0 {
		return errs.Newf(errs.TypeUsage, "No hay ningún esquema llamado %q.", name)
	}
	e := errs.Newf(errs.TypeUsage, "No hay ningún esquema llamado %q: los disponibles son %s.", name, strings.Join(names, ", "))
	return e
}
