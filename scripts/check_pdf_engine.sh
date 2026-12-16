#!/usr/bin/env bash
# check_pdf_engine.sh — the tests of every package that reads a PDF must pass on
# a machine that has no PDF tool installed.
#
# Why this exists: the Go engine and `pdftotext` are the two ways to read a PDF,
# and a machine without `pdftotext` is a machine a person can have. Twice now a
# test demanded the tool instead of checking what the command does without it —
# PLENO-01 and TRIB-02 —, and the failure showed up as one CI runner turning red
# three tasks later, not where the test was written. This gate reproduces that
# machine on every run: strip the directory that carries `pdftotext` from PATH,
# prove the binary is really unreachable, and run those packages' tests.
#
# What it proves, and what it does not:
#   - proves that no test of those packages requires the external tool;
#   - does not prove that the extraction itself is right: that is pinned by the
#     captures in each package's own tests, with the engine that produces them.
#
# It also says so when it cannot enforce anything: if `pdftotext` is not
# installed at all, the machine already is the one under test and the tests run
# unchanged; if it is reachable from a directory that cannot be stripped, the
# gate fails loudly instead of passing for the wrong reason.
#
# Exit codes: 0 the tests pass without the tool; 1 they fail, or the gate cannot
# be enforced; 2 usage or environment error.

set -uo pipefail

cd "$(dirname "$0")/.." || exit 2

# pdfPackages are the packages whose tests read a PDF, one way or the other.
pdfPackages=(
  ./internal/pdftext/
  ./internal/source/pleno/
  ./internal/source/transparencia/
  ./internal/source/pmva/
  ./internal/source/dep-web/
)

# The directory that carries pdftotext, if the machine has the tool at all.
pdfDir=""
if tool=$(command -v pdftotext 2>/dev/null) && [ -n "$tool" ]; then
  pdfDir=$(dirname "$tool")
fi

# The PATH without it, keeping every other component.
stripped=""
if [ -n "$pdfDir" ]; then
  IFS=':' read -r -a parts <<<"$PATH"
  for part in "${parts[@]}"; do
    if [ "$part" = "$pdfDir" ]; then
      continue
    fi
    stripped="${stripped:+$stripped:}$part"
  done
else
  stripped="$PATH"
fi

if ! PATH="$stripped" command -v go >/dev/null 2>&1; then
  echo "check_pdf_engine: go is not reachable without '$pdfDir': the check cannot run" >&2
  exit 1
fi

if PATH="$stripped" command -v pdftotext >/dev/null 2>&1; then
  echo "check_pdf_engine: pdftotext is still reachable on the stripped PATH (it lives in more than one directory): the check cannot be enforced" >&2
  exit 1
fi

if [ -z "$pdfDir" ]; then
  echo "check_pdf_engine: this machine has no pdftotext, so it already is the one under test"
else
  echo "check_pdf_engine: running without '$pdfDir' on PATH"
fi

if ! PATH="$stripped" go test "${pdfPackages[@]}" -count=1; then
  echo "check_pdf_engine: a test of a package that reads PDFs fails without pdftotext; it must check what the command does without the tool instead of demanding it (see odd/reviews/PLENO-01.md and odd/reviews/TRIB-02.md)" >&2
  exit 1
fi

echo "check_pdf_engine: OK (the PDF packages pass on a machine with no PDF tool)"
