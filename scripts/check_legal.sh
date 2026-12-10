#!/usr/bin/env bash
# check_legal.sh — AGENTS.md §5.1 hard rule (S5): «Una fuente sin fila firmada
# en docs/legal.md no puede tener paquete en internal/source/».
#
# For every package under internal/source/, docs/legal.md must carry a signed
# row. The row format (docs/ARRANQUE.md §2 / docs/legal.md):
#
#   | <fuente> | ... | firmada el AAAA-MM-DD | ... |
#
# A row is "signed" when its first cell names the source and the line contains
# "firmada el" followed by a date. Only the repository owner signs rows; this
# script never invents or edits docs/legal.md.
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

  for src in $sources; do
    # The row's first cell must name the source EXACTLY (| <src> |, so a row
    # for a superset name does not cover it) and the date must be plausible.
    signed="$(grep -E "^[|][[:space:]]*${src}[[:space:]]*[|]" "$file" | grep -E "firmada el[[:space:]]+2[0-9]{3}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])" || true)"
    if [ -z "$signed" ]; then
      echo "FALLO: la fuente «$src» no tiene fila firmada en docs/legal.md (primera celda exactamente | $src | y fecha AAAA-MM-DD plausible)." >&2
      echo "check_legal: arreglo: añade en docs/legal.md una fila | $src | ... | firmada el AAAA-MM-DD | y pide al responsable que la firme; sin ella, $src no puede tener paquete en internal/source/ (AGENTS.md §5.1)." >&2
      status=1
    fi
  done

  if [ "$status" -eq 0 ]; then
    echo "check_legal: OK (cada fuente de internal/source/ tiene fila firmada en docs/legal.md)"
  fi
  exit "$status"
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
