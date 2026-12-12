package mcp

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
)

// This file holds the answer plumbing every tool shares: the JSON contract
// of the CLI command, re-rendered into a tool result. Success renders the
// §6.1 envelope; a typed error of internal/errs renders the §6.3 envelope
// with IsError, so the client sees the same types and exit codes the CLI
// reports. Anything else is an internal error of §6.3 (exit code 1).

// successResult renders the §6.1 envelope with the items of one use-case
// answer and its meta block. items holds one entry per data element.
func successResult(meta output.Meta, items []any) (ToolResult, error) {
	raws := make([]json.RawMessage, 0, len(items))
	for _, item := range items {
		b, err := marshalItem(item)
		if err != nil {
			return ToolResult{}, err
		}
		raws = append(raws, b)
	}
	var buf bytes.Buffer
	if err := output.JSON(&buf, output.Envelope{Data: raws, Meta: meta}); err != nil {
		return ToolResult{}, err
	}
	return ToolResult{Text: buf.String()}, nil
}

// errorResult renders the §6.3 envelope of the error as a tool error.
func errorResult(err error) ToolResult {
	var e *errs.Error
	if !errors.As(err, &e) {
		e = errs.New(errs.TypeInternal, "")
	}
	var buf bytes.Buffer
	// The envelope encoding of a typed error cannot fail; a failure here
	// would be a bug of internal/errs, and the result the client sees stays
	// an internal error either way.
	if err := errs.JSON(&buf, e); err != nil {
		e = errs.New(errs.TypeInternal, "")
		buf.Reset()
		_ = errs.JSON(&buf, e)
	}
	return ToolResult{Text: buf.String(), IsError: true}
}

// marshalItem encodes one data item without HTML escaping, so URLs and
// titles with «&» stay readable in the JSON contract — the same rule the
// renderers of internal/cli apply.
func marshalItem(v any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
