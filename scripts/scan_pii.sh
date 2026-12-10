#!/usr/bin/env bash
# scan_pii.sh — AGENTS.md §5.1 hard rule (S3/S10): «testdata/ no contiene DNI,
# NIE, teléfonos ni correos reales».
#
# Scans every directory named testdata in the repository for real-shaped:
#   - DNI  (8 digits + check letter, letter verified against TRWAGMYFPDXBNJZSQVHLCKE)
#   - NIE  (X/Y/Z + 7 digits + check letter, verified the same way)
#   - Spanish phone numbers (9 digits starting 6-9, compact or grouped, with
#     optional +34 prefix). The grouped form accepts groups of 1, 2 or 3
#     digits separated by a single space, dot or dash (`612 34 56 78` and
#     `965 12 34 56` are caught, not only 3-3-3). Phone numbers carry no
#     checksum, so the pattern is intentionally broad; a captured fixture
#     that trips it must be scrubbed before it is committed.
#   - email addresses (TLD of at least two letters: no one-letter TLD exists,
#     so the pattern does not widen to one; the narrow shape is deliberate).
#
# DNI numbers tolerate the usual separators between the digit groups and
# before the letter: `87.654.321-X`, `87-654-321-X` and `87654321 X` are all
# caught, and the checksum is still verified on the digits (one separator
# character between groups; `87654321 - X` with padding spaces is out of
# shape and stays silent).
#
# The scan is LINE BY LINE: a document number split across two lines (for
# example a PDF layout that breaks `8765432` / `1X` over a line break) is not
# detected. Joining the last two lines before scanning is the known
# alternative; it is not implemented now because it changes the boundary
# semantics of every pattern and deserves its own change with its own
# fixtures.
#
# Binary files (PDF captures, images) are skipped by their extension, and the
# rest by a portable NUL-byte check on the first 8 KiB (dd + od, both POSIX):
# a NUL byte marks the file as binary. The extension list exists because a PDF
# header is ASCII, so the first kilobytes of a real PDF carry no NUL and the
# file would be read as text: the acoustic ordinance's numeric tables then
# come out as phone numbers. The previous `grep -Iq` was replaced because its
# behaviour on BSD grep and Git Bash was unproven.
#
# Captures keep their original bytes, whatever their encoding: the edicts
# feed of the electronic office is ISO-8859-1 (XML declaration, HTTP header
# and bytes agree), so `awk` runs with LC_ALL=C and scans BYTE-WISE. The four
# patterns are pure ASCII, so a byte-wise scan finds exactly the same
# ASCII-shaped DNI, NIE, phone or email inside a Latin-1, a UTF-8 or an ASCII
# file, and the awk locale machinery never sees an invalid multibyte sequence
# again (it used to emit «Invalid multibyte data», which the callers captured
# and counted as a finding). The encoding trap stays DATA for the parser
# (which honours the declaration and decodes Latin-1, see docs/sources.md);
# nothing here transcodes a capture.
#
# Only `testdata/pii/bad` and `testdata/pii/scrubbed` are excluded from the
# default scan: they hold the synthetic self-test fixtures, which
# deliberately contain valid-shaped invented data. Every other file under a
# testdata directory — including `testdata/pii/README.md` and any stray file
# such as `testdata/pii/notas.txt` — is scanned, so a real document cannot
# hide in a directory named pii. `--self-test` proves the scanner against the
# fixtures and, in addition, fails when an unexpected file appears anywhere
# else under `testdata/pii/`:
#   - it fires on testdata/pii/bad (a valid-shaped DNI, NIE, phone and email);
#   - it fires on the byte-exact fixtures: latin1.txt (ISO-8859-1 accents plus
#     a valid-shaped DNI and phone) and utf8.txt (the same document in UTF-8);
#   - it stays silent on testdata/pii/bad/binary-nul.txt (a NUL byte marks the
#     file as binary and the scan skips it) and on testdata/pii/scrubbed (the
#     placeholder shapes fixtures-scrub writes: bracketed tokens like
#     [[DNI_OCULTO]] and zero placeholders like 000000000);
#   - it fails when a file sits anywhere else under testdata/pii (only
#     testdata/pii/README.md and the two fixture directories are expected).
#
# The fixtures are invented; no real document may ever be committed there.
#
# Usage:
#   scripts/scan_pii.sh              # scan the tree (the gate)
#   scripts/scan_pii.sh --self-test  # prove the scanner on the fixtures
#
# Exit codes: 0 clean (or self-test passed), 1 PII found (or self-test failed),
# 2 usage error (also when the script does not run from a repository root:
# after changing to the parent of its directory, go.mod must be there, or the
# script would walk an arbitrary tree that is not the project).
#
# Portability: bash 3.2 compatible; no GNU-only flags, no `grep -P`; the
# detection logic is POSIX awk run with LC_ALL=C so it scans bytes and behaves
# the same on Linux, macOS runners and Git Bash on Windows, for captures in
# any encoding.
set -euo pipefail

cd "$(dirname "$0")/.." || exit 2
if [ ! -f go.mod ]; then
  echo "scan_pii: tras el cambio a $(pwd) no hay go.mod: esto no es la raíz del repositorio." >&2
  echo "scan_pii: ejecuta el script como <repo>/scripts/scan_pii.sh; sin go.mod no sé qué árbol escanear." >&2
  exit 2
fi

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
function report(type, m,   key) {
  # One finding per (file, line, type, match): the phone scan runs three
  # passes over the same line, so the same span can be matched twice.
  key = FILENAME ":" NR SUBSEP type SUBSEP m
  if (key in seen) return
  seen[key] = 1
  printf "%s:%d: %s: %s\n", FILENAME, NR, type, m
  findings++
}
function LETRAS() { return "TRWAGMYFPDXBNJZSQVHLCKE" }
function scan_dni(s,    re, base, m, digits, num, letra) {
  # Separators between the digit groups and before the letter are tolerated
  # (one character of [ .-]): `87.654.321-X`, `87-654-321-X` and `87654321 X`
  # all match. The checksum runs on the stripped digits, and the boundary
  # test uses the original coordinates of the match, so the words around the
  # number still keep it honest.
  re = "[0-9][ .-]?[0-9][ .-]?[0-9][ .-]?[0-9][ .-]?[0-9][ .-]?[0-9][ .-]?[0-9][ .-]?[0-9][ .-]?[A-Z]"
  base = 1
  while (match(substr(s, base), re)) {
    m = substr(s, base + RSTART - 1, RLENGTH)
    if (boundary_ok(s, base + RSTART - 1, RLENGTH)) {
      digits = m
      gsub(/[ .-]/, "", digits)
      if (length(digits) == 9) {
        num = substr(digits, 1, 8) + 0
        letra = substr(LETRAS(), num % 23 + 1, 1)
        if (letra == substr(digits, 9, 1)) report("DNI", m)
      }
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
function scan_phone(s,    re_spaced, re_compact, re_groups, base, m, digits) {
  re_spaced = "[6-9][0-9][0-9][ .-][0-9][0-9][0-9][ .-][0-9][0-9][0-9]"
  re_compact = "[6-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]"
  # Groups of 1, 2 or 3 digits separated by a single space, dot or dash,
  # first group of 1-3 digits starting 6-9: `612 34 56 78` is as real as
  # `612 345 678`. The stripped match must total exactly 9 digits. The
  # narrower scans above stay: the greedy interval here can swallow extra
  # trailing groups, and the narrow scans still see the window it hides.
  re_groups = "[6-9][0-9]{0,2}([ .-][0-9]{1,3}){2,8}"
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
  base = 1
  while (match(substr(s, base), re_groups)) {
    m = substr(s, base + RSTART - 1, RLENGTH)
    if (boundary_ok(s, base + RSTART - 1, RLENGTH)) {
      digits = m
      gsub(/[ .-]/, "", digits)
      if (length(digits) == 9 && m ~ /[ .-]/) report("TELEFONO", m)
    }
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
    # Captured PDFs and images are binary: their streams are not text, so
    # reading them as text only invents findings (an acoustic ordinance's
    # numeric tables come out as phone numbers) while protecting nothing. The
    # rule for these fixtures is that they are public documents, and the
    # readable captures are what this scan guards.
    case "${file##*.}" in
      pdf|PDF|png|PNG|jpg|JPG|jpeg|JPEG|gif|GIF|webp|WEBP|gz|GZ|zip|ZIP|xls|XLS|xlsx|XLSX|doc|DOC|docx|DOCX)
        continue
        ;;
    esac
    # Skip binary (or empty) files: a NUL byte in the first 8 KiB marks the
    # file as binary. dd and od are POSIX, and `od -An` prints no offset
    # column, so the token ` 00` can only be a NUL byte.
    if dd if="$file" bs=4096 count=2 2>/dev/null | od -An -tx1 | grep -q ' 00'; then
      continue
    fi
    # LC_ALL=C makes awk treat every byte as one character: a capture in any
    # encoding (the edicts feed is ISO-8859-1) is scanned without locale
    # warnings or aborts, and the ASCII-only patterns lose nothing. UTF-8
    # continuation bytes never fall inside the ASCII classes, so the scan of a
    # UTF-8 file is unchanged too.
    LC_ALL=C awk "$PII_AWK" "$file" || true
  done <<EOF
$1
EOF
}

# list_testdata_files prints every file inside a directory named testdata,
# excluding exactly the two synthetic self-test fixture directories,
# <testdata>/pii/bad and <testdata>/pii/scrubbed. Every other file under a
# pii directory — the README and any stray file — is scanned by the default
# gate, so a real document cannot hide in a directory named pii.
list_testdata_files() {
  find . -type d -name testdata -not -path './.git/*' -print0 2>/dev/null |
    while IFS= read -r -d '' dir; do
      find "$dir" -type f \
        -not -path "$dir/pii/bad/*" \
        -not -path "$dir/pii/scrubbed/*" \
        -print
    done | sort
}

self_test() {
  local status=0 out bad
  echo "scan_pii: self-test against testdata/pii fixtures"

  for bad in testdata/pii/bad/dni.txt testdata/pii/bad/dni-separators.txt \
             testdata/pii/bad/nie.txt testdata/pii/bad/phone.txt \
             testdata/pii/bad/phone-groups.txt testdata/pii/bad/email.txt \
             testdata/pii/bad/latin1.txt testdata/pii/bad/utf8.txt; do
    out="$(scan_files "$bad" 2>&1 || true)"
    if [ -z "$out" ]; then
      echo "FALLO: el escáner no detectó el caso malo $bad" >&2
      status=1
    else
      echo "OK: detecta $bad:"
      printf '%s\n' "$out" | sed 's/^/    /'
    fi
  done

  # A capture with a NUL byte is binary: the scan must SKIP it (no findings,
  # no abort). If the skip ever broke, the DNI inside would surface here.
  out="$(scan_files "testdata/pii/bad/binary-nul.txt" 2>&1 || true)"
  if [ -n "$out" ]; then
    echo "FALLO: el escáner no saltó la captura binaria testdata/pii/bad/binary-nul.txt:" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  else
    echo "OK: salta la captura binaria (NUL) testdata/pii/bad/binary-nul.txt"
  fi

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

  # Only testdata/pii/README.md and the two fixture directories are expected
  # under testdata/pii. Anything else — a stray notas.txt, a new subdirectory
  # with captures — is unexpected: it is scanned by the default gate (only
  # bad/ and scrubbed/ are excluded), and the self-test flags it so nobody
  # adds a quiet corner to the fixture tree.
  local extras
  extras="$(find testdata/pii -type f \
    -not -path 'testdata/pii/bad/*' \
    -not -path 'testdata/pii/scrubbed/*' \
    -not -path 'testdata/pii/README.md' 2>/dev/null | sort)"
  if [ -n "$extras" ]; then
    echo "FALLO: hay ficheros inesperados bajo testdata/pii (solo bad/, scrubbed/ y README.md están permitidos; el resto lo escanea la pasada por defecto):" >&2
    printf '%s\n' "$extras" | sed 's/^/    /' >&2
    status=1
  else
    echo "OK: testdata/pii solo contiene los ficheros permitidos (bad/, scrubbed/, README.md)"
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
