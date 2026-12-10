#!/usr/bin/env bash
# lint_comments.sh — AGENTS.md §5.1 hard rule (S4/S7): «Comentarios que narran
# historia, chats o decisiones ("X dijo que nunca") están prohibidos. El
# contexto va en el PR o en un ADR. Permitidos: doc comments de Go,
# // TODO(<ID>) con ID del backlog, //nolint con motivo, avisos de formato de
# fuente con enlace a docs/sources.md».
#
# What it flags, in every comment of the Go sources and the shell scripts:
#   1. narrative comments: history, chat or decision narration ("dijo que",
#      "decidimos", "en el chat", "as discussed", ...). The list is a curated
#      heuristic, not a semantic parser: extend it instead of arguing with it,
#      and put the context in the PR or an ADR, where it belongs.
#   2. `//nolint` without a reason: `//nolint` must be followed by `:` and a
#      non-empty reason (`//nolint:staticcheck // reason`); a bare `//nolint`
#      is an unexplained escape hatch (S7).
#   3. `TODO` without a backlog ID: only `// TODO(<ID>)` with an ID from
#      docs/ARRANQUE.md §15 is allowed; `// TODO`, `// TODO:` and `// TODO fix`
#      are all violations.
#
# Doc comments, source-format notes with a link to docs/sources.md and ordinary
# explanatory comments are allowed: they never match any pattern above.
#
# Usage:
#   scripts/lint_comments.sh               # lint the tree (the gate)
#   scripts/lint_comments.sh --self-test   # prove the linter in a sandbox
#
# Exit codes: 0 clean (or self-test passed), 1 findings (or self-test failed),
# 2 usage error.
#
# Portability: bash 3.2 compatible; no GNU-only flags, no `grep -P`; the
# analysis is POSIX awk. The self-test builds its sandbox with mktemp -d and
# removes it before exiting.
set -euo pipefail

usage() {
  echo "usage: lint_comments.sh [--self-test]" >&2
}

# Root of the tree to lint. Overridable only for --self-test, which builds its
# sandbox outside the repository.
# Root of the tree to lint. LINT_ROOT overrides it; --self-test uses that
# override to point the linter at its sandbox, which lives outside the
# repository.
ROOT="${LINT_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}"

# ---------------------------------------------------------------------------
# Analyzer. One awk invocation per file. It extracts comment text only — a `//`
# starts a comment when the rest of the line before it ends in whitespace and
# is not inside an unclosed string literal — so "https://..." inside a string
# is never mistaken for a comment.
# ---------------------------------------------------------------------------
readonly LINT_AWK='
BEGIN {
  # Narrative phrases (lowercase). Curated list; extend it when a new shape of
  # chat/history narration slips through review.
  phrases = "dijo que|me dijo|nos dijo|se dijo|dijeron|pidió que|pidio que|pidieron|me pide que|nos pide que|decidimos|decidió|decidio|acordamos|se acordó|se acordo|hablamos|se habló|hablo con|se hablo|me comento|me comentó|nos comento|nos comentó|comentamos|según lo hablado|como se hablo|como se comentó|en la reunion|en la reunión|en el chat|por chat|chat con|en la llamada|as discussed|as per our|per our conversation|we decided|i decided|we agreed|as agreed|he said|she said|they said|in the meeting|in the chat|on the call"
  n = split(phrases, P, "|")
}
function is_alnum(c) { return c ~ /[0-9A-Za-z]/ }
function boundary(s, pos, len) {
  pre = pos > 1 ? substr(s, pos - 1, 1) : ""
  post = substr(s, pos + len, 1)
  return !is_alnum(pre) && !is_alnum(post)
}
function fail(msg) {
  printf "%s:%d: %s\n", FILENAME, NR, msg
  findings++
}
function narrative(cm,   low, i, pos, m, pre, post) {
  low = tolower(cm)
  for (i = 1; i <= n; i++) {
    pos = index(low, P[i])
    if (pos > 1 && boundary(low, pos, length(P[i]))) {
      fail("comentario que narra historia/chat/decisión («" P[i] "»); el contexto va en el PR o en un ADR (AGENTS.md §5.1)")
      return
    }
  }
}
function check_nolint(cm,   p, after, reason, end) {
  p = index(cm, "nolint")
  if (p == 0) return
  if (substr(cm, p - 2, 2) != "//" && substr(cm, p - 3, 3) != "// ") return
  after = substr(cm, p + 6, 1)
  if (after != ":") {
    fail("//nolint sin motivo: escribe //nolint:<checker> // <motivo> (AGENTS.md §5.1)")
    return
  }
  reason = substr(cm, p + 7)
  end = index(reason, "//")
  if (end > 1) reason = substr(reason, 1, end - 1)
  gsub(/^[ \t]+|[ \t]+$/, "", reason)
  if (reason == "") {
    fail("//nolint sin motivo tras los dos puntos: escribe //nolint:<checker> // <motivo>")
  }
}
function check_todo(cm,   p, rest, id, c) {
  p = index(cm, "TODO")
  if (p == 0) return
  if (p > 1 && is_alnum(substr(cm, p - 1, 1))) return
  c = substr(cm, p + 4, 1)
  if (c == "") return
  if (c ~ /[A-Za-z0-9]/) return
  rest = substr(cm, p + 4)
  if (rest ~ /^[ \t]*[(]/) {
    id = substr(rest, index(rest, "(") + 1)
    id = substr(id, 1, index(id, ")") - 1)
    gsub(/^[ \t]+|[ \t]+$/, "", id)
    if (id == "") fail("// TODO() sin ID del backlog; escribe // TODO(<ID>) con el ID de docs/ARRANQUE.md §15")
    return
  }
  fail("TODO sin ID del backlog; escribe // TODO(<ID>) con el ID de docs/ARRANQUE.md §15")
}
{
  line = $0
  pos = 1
  while ((p = index(substr(line, pos), "//")) > 0) {
    p = p + pos - 1
    before = substr(line, 1, p - 1)
    if (p != 1 && before !~ /[ \t]$/) { pos = p + 2; continue }
    # Odd number of quotes before the //: it sits inside a string literal.
    tmp = before
    if (gsub(/"/, "", tmp) % 2 == 1) { pos = p + 2; continue }
    cm = substr(line, p)
    narrative(cm)
    check_nolint(cm)
    check_todo(cm)
    break
  }
}
END { exit findings > 0 ? 1 : 0 }
'

# list_files prints every Go source and shell script under $ROOT, except this
# script itself: lint_comments.sh embeds its deliberate bad cases as heredocs,
# so linting it would always trip on its own examples — the same reason
# scan_pii.sh excludes testdata/pii. The linter's real comments are ordinary
# explanatory text and stay within the rules.
list_files() {
  find "$ROOT" -type f \( -name '*.go' -o -path "$ROOT/scripts/*.sh" \) \
    -not -path "$ROOT/.git/*" -not -path "$ROOT/scripts/lint_comments.sh" | sort
}

lint_files() {
  local file
  while IFS= read -r file; do
    [ -n "$file" ] || continue
    awk "$LINT_AWK" "$file" || true
  done <<EOF
$1
EOF
}

main() {
  if [ "${1:-}" = "--self-test" ]; then
    [ "$#" -eq 1 ] || { usage; exit 2; }
    self_test
    return
  fi
  [ "$#" -eq 0 ] || { usage; exit 2; }

  local findings
  findings="$(lint_files "$(list_files)" 2>&1 || true)"
  if [ -n "$findings" ]; then
    echo "FALLO: comentarios que violan AGENTS.md §5.1:" >&2
    printf '%s\n' "$findings" | sed 's/^/    /' >&2
    exit 1
  fi
  echo "lint_comments: OK (sin comentarios narrativos, //nolint sin motivo ni TODO sin ID)"
}

self_test() {
  # tmp is global on purpose: the EXIT trap below fires after this function
  # returns, when a local would already be gone.
  tmp="$(mktemp -d)"
  trap 'rm -rf "${tmp:-}"' EXIT
  local out status=0

  mkdir -p "$tmp/scripts"
  cat > "$tmp/bad.go" <<'EOF'
package bad

// Juan dijo que nunca se puede reservar sin confirmar, así que lo dejamos así.
func bad() {
	_ = 1 // TODO: explicar esto
	_ = 2 //nolint
	_ = 3 // hablamos en el chat y decidimos dejarlo
}
EOF
  cat > "$tmp/good.go" <<'EOF'
// Package good documents the command; this doc comment is allowed.
package good

// Get returns the notice list. Callers must check meta.stale before showing
// data, y el formato de la fuente está documentado en docs/sources.md.
func Get() {}

// TODO(QA-02) remove the temporary shim once MCP-01 lands.
func shim() {}

//nolint:staticcheck // the legacy field name is part of the JSON contract
var legacy = 1
EOF
  cat > "$tmp/scripts/x.sh" <<'EOF'
#!/usr/bin/env bash
# check.sh is the single source of truth for "green".
set -euo pipefail
EOF

  out="$(LINT_ROOT="$tmp" "$0" 2>&1 >/dev/null || true)"
  if [ -z "$out" ]; then
    echo "FALLO: el linter no detectó el caso malo del sandbox" >&2
    status=1
  else
    echo "OK: detecta el caso malo del sandbox:"
    printf '%s\n' "$out" | sed 's/^/    /'
  fi

  rm "$tmp/bad.go"
  out="$(LINT_ROOT="$tmp" "$0" 2>&1 >/dev/null || true)"
  if [ -n "$out" ]; then
    echo "FALLO: el linter se disparó con el sandbox limpio:" >&2
    printf '%s\n' "$out" | sed 's/^/    /' >&2
    status=1
  else
    echo "OK: sin falsos positivos en el sandbox limpio (doc comments, TODO(QA-02), //nolint:staticcheck // motivo)"
  fi

  return "$status"
}
main "$@"
