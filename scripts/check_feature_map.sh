#!/usr/bin/env bash
# check_feature_map.sh — AGENTS.md §5.1 hard rule (S6): «Todo comando de
# --help tiene entrada en docs/feature-map.md», enforced against the contract
# internal/cli actually ships: the grouped index of docs/ARRANQUE.md §5.4.
#
# internal/cli replaced cobra's root help with the grouped index (the golden
# internal/cli/testdata/golden/index.txt proves it), so "Available Commands:"
# never appears and there is nothing to extract from --help. The index is the
# contract: this script parses it and, for every name of every row — including
# multi-command rows like "24  bus · tram · parking · aire · playas" and the
# HERRAMIENTAS row without a number ("buscar · vigilar · ...") — requires that
#   1. docs/feature-map.md has a heading «## <name>» or
#      «## <comando> (alias: <name>)», and
#   2. the name runs: `alicante <name>` must not answer «Comando desconocido».
# A name in the index that does not run is exactly the P-14 failure this check
# exists for (ARRANQUE §15: «Si no está en el índice, no está terminado»).
#
# Usage:
#   scripts/check_feature_map.sh              # the gate
#   scripts/check_feature_map.sh --self-test  # prove it in a sandbox
#
# INDEX_OUTPUT_FILE overrides the source of the index output (a file with the
# text `alicante` prints with no arguments), FEATURE_MAP_FILE the map location
# and ALICANTE_BIN the binary used to resolve the names. Only --self-test uses
# those overrides, against a sandbox built with mktemp -d outside the
# repository.
#
# Exit codes: 0 every name has an entry and runs, 1 missing file / missing
# entries / a name that does not run (or self-test failed), 2 usage error.
#
# Portability: bash 3.2 compatible; no GNU-only flags, no `grep -P`. LC_ALL=C
# keeps every tool byte-oriented, so the «·» separators of the index rows and
# the «» quotes of the messages match as bytes on Linux, macOS and Git Bash
# alike.
set -euo pipefail
export LC_ALL=C

usage() {
  echo "usage: check_feature_map.sh [--self-test]" >&2
}

# index_output prints the text `alicante` prints with no arguments: the grouped
# index of §5.4. INDEX_OUTPUT_FILE (a pre-captured index) overrides running the
# binary; only --self-test sets it. stdin is /dev/null so the binary never
# enters the TUI.
index_output() {
  if [ -n "${INDEX_OUTPUT_FILE:-}" ]; then
    cat "${INDEX_OUTPUT_FILE}"
    return 0
  fi
  "$1" </dev/null
}

# feature_map_file prints the path of the Feature Map.
feature_map_file() {
  printf '%s\n' "${FEATURE_MAP_FILE:-$(pwd)/docs/feature-map.md}"
}

# list_index_names prints the command names of the grouped index rows, one per
# line. A numbered row carries one or more names separated by «·» ("24  bus ·
# tram · parking · aire · playas"); a single-name row adds a description after
# the name, and only the first word of each «·» segment is a name. The
# HERRAMIENTAS row has no number ("buscar · vigilar · ..."). Group headers are
# uppercase, and the banner line and the shortcut footer start with anything
# else, so they are skipped.
list_index_names() {
  awk '
    BEGIN { DOTLEN = length("·") }
    {
      line = $0
      sub(/^[[:space:]]+/, "", line)
      if (line == "") next
      if (line ~ /^[0-9]/) {
        sub(/^[0-9]+[[:space:]]+/, "", line)
      } else if (line !~ /^[a-z]/) {
        next
      }
      split_row(line)
    }
    function split_row(line,  pos, seg, m, parts) {
      while (1) {
        pos = index(line, "·")
        if (pos > 0) {
          seg = substr(line, 1, pos - 1)
          line = substr(line, pos + DOTLEN)
          sub(/^[[:space:]]+/, "", line)
        } else {
          seg = line
        }
        m = split(seg, parts, /[[:space:]]+/)
        if (m > 0 && parts[1] != "") print parts[1]
        if (pos == 0) break
      }
    }
  ' <<<"$1"
}

# entry_exists reports whether the map has a heading for cmd: either the bare
# «## <cmd>» or «## <comando> (alias: ... <cmd>...)», where the name may sit
# anywhere in an alias list («(alias: pista, atletismo)»). The character before
# the name must not be part of a name, so «(alias: autobus, ...)» does not
# match for "bus".
entry_exists() {
  grep -Eq "^##[[:space:]]+${cmd}([[:space:]]|\(|$)|^##[[:space:]]+[^[:space:]]+[[:space:]]*\(alias:[^)]*[[:space:]:,]${cmd}[),]" "$1"
}

run_check() {
  local map index names cmd bin out missing=0 shown=0
  map="$(feature_map_file)"

  if [ -n "${ALICANTE_BIN:-}" ]; then
    bin="${ALICANTE_BIN}"
  else
    # Compile the module once into a scratch directory outside the repository
    # (faster than `go run` once per index name). The build and the EXIT trap
    # stay in this shell: inside a command substitution the trap would fire
    # when the subshell exits, deleting the binary before it is ever run.
    SCRATCH_DIR="$(mktemp -d)"
    trap 'rm -rf "${SCRATCH_DIR:-}"' EXIT
    if ! out="$(go build -o "${SCRATCH_DIR}/alicante" ./cmd/alicante 2>&1)"; then
      echo "FALLO: no se pudo compilar alicante para leer su índice." >&2
      printf '%s\n' "$out" | sed 's/^/    /' >&2
      exit 1
    fi
    bin="${SCRATCH_DIR}/alicante"
  fi
  index="$(index_output "$bin")"
  names="$(list_index_names "$index")"

  if [ ! -f "$map" ]; then
    echo "FALLO: no existe docs/feature-map.md." >&2
    echo "check_feature_map: AGENTS.md §5.1 exige una entrada por cada nombre de fila del índice de alicante." >&2
    if [ -n "${names// /}" ]; then
      echo "check_feature_map: primeras filas sin entrada: $(printf '%s ' $names)" >&2
    else
      echo "check_feature_map: el índice de alicante todavía no lista ninguna fila; en cuanto exista, cada nombre necesita su entrada en docs/feature-map.md." >&2
    fi
    echo "check_feature_map: arreglo: crea docs/feature-map.md (docs/ARRANQUE.md §5.1: una entrada por comando, con repro, herramienta MCP, grupo y fuente) y cubre las filas de arriba." >&2
    exit 1
  fi

  if [ -z "$names" ]; then
    echo "FALLO: docs/feature-map.md existe pero no se pudo extraer ninguna fila del índice de alicante; no se puede verificar el mapa sin la lista de comandos." >&2
    exit 1
  fi

  for cmd in $names; do
    if ! entry_exists "$map"; then
      echo "FALLO: la fila «$cmd» del índice de alicante no tiene entrada en docs/feature-map.md (falta una cabecera «## $cmd» o «## <comando> (alias: $cmd)»)." >&2
      missing=1
      shown=$((shown + 1))
      if [ "$shown" -ge 10 ]; then
        echo "check_feature_map: (se muestran los 10 primeros; revisa el resto de la lista)" >&2
        break
      fi
      continue
    fi
    # Resolution (P-14): the name must run. Anything that answers «Comando
    # desconocido» is in the index but not in the command tree.
    out="$("$bin" "$cmd" </dev/null 2>&1 || true)"
    if printf '%s\n' "$out" | grep -q "Comando desconocido"; then
      echo "FALLO: la fila «$cmd» del índice de alicante no se ejecuta: \`alicante $cmd\` responde «Comando desconocido» (P-14: si no está en el índice, no está terminado)." >&2
      missing=1
      shown=$((shown + 1))
      if [ "$shown" -ge 10 ]; then
        echo "check_feature_map: (se muestran los 10 primeros; revisa el resto de la lista)" >&2
        break
      fi
    fi
  done

  if [ "$missing" -eq 0 ]; then
    echo "check_feature_map: OK (cada fila del índice de alicante tiene entrada en docs/feature-map.md y se ejecuta)"
  fi
  exit "$missing"
}

self_test() {
  local tmp out rc status=0
  tmp="$(mktemp -d)"
  trap 'rm -rf "${tmp:-}"' EXIT
  mkdir -p "$tmp/docs"

  # Sandbox index: the grouped-index format of §5.4 — numbered rows (one name
  # plus description, or several names separated by «·»), the HERRAMIENTAS row
  # without a number, and the shortcut footer that is not a row. The fake
  # binary resolves every real name; only "fantasma" is unknown (case 4).
  cat > "$tmp/index.txt" <<'EOF'
ALICANTE-CLI · el Ayuntamiento de Alicante desde la terminal       v0.1.0

  CITAS Y TRÁMITES
    1  cita        Cita previa: huecos, reservar, anular
    2  tramites    Catálogo de trámites y fichas

  NORMATIVA Y PUBLICACIONES
    5  normativa   Ordenanzas, reglamentos y ordenanzas fiscales
    7  edictos     Tablón de anuncios y edictos

  CIUDAD
   24  bus · tram · parking · aire · playas

  HERRAMIENTAS
       buscar · vigilar · doctor · mcp · skills · schema

  /  buscar en todo       ?  ayuda       q  salir
EOF
  sed 's/       buscar · vigilar/       buscar · vigilar · fantasma/' "$tmp/index.txt" > "$tmp/index-bad.txt"
  cat > "$tmp/fake-alicante" <<'EOF'
#!/bin/sh
case "$1" in
  fantasma)
    echo "Comando desconocido: «fantasma». Ejecuta \`alicante help\` para ver el índice." >&2
    exit 2
    ;;
  *)
    echo "Este comando todavía no está implementado."
    ;;
esac
EOF
  chmod +x "$tmp/fake-alicante"

  echo "check_feature_map: self-test en sandbox"

  # Case 1: map missing -> fail naming the file and the extracted names
  # (single rows, multi-command rows and the numberless HERRAMIENTAS row).
  out="$(INDEX_OUTPUT_FILE="$tmp/index.txt" ALICANTE_BIN="$tmp/fake-alicante" \
    FEATURE_MAP_FILE="$tmp/docs/feature-map.md" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "no existe docs/feature-map.md" \
    && printf '%s' "$out" | grep -q "cita" \
    && printf '%s' "$out" | grep -q "playas" \
    && printf '%s' "$out" | grep -q "schema"; then
    echo "OK: falla cuando falta docs/feature-map.md (nombra el fichero y las filas extraídas del índice):"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con docs/feature-map.md ausente esperaba fallo nombrando el fichero y las filas del índice (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 2: map with entries for only two names -> fail naming the others
  # (the two present names must not be reported).
  printf '# Feature Map\n\n## appointments (alias: cita)\n- Qué es: cita previa.\n\n## tram\n- Qué es: el TRAM.\n' > "$tmp/docs/feature-map.md"
  out="$(INDEX_OUTPUT_FILE="$tmp/index.txt" ALICANTE_BIN="$tmp/fake-alicante" \
    FEATURE_MAP_FILE="$tmp/docs/feature-map.md" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "«playas»" \
    && printf '%s' "$out" | grep -q "«buscar»" \
    && ! printf '%s' "$out" | grep -q "«cita»" \
    && ! printf '%s' "$out" | grep -q "«tram»"; then
    echo "OK: falla nombrando las filas sin entrada (y no las que la tienen):"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con entradas incompletas esperaba fallo nombrando las que faltan (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 3: full map -> pass (bare headings, alias headings, multi-command
  # rows and the numberless HERRAMIENTAS row all resolve with the fake binary).
  cat > "$tmp/docs/feature-map.md" <<'EOF'
# Feature Map

## appointments (alias: cita)
- Qué es: cita previa.

## procedures (alias: tramites)
## regs (alias: normativa)
## notices (alias: edictos)
## bus
## tram
## parking
## air (alias: aire)
## beaches (alias: playas)
## search (alias: buscar)
## watch (alias: vigilar)
## doctor
## mcp
## skills
## schema
EOF
  out="$(INDEX_OUTPUT_FILE="$tmp/index.txt" ALICANTE_BIN="$tmp/fake-alicante" \
    FEATURE_MAP_FILE="$tmp/docs/feature-map.md" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 0 ]; then
    echo "OK: pasa cuando cada fila del índice tiene su entrada y se ejecuta:"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con el mapa completo esperaba pase (rc=$rc):" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  fi

  # Case 4 (P-14): a name in the index with an entry that does not run ->
  # fail because `alicante fantasma` answers «Comando desconocido».
  printf '## fantasma\n- Qué es: fila fantasma.\n' >> "$tmp/docs/feature-map.md"
  out="$(INDEX_OUTPUT_FILE="$tmp/index-bad.txt" ALICANTE_BIN="$tmp/fake-alicante" \
    FEATURE_MAP_FILE="$tmp/docs/feature-map.md" bash "$0" 2>&1)" && rc=0 || rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -q "«fantasma»" \
    && printf '%s' "$out" | grep -q "Comando desconocido"; then
    echo "OK: falla cuando una fila del índice no se ejecuta (P-14):"
    printf '%s\n' "$out" | sed 's/^/    /'
  else
    echo "FALLO: con una fila que no se ejecuta esperaba fallo nombrándola (rc=$rc):" >&2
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

  # Run from the repository root so the module (and `go build ./cmd/alicante`)
  # resolves.
  cd "$(dirname "$0")/.."
  run_check
}

main "$@"
