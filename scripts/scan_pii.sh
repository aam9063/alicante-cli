#!/usr/bin/env bash
# scan_pii.sh — AGENTS.md §5.1 hard rule (S3/S10): «testdata/ no contiene DNI,
# NIE, teléfonos ni correos reales».
#
# Scans every directory named testdata in the repository for real-shaped:
#   - DNI  (8 digits + check letter, letter verified against TRWAGMYFPDXBNJZSQVHLCKE)
#   - NIE  (X/Y/Z + 7 digits + check letter, verified the same way)
#   - Spanish phone numbers (9 digits starting 6-9, compact or spaced/grouped,
#     with optional +34 prefix)
#   - email addresses
#
# Phone numbers carry no checksum, so the pattern is intentionally broad; a
# captured fixture that trips it must be scrubbed before it is committed.
# Binary files (PDF captures, images) are skipped: `make fixtures-scrub` is the
# tool that anonymizes those, and a text scan on them only produces noise.
#
# Directories named `pii` (testdata/pii) hold the synthetic self-test fixtures
# and are excluded from the default scan: they deliberately contain valid-shaped
# invented data. `--self-test` proves the scanner against them:
#   - it fires on testdata/pii/bad (a valid-shaped DNI, NIE, phone and email);
#   - it stays silent on testdata/pii/scrubbed (the placeholder shapes
#     fixtures-scrub writes: bracketed tokens like [[DNI_OCULTO]] and zero
#     placeholders like 000000000).
#
# The fixtures are invented; no real document may ever be committed there.
#
# Usage:
#   scripts/scan_pii.sh              # scan the tree (the gate)
#   scripts/scan_pii.sh --self-test  # prove the scanner on the fixtures
#
# Exit codes: 0 clean (or self-test passed), 1 PII found (or self-test failed),
# 2 usage error.
#
# Portability: bash 3.2 compatible; no GNU-only flags, no `grep -P`; the
# detection logic is POSIX awk so it behaves the same on Linux, macOS runners
# and Git Bash on Windows.
set -euo pipefail

cd "$(dirname "$0")/.."

usage() {
  echo "usage: scan_pii.sh [--self-test]" >&2
}

# ---------------------------------------------------------------------------
# Scanner. One awk invocation per file: it walks every line and reports
#   <file>:<line>: <TYPE>: <match>
# Checksums are verified with the real TRWAGMYFPDXBNJZSQVHLCKE table, so only a
# real-shaped document number fires; random digit runs stay silent.
# ---------------------------------------------------------------------------
readonly PII_AWK='
BEGIN { findings = 0 }
function alnum(c) { return c ~ /[0-9A-Za-z]/ }
function boundary_ok(s, pos, len) {
  pre = pos > 1 ? substr(s, pos - 1, 1) : ""
  post = substr(s, pos + len, 1)
  return !alnum(pre) && !alnum(post)
}
function report(type, m) {
  printf "%s:%d: %s: %s\n", FILENAME, NR, type, m
  findings++
}
function LETRAS() { return "TRWAGMYFPDXBNJZSQVHLCKE" }
function scan_dni(s,    re, base, m, num, letra) {
  re = "[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][A-Z]"
  base = 1
  while (match(substr(s, base), re)) {
    m = substr(s, base + RSTART - 1, RLENGTH)
    if (boundary_ok(s, base + RSTART - 1, RLENGTH)) {
      num = substr(m, 1, 8) + 0
      letra = substr(LETRAS(), num % 23 + 1, 1)
      if (letra == substr(m, 9, 1)) report("DNI", m)
    }
    base = base + RSTART + RLENGTH - 1
  }
}
function scan_nie(s,    re, base, m, num, letra, first) {
  re = "[XYZ][0-9][0-9][0-9][0-9][0-9][0-9][0-9][A-Z]"
  base = 1
  while (match(substr(s, base), re)) {
    m = substr(s, base + RSTART - 1, RLENGTH)
    if (boundary_ok(s, base + RSTART - 1, RLENGTH)) {
      first = substr(m, 1, 1)
      num = ((first == "X") ? 0 : (first == "Y") ? 1 : 2) * 10000000 + substr(m, 2, 7) + 0
      letra = substr(LETRAS(), num % 23 + 1, 1)
      if (letra == substr(m, 9, 1)) report("NIE", m)
    }
    base = base + RSTART + RLENGTH - 1
  }
}
function scan_phone(s,    re_spaced, re_compact, base, m) {
  re_spaced = "[6-9][0-9][0-9][ .-][0-9][0-9][0-9][ .-][0-9][0-9][0-9]"
  re_compact = "[6-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]"
  base = 1
  while (match(substr(s, base), re_spaced)) {
    m = substr(s, base + RSTART - 1, RLENGTH)
    if (boundary_ok(s, base + RSTART - 1, RLENGTH)) report("TELEFONO", m)
    base = base + RSTART + RLENGTH - 1
  }
  base = 1
  while (match(substr(s, base), re_compact)) {
    m = substr(s, base + RSTART - 1, RLENGTH)
    if (boundary_ok(s, base + RSTART - 1, RLENGTH)) report("TELEFONO", m)
    base = base + RSTART + RLENGTH - 1
  }
}
function scan_mail(s,    re, base, m) {
  re = "[A-Za-z0-9._%+-]+[@][A-Za-z0-9.-]+[.][A-Za-z][A-Za-z]+"
  base = 1
  while (match(substr(s, base), re)) {
    m = substr(s, base + RSTART - 1, RLENGTH)
    if (boundary_ok(s, base + RSTART - 1, RLENGTH)) report("CORREO", m)
    base = base + RSTART + RLENGTH - 1
  }
}
{
  # Work on a copy with the +34 prefix widened to spaces: "+34 600 123 123" and
  # "+34600123123" then scan like the bare forms, and the replacement keeps
  # every column aligned so boundaries stay honest.
  clean = $0
  gsub("[+]34", "  ", clean)
  scan_dni(clean)
  scan_nie(clean)
  scan_phone(clean)
  scan_mail($0)
}
END { exit findings > 0 ? 1 : 0 }
'

# scan_files prints one "file:line: TYPE: match" line per finding. awk exits
# non-zero when a file has findings; the callers count the printed lines.
scan_files() {
  local file
  while IFS= read -r file; do
    [ -n "$file" ] || continue
    # Skip binary (or empty) files: grep -I selects text files only.
    if ! grep -Iq . "$file" 2>/dev/null; then
      continue
    fi
    awk "$PII_AWK" "$file" || true
  done <<EOF
$1
EOF
}

# list_testdata_files prints every text file inside a directory named testdata,
# excluding any `pii` directory (the synthetic self-test fixtures).
list_testdata_files() {
  find . -type d -name testdata -not -path './.git/*' -print0 2>/dev/null |
    while IFS= read -r -d '' dir; do
      find "$dir" -type f -not -path '*/pii/*' -print
    done | sort
}

self_test() {
  local status=0 out bad
  echo "scan_pii: self-test against testdata/pii fixtures"

  for bad in testdata/pii/bad/dni.txt testdata/pii/bad/nie.txt \
             testdata/pii/bad/phone.txt testdata/pii/bad/email.txt; do
    out="$(scan_files "$bad" 2>&1 || true)"
    if [ -z "$out" ]; then
      echo "FALLO: el escáner no detectó el caso malo $bad" >&2
      status=1
    else
      echo "OK: detecta $bad:"
      printf '%s\n' "$out" | sed 's/^/    /'
    fi
  done

  local scrubbed
  scrubbed="$(find testdata/pii/scrubbed -type f 2>/dev/null | sort)"
  if [ -z "$scrubbed" ]; then
    echo "FALLO: faltan los fixtures de placeholders en testdata/pii/scrubbed" >&2
    status=1
  else
    out="$(scan_files "$scrubbed" 2>&1 || true)"
    if [ -n "$out" ]; then
      echo "FALLO: el escáner se disparó con los placeholders de testdata/pii/scrubbed:" >&2
      printf '%s\n' "$out" | sed 's/^/    /' >&2
      status=1
    else
      echo "OK: sin falsos positivos en testdata/pii/scrubbed"
    fi
  fi

  return "$status"
}

main() {
  if [ "${1:-}" = "--self-test" ]; then
    if [ "$#" -ne 1 ]; then usage; exit 2; fi
    self_test
    return
  fi
  [ "$#" -eq 0 ] || { usage; exit 2; }

  local files
  files="$(list_testdata_files)"
  if [ -z "$files" ]; then
    echo "scan_pii: no hay testdata/ todavía; nada que escanear."
    exit 0
  fi

  local findings
  findings="$(scan_files "$files" 2>&1 || true)"
  if [ -n "$findings" ]; then
    echo "FALLO: testdata/ contiene datos con forma de DNI, NIE, teléfono o correo:" >&2
    printf '%s\n' "$findings" | sed 's/^/    /' >&2
    echo "scan_pii: anonimiza las capturas con make fixtures-scrub antes de versionarlas (AGENTS.md §5.1)." >&2
    exit 1
  fi
  echo "scan_pii: OK (sin DNI, NIE, teléfonos ni correos en testdata/)"
}

main "$@"
