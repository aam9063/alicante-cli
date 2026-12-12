#!/usr/bin/env bash
# check.sh is the single source of truth for the "green" gate of alicante-cli.
# The Makefile and CI both delegate here; the linter list is defined only in
# this file.
#
# Usage: scripts/check.sh [--strict]
#   --strict  treat a missing optional tool (staticcheck, govulncheck) as a
#             failure instead of a skip.
#
# Runs on Linux, macOS and Git Bash on Windows. Does not require make.
set -euo pipefail

strict=false
for arg in "$@"; do
  case "$arg" in
    --strict) strict=true ;;
    *)
      echo "check.sh: unknown argument: $arg" >&2
      exit 2
      ;;
  esac
done

# Always run from the repository root, whatever the caller's cwd is.
cd "$(dirname "$0")/.."

step() { echo "==> $*"; }

skip_or_fail() {
  local tool="$1"
  if [ "$strict" = true ]; then
    echo "FAIL: $tool is required with --strict (CI installs it)" >&2
    exit 1
  fi
  echo "SKIP: $tool not installed (CI installs it)"
}

step "gofmt"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
  echo "gofmt found unformatted files:" >&2
  echo "$unformatted" >&2
  exit 1
fi

step "go build ./..."
go build ./...

step "go vet ./..."
go vet ./...

if command -v staticcheck >/dev/null 2>&1; then
  step "staticcheck ./..."
  staticcheck ./...
else
  skip_or_fail staticcheck
fi

if command -v govulncheck >/dev/null 2>&1; then
  step "govulncheck ./..."
  govulncheck ./...
else
  skip_or_fail govulncheck
fi

step "go test ./..."
go test ./...
# The import-architecture rules of AGENTS.md §5.1 (QA-01) are part of the test
# suite: internal/archtest runs with `go test ./...` above.

# The golden screens of the TUI home (UX-01, S4) run separately: teatest is
# slower than a plain test, and the Makefile exposes them as `make tui-smoke`.
step "tui-smoke"
go test ./internal/tui/ -run TestSmoke

# The QA-01 checks report every failure instead of stopping at the first:
# the owner fixes all the missing docs/scrubs in one pass.
check_failed=0
run_check() {
  step "$*"
  if bash "$@"; then
    :
  else
    check_failed=1
  fi
}

run_check scripts/lint_comments.sh
run_check scripts/scan_pii.sh
run_check scripts/scan_pii.sh --self-test
run_check scripts/check_legal.sh
run_check scripts/check_feature_map.sh
run_check scripts/check_pdf_engine.sh

if [ "$check_failed" -ne 0 ]; then
  echo "==> check: FAILED (see the FALLO lines above)" >&2
  exit 1
fi

echo "==> check: OK"
