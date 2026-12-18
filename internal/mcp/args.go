package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// This file holds the argument plumbing every tool shares: the client sends
// a JSON object, the tool reads typed values out of it, and anything it
// cannot answer honestly is a usage error of §6.3 (exit code 2), never a
// silent ignore (§5.2). Unknown argument names are refused, so a client
// that sends a misspelled filter learns it instead of asking a different
// question than the one it asked.

// args is the decoded argument object of one tools/call.
type args map[string]any

// usagef builds the typed usage error a bad argument answers with.
func usagef(format string, a ...any) error {
	return errs.Newf(errs.TypeUsage, format, a...)
}

// decodeArgs decodes the raw arguments of a tools/call into args. Empty or
// null arguments are an empty object.
func decodeArgs(raw json.RawMessage) (args, error) {
	if len(raw) == 0 {
		return args{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, usagef("Los argumentos de la herramienta no son un objeto JSON válido.")
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

// check refuses every argument the tool does not declare in its schema.
func (a args) check(known ...string) error {
	knownSet := make(map[string]bool, len(known))
	for _, k := range known {
		knownSet[k] = true
	}
	for name := range a {
		if !knownSet[name] {
			return usagef("Argumento desconocido: «%s».", name)
		}
	}
	return nil
}

// str reads an optional string argument.
func (a args) str(name string) (string, bool, error) {
	v, present := a[name]
	if !present || v == nil {
		return "", false, nil
	}
	s, ok := v.(string)
	if !ok {
		return "", false, usagef("El argumento «%s» debe ser un texto.", name)
	}
	return s, true, nil
}

// integer reads an optional integer argument. Numbers arrive as float64.
func (a args) integer(name string) (int, bool, error) {
	v, present := a[name]
	if !present || v == nil {
		return 0, false, nil
	}
	n, ok := v.(float64)
	if !ok {
		return 0, false, usagef("El argumento «%s» debe ser un número entero.", name)
	}
	if n != float64(int(n)) {
		return 0, false, usagef("El argumento «%s» debe ser un número entero.", name)
	}
	return int(n), true, nil
}

// boolean reads an optional boolean argument.
func (a args) boolean(name string) (bool, bool, error) {
	v, present := a[name]
	if !present || v == nil {
		return false, false, nil
	}
	b, ok := v.(bool)
	if !ok {
		return false, false, usagef("El argumento «%s» debe ser verdadero o falso.", name)
	}
	return b, true, nil
}

// number reads an optional real-number argument.
func (a args) number(name string) (float64, bool, error) {
	v, present := a[name]
	if !present || v == nil {
		return 0, false, nil
	}
	n, ok := v.(float64)
	if !ok {
		return 0, false, usagef("El argumento «%s» debe ser un número.", name)
	}
	return n, true, nil
}

// strList reads an optional array-of-strings argument.
func (a args) strList(name string) ([]string, bool, error) {
	v, present := a[name]
	if !present || v == nil {
		return nil, false, nil
	}
	items, ok := v.([]any)
	if !ok {
		return nil, false, usagef("El argumento «%s» debe ser una lista de textos.", name)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			return nil, false, usagef("El argumento «%s» debe ser una lista de textos.", name)
		}
		out = append(out, s)
	}
	return out, true, nil
}

// date reads an optional AAAA-MM-DD argument into a model.Date.
func (a args) date(name string) (*model.Date, bool, error) {
	raw, present, err := a.str(name)
	if err != nil || !present || raw == "" {
		return nil, present, err
	}
	d, err := model.ParseDate(raw)
	if err != nil {
		return nil, true, usagef("El argumento «%s» %q no es una fecha: usa el formato AAAA-MM-DD.", name, raw)
	}
	return &d, true, nil
}

// limit reads the common limit argument and refuses a negative value
// before anything reaches a source (§5.2).
func (a args) limit() (int, error) {
	limit, present, err := a.integer("limit")
	if err != nil {
		return 0, err
	}
	if present && limit < 0 {
		return 0, usagef("El argumento «limit» no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	return limit, nil
}

// cacheFlags reads the common refresh and offline arguments (§5.2). The
// server is a long-lived process, so the in-process caches of the sources
// exist: offline passes through to the use case, which answers honestly
// when the cache has nothing to serve.
func (a args) cacheFlags() (refresh bool, offline bool, err error) {
	if refresh, _, err = a.boolean("refresh"); err != nil {
		return false, false, err
	}
	if offline, _, err = a.boolean("offline"); err != nil {
		return false, false, err
	}
	return refresh, offline, nil
}

// serviceToken is the SERVICE token the cita tools take: `<área>-<cola>`,
// the union alicante-cli defines because the source has no compound code.
// It normalises the token exactly like parseServiceToken in the CLI (JD-A-003):
// trim and upper-case the whole token and each part, so " r-a " books the
// same gestión R-A the CLI books.
func serviceToken(raw string) (area, queue string, err error) {
	upper := strings.ToUpper(strings.TrimSpace(raw))
	area, queue, found := strings.Cut(upper, "-")
	area, queue = strings.TrimSpace(area), strings.TrimSpace(queue)
	if !found || area == "" || queue == "" {
		return "", "", usagef("El servicio %q no tiene la forma ÁREA-COLA (por ejemplo R-A, Sanciones de Tráfico).", raw)
	}
	return area, queue, nil
}

// This section builds the JSON Schema (draft 2020-12) each tool declares.
// The schemas stay small on purpose: they mirror the flags of the CLI row,
// not the whole contract of the source.

// prop is one property of a tool input schema.
type prop struct {
	typ      string
	desc     string
	enum     []string
	itemType string
	itemEnum []string
}

func stringProp(desc string) prop { return prop{typ: "string", desc: desc} }
func enumProp(desc string, values ...string) prop {
	return prop{typ: "string", desc: desc, enum: values}
}
func intProp(desc string) prop    { return prop{typ: "integer", desc: desc} }
func boolProp(desc string) prop   { return prop{typ: "boolean", desc: desc} }
func numberProp(desc string) prop { return prop{typ: "number", desc: desc} }
func dateProp(desc string) prop   { return prop{typ: "string", desc: desc} }

// strListProp builds an array property whose items are strings, optionally
// closed to an enum.
func strListProp(desc string, enum ...string) prop {
	return prop{typ: "array", desc: desc, itemType: "string", itemEnum: enum}
}

// objectSchema marshals the input schema of a tool: type object, the named
// properties, no additional ones.
func objectSchema(required []string, props map[string]prop) json.RawMessage {
	schema := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
	}
	properties := make(map[string]any, len(props))
	for name, p := range props {
		entry := map[string]any{"type": p.typ, "description": p.desc}
		if len(p.enum) > 0 {
			entry["enum"] = p.enum
		}
		if p.typ == "array" {
			item := map[string]any{"type": p.itemType}
			if len(p.itemEnum) > 0 {
				item["enum"] = p.itemEnum
			}
			entry["items"] = item
		}
		properties[name] = entry
	}
	schema["properties"] = properties
	if len(required) > 0 {
		schema["required"] = required
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(schema); err != nil {
		// A schema of literals cannot fail to encode; a panic would be
		// equally unreachable, and the error path keeps the handler honest.
		panic(fmt.Sprintf("mcp: encoding input schema: %v", err))
	}
	return json.RawMessage(bytes.TrimRight(buf.Bytes(), "\n"))
}
