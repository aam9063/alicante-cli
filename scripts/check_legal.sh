#!/usr/bin/env bash
# check_legal.sh — AGENTS.md §5.1 hard rule (S5): «Una fuente sin fila firmada
# en docs/legal.md no puede tener paquete en internal/source/».
#
# For every package under internal/source/, docs/legal.md must carry a signed
# row. The row format (docs/ARRANQUE.md §2 / docs/legal.md):
#
#   | <ID de inventario> | <nombre> | <paquete> | ... | firmada el AAAA-MM-DD | ... |
#
# The first cell holds the inventory ID (SRC-EDICTOS, EXT-BOP, ...) and a
# dedicated «Paquete» column holds the package path (internal/source/edictos/):
# the ID is the inventory key and the package name is a code detail, so both
# live in the table and neither is guessed. When docs/legal.md carries a
# «Paquete» column, the gate matches each package directory against that cell
# (either the full path internal/source/<pkg>/ or the bare <pkg>/). Older
# tables without the column keep working: the gate falls back to comparing
# the package name with the row's first cell exactly.
#
# A row is "signed" when the line that carries the match also contains
# "firmada el" followed by a plausible date. Only the repository owner signs
# rows; this script never invents or edits docs/legal.md.
#
# Today there are no source packages and docs/legal.md does not exist yet, so
# the check fails loudly naming exactly what is missing and how to fix it; it
# must never pass silently while the file is absent. It passes once
# docs/legal.md exists with a signed row per source (or a header alone while
# there are no sources).
#
# Usage:
#   scripts/check_legal.sh              # the gate
#   scripts/check_legal.sh --self-test  # prove it in a sandbox
#
# LEGAL_FILE and SOURCE_ROOT override the default locations; only --self-test
# uses those overrides, against a sandbox built with mktemp -d outside the
# repository.
#
# Exit codes: 0 every source has a signed row (or no sources and the file
# exists), 1 missing file / unsigned source (or self-test failed), 2 usage
# error.
#
# Portability: bash 3.2 compatible; no GNU-only flags, no `grep -P`.
set -euo pipefail

usage() {
  echo "usage: check_legal.sh [--self-test]" >&2
}

legal_file() {
  printf '%s\n' "${LEGAL_FILE:-$(pwd)/docs/legal.md}"
}

source_root() {
  printf '%s\n' "${SOURCE_ROOT:-$(pwd)/internal/source}"
}

# list_sources prints every package name under internal/source/ that has at
# least one .go file. A directory without Go files is not a package and does
# not need a row.
list_sources() {
  local dir
  while IFS= read -r dir; do
    [ -n "$dir" ] || continue
    if find "$dir" -maxdepth 1 -name '*.go' -print -quit | grep -q .; then
      basename "$dir"
    fi
  done <<EOF
$1
EOF
}

run_check() {
  local file sources src signed status=0
  file="$(legal_file)"

  if [ ! -f "$file" ]; then
    sources="$(list_sources "$(find "$(source_root)" -mindepth 1 -type d -print 2>/dev/null | sort)")"
    echo "FALLO: no existe docs/legal.md." >&2
    echo "check_legal: AGENTS.md §5.1 exige una fila legal firmada en docs/legal.md por cada fuente de internal/source/." >&2
    if [ -n "$sources" ]; then
      echo "check_legal: fuentes que necesitan fila firmada: $sources" >&2
    else
      echo "check_legal: todavía no hay paquetes en internal/source/." >&2
    fi
    echo "check_legal: arreglo: crea docs/legal.md (formato: | <fuente> | ... | firmada el AAAA-MM-DD |) y pide al responsable que firme cada fila; nunca inventes filas ni firmas." >&2
    exit 1
  fi

  sources="$(list_sources "$(find "$(source_root)" -mindepth 1 -type d -print 2>/dev/null | sort)")"
  if [ -z "$sources" ]; then
    echo "check_legal: OK (no hay fuentes todavía y docs/legal.md existe)"
    exit 0
  fi

  if [ -n "$(has_paquete_col "$file")" ]; then
    # New format: the table says which package each row covers, so the gate
    # compares the package directory against the «Paquete» cell. A row signed
    # for another package (or with «por decidir») never covers this one.
    for src in $sources; do
      signed="$(signed_row_by_paquete "$file" "$src")"
      if [ -z "$signed" ]; then
        echo "FALLO: la fuente «$src» no tiene fila firmada en docs/legal.md (celda Paquete exactamente internal/source/$src/ y fecha AAAA-MM-DD plausible)." >&2
        echo "check_legal: arreglo: añade en docs/legal.md una fila con celda Paquete internal/source/$src/ y pide al responsable que la firme (firmada el AAAA-MM-DD); sin ella, $src no puede tener paquete en internal/source/ (AGENTS.md §5.1)." >&2
        status=1
      fi
    done
  else
    # Older table without a «Paquete» column: the row's first cell must name
    # the package EXACTLY (| <src> |, so a row for a superset name does not
    # cover it) and the date must be plausible.
    for src in $sources; do
      signed="$(grep -E "^[|][[:space:]]*${src}[[:space:]]*[|]" "$file" | grep -E "firmada el[[:space:]]+2[0-9]{3}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])" || true)"
      if [ -z "$signed" ]; then
        echo "FALLO: la fuente «$src» no tiene fila firmada en docs/legal.md (primera celda exactamente | $src | y fecha AAAA-MM-DD plausible)." >&2
        echo "check_legal: arreglo: añade en docs/legal.md una fila | $src | ... | firmada el AAAA-MM-DD | y pide al responsable que la firme; sin ella, $src no puede tener paquete en internal/source/ (AGENTS.md §5.1)." >&2
        status=1
      fi
    done
  fi

  if [ "$status" -eq 0 ]; then
    echo "check_legal: OK (cada fuente de internal/source/ tiene fila firmada en docs/legal.md)"
  fi
  exit "$status"
}

# has_paquete_col prints "yes" when the table carries a «Paquete» column (its
# header or its column dictionary names one). POSIX awk only: no GNU flags.
has_paquete_col() {
  awk -F'|' '
    /^[|]/ {
      for (i = 1; i <= NF; i++) {
        v = $i
        gsub(/^[ \t]+/, "", v)
        gsub(/[ \t]+$/, "", v)
        if (v == "Paquete") { print "yes"; exit }
      }
    }
  ' "$1"
}

# signed_row_by_paquete prints the signed row whose «Paquete» cell resolves to
# the package directory named in $2 (full path internal/source/<pkg>/ or bare
# <pkg>/), requiring the signature date on that same row. Header rows start
# with «Fuente» in the second cell; the signature regex avoids awk intervals
# for portability with old awks.
signed_row_by_paquete() {
  awk -v pkg="$2" '
    function trim(s) { gsub(/^[ \t]+/, "", s); gsub(/[ \t]+$/, "", s); return s }
    /^[|]/ {
      n = split($0, c, "|")
      if (n >= 2 && trim(c[2]) == "Fuente") {
        pcol = 0
        for (i = 3; i <= n; i++) if (trim(c[i]) == "Paquete") pcol = i
        next
      }
      if (!pcol || n < pcol) next
      cell = trim(c[pcol])
      sub(/\/[ \t]*$/, "", cell)
      sub(/^internal\/source\//, "", cell)
      sub(/.*\//, "", cell)   # directory name, wherever the path points
      if (cell == pkg && $0 ~ /firmada el[ \t]+2[0-9][0-9][0-9]-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])/) {
        print $0
        exit
      }
    }
  ' "$1"
}

self_test() {
  local tmp out rc status=0
  tmp="$(mktemp -d)"
  trap 'rm -rf "${tmp:-}"' EXIT
  mkdir -p "$tmp/docs" "$tmp/internal/source/edictos"
  printf 'package edictos\n' > "$tmp/internal/source/edictos/edictos.go"

  echo "check_legal: self-test en sandbox"

  # Case 1: docs/legal.md missing -> must fail naming the file and the source.
  out="$(LEGAL_FILE="$tmp/docs/legal.md" SOURCE_ROOT="$tmp/internal/source" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "no existe docs/legal.md"; then
    echo "OK: falla cuando falta docs/legal.md (nombra el fichero y cómo arreglarlo):"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con docs/legal.md ausente esperaba fallo nombrando el fichero (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 2: unsigned row -> must fail naming the source.
  printf '# Legal\n\n| fuente | fila sin firmar |\n|--------|------------------|\n| edictos | pendiente |\n' > "$tmp/docs/legal.md"
  out="$(LEGAL_FILE="$tmp/docs/legal.md" SOURCE_ROOT="$tmp/internal/source" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "«edictos»"; then
    echo "OK: falla cuando la fila existe pero no está firmada:"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con fila sin firmar esperaba fallo nombrando la fuente (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 3: signed row -> must pass.
  printf '# Legal\n\n| fuente | base | firmada el |\n|--------|------|------------|\n| edictos | BOP | firmada el 2026-01-15 |\n' > "$tmp/docs/legal.md"
  out="$(LEGAL_FILE="$tmp/docs/legal.md" SOURCE_ROOT="$tmp/internal/source" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 0 ]; then
    echo "OK: pasa cuando la fila está firmada:"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con fila firmada esperaba pase (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 4: exact cell and plausible date. A row whose first cell is a
  # superset («subedictos») does not cover «edictos», and an implausible date
  # (month 13, day 45) does not count as a signature.
  printf '# Legal\n\n| fuente | base | firmada el |\n|--------|------|------------|\n| subedictos | BOP | firmada el 2026-01-15 |\n| edictos | BOP | firmada el 2026-13-45 |\n' > "$tmp/docs/legal.md"
  out="$(LEGAL_FILE="$tmp/docs/legal.md" SOURCE_ROOT="$tmp/internal/source" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "«edictos»"; then
    echo "OK: una fila con primera celda superset y fecha implausible no firma la fuente:"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con fila superset y fecha 2026-13-45 esperaba fallo nombrando «edictos» (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 5: packages in subdirectories are sources too: a package at
  # internal/source/edictos/extra needs its own row.
  mkdir -p "$tmp/internal/source/edictos/extra"
  printf 'package extra\n' > "$tmp/internal/source/edictos/extra/extra.go"
  out="$(LEGAL_FILE="$tmp/docs/legal.md" SOURCE_ROOT="$tmp/internal/source" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "«extra»"; then
    echo "OK: un paquete en un subdirectorio también necesita fila firmada:"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con un paquete en internal/source/edictos/extra esperaba fallo nombrando «extra» (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 6: new format with a «Paquete» column. A signed row whose Paquete
  # cell names the package (full path) signs it, including a package in a
  # subdirectory (internal/source/edictos/extra).
  printf '# Legal\n\n| Fuente | Nombre | Paquete | Firma |\n|---|---|---|---|\n| SRC-EDICTOS | Tablón de anuncios y edictos | internal/source/edictos/ | firmada el 2026-12-15 |\n| SRC-EXTRA | Edictos publicados por otros organismos | internal/source/edictos/extra/ | firmada el 2026-12-15 |\n' > "$tmp/docs/legal.md"
  out="$(LEGAL_FILE="$tmp/docs/legal.md" SOURCE_ROOT="$tmp/internal/source" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 0 ]; then
    echo "OK: pasa con columna Paquete cuando la fila firmada nombra el paquete (también en subdirectorio):"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con fila firmada y celda Paquete internal/source/edictos/ esperaba pase (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 7: mirrored — a package (cita) is present, but the only signed rows
  # are for other packages: the gate must fail naming «cita». A cell that
  # says «por decidir» never signs a package either.
  mkdir -p "$tmp/internal/source/cita"
  printf 'package cita\n' > "$tmp/internal/source/cita/cita.go"
  out="$(LEGAL_FILE="$tmp/docs/legal.md" SOURCE_ROOT="$tmp/internal/source" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "«cita»"; then
    echo "OK: falla cuando el paquete existe pero la fila firmada es de otro paquete (espejo):"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con paquete cita sin fila firmada esperaba fallo nombrando «cita» (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 8: the mirror from the other side — the package edictos is present,
  # the only signed row is SRC-CITA for internal/source/cita/: the gate must
  # fail naming «edictos», and a bare cell (cita/) still matches cita.
  printf '# Legal\n\n| Fuente | Nombre | Paquete | Firma |\n|---|---|---|---|\n| SRC-CITA | Cita previa | cita/ (por decidir) |  |\n| SRC-CITA2 | Cita previa | cita/ | firmada el 2026-12-15 |\n' > "$tmp/docs/legal.md"
  out="$(LEGAL_FILE="$tmp/docs/legal.md" SOURCE_ROOT="$tmp/internal/source" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "«edictos»" && printf '%s' "$out" | grep -q "«extra»"; then
    echo "OK: falla cuando la única fila firmada con columna Paquete es de otro paquete, y la celda cita/ (bare) firma cita:"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con fila firmada solo para cita esperaba fallo nombrando «edictos» y «extra» (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  return "$status"
}

main() {
  if [ "${1:-}" = "--self-test" ]; then
    [ "$#" -eq 1 ] || { usage; exit 2; }
    self_test
    return
  fi
  [ "$#" -eq 0 ] || { usage; exit 2; }

  # Run from the repository root so the default paths resolve.
  cd "$(dirname "$0")/.."
  run_check
}

main "$@"
