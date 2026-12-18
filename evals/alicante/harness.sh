#!/usr/bin/env bash
# harness.sh prepares one neutral working directory per eval run (AGENT-01,
# evals/alicante/README.md). It copies the skill and a launcher named `alicante`
# that records every invocation in `<dir>/calls.log` and then runs the real
# binary, so a run's evidence is its own log and not something the subject has
# to remember to report.
#
# Usage: harness.sh <base-dir> <run>... [-- with CITA_BASE=<url>]
#   base-dir   directory that will hold the runs, outside the repository
#   run        neutral name of a run (a, b, ...); an existing one is replaced
#   CITA_BASE  optional base URL for the anonymous appointment API; when set,
#              the launcher exports ALICANTE_BASE_URL_CITA with it, so the run
#              never reaches the real server (AGENTS.md §2)
set -euo pipefail

repo="$(cd "$(dirname "$0")/../.." && pwd)"
base="${1:?usage: harness.sh <base-dir> <run>...}"
shift
if [ "$#" -eq 0 ]; then
  echo "harness.sh: no run names" >&2
  exit 2
fi

mkdir -p "$base"
for name in "$@"; do
  dir="$base/$name"
  rm -rf "$dir"
  mkdir -p "$dir"
  cp "$repo/internal/agentdocs/SKILL.md" "$dir/SKILL.md"
  cat > "$dir/alicante" <<EOF
#!/usr/bin/env bash
printf '%s\t%s\n' "\$(date -Iseconds)" "\$*" >> "$dir/calls.log"
exec "$repo/bin/alicante.exe" "\$@"
EOF
  if [ -n "${CITA_BASE:-}" ]; then
    # The base is part of the launcher, not of the environment the subject
    # sees: the run documents itself as `./alicante`, nothing else.
    sed -i '2i export ALICANTE_BASE_URL_CITA='"$CITA_BASE" "$dir/alicante"
  fi
  chmod +x "$dir/alicante"
  echo "prepared $dir"
done
