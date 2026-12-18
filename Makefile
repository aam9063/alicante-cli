# alicante-cli Makefile.
# All checking logic lives in scripts/check.sh: it is the single source of
# truth for "green", so this file never duplicates the linter list.

BIN_DIR := bin

.PHONY: help build test check golden bench fmt tidy tui-smoke browser-e2e

## help: list available targets (default)
help:
	@echo "alicante-cli targets:"
	@echo "  build          build the alicante binary into ./bin"
	@echo "  test           run the test suite"
	@echo "  check          full quality gate (delegates to scripts/check.sh)"
	@echo "  golden         run golden-file contract tests"
	@echo "  bench          run benchmarks (parsers and hot paths)"
	@echo "  fmt            format all Go sources"
	@echo "  tidy           run go mod tidy"
	@echo "  tui-smoke      golden screens of the TUI home with teatest (80x24, 120x40)"
	@echo "  browser-e2e    the tramitar browser end to end against the fake sede (Chrome headless)"
	@echo "  preview        render the TUI frames to stdout, without a terminal"
	@echo "  preview-color  write preview/tui.html (exact colour) and preview/banner.png"

## build: build the alicante binary
build:
	go build -o $(BIN_DIR)/ ./cmd/alicante

## test: run the test suite
test:
	go test ./...

## check: full quality gate; the logic lives in scripts/check.sh
check:
	bash scripts/check.sh

## golden: run golden-file contract tests
golden:
	go test ./... -run Golden

## bench: run benchmarks
bench:
	go test ./... -run '^$$' -bench . -benchmem

## tui-smoke: golden screens of the TUI home with teatest (80x24 and 120x40)
tui-smoke:
	go test ./internal/tui/ -run TestSmoke

## browser-e2e: the tramitar browser against the fake sede (needs Chrome)
browser-e2e:
	go test -tags browser ./internal/browser/ -count=1

## preview: render the TUI frames to stdout, without a terminal
preview:
	NO_COLOR=1 ALICANTE_FIXTURES=1 go run ./tools/tuipreview

## preview-color: write the screens with their exact colour, and the banner as a PNG
preview-color:
	go run ./tools/tuipreview -html preview/tui.html -png preview/banner.png

## fmt: format all Go sources
fmt:
	gofmt -w .

## tidy: tidy the Go module files
tidy:
	go mod tidy
