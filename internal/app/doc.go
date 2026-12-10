// Package app is the use-case layer of alicante-cli and the only door that
// internal/cli, internal/mcp and internal/tui may use to reach the data layer
// (AGENTS.md §5.1): the layers accept a query, ask the source package for the
// data, wrap the result in the response meta of §6.1 (source, freshness and
// cache state) and return it. They own no HTTP, no HTML/RSS, no storage.
package app
