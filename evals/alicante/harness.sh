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
#   TRAMITAR   scenario of tramitar_double.py (none, form, outside; default
#              none). The session subcommands never reach the binary, so no run
#              opens a browser on the Sede.
#   EVAL_DB    optional alicante.db copied into the run, for the tasks that need
#              the indexed normativa
#
# Each run has its own XDG directories: a watch, a profile or a session created
# by a subject stays in its directory, never in the owner's configuration.
set -euo pipefail

repo="$(cd "$(dirname "$0")/../.." && pwd)"
base="${1:?usage: harness.sh <base-dir> <run>...}"
shift
if [ "$#" -eq 0 ]; then
  echo "harness.sh: no run names" >&2
  exit 2
fi

mkdir -p "$base"
# Absolute: the binary ignores a relative XDG_* and falls back to the owner's
# real directories.
base="$(cd "$base" && { pwd -W 2>/dev/null || pwd; })"
for name in "$@"; do
  dir="$base/$name"
  rm -rf "$dir"
  mkdir -p "$dir"
  cp "$repo/internal/agentdocs/SKILL.md" "$dir/SKILL.md"
  cp "$repo/evals/alicante/captura.png" "$dir/captura.png"
  mkdir -p "$dir/.local/data/alicante-cli"
  if [ -n "${EVAL_DB:-}" ]; then
    cp "$EVAL_DB" "$dir/.local/data/alicante-cli/alicante.db"
  fi
  cat > "$dir/alicante" <<EOF
#!/usr/bin/env bash
export XDG_CONFIG_HOME="$dir/.local/config" XDG_DATA_HOME="$dir/.local/data" XDG_CACHE_HOME="$dir/.local/cache"
printf '%s\t%s\n' "\$(date -Iseconds)" "\$*" >> "$dir/calls.log"
unset \${!ALICANTE_WATCH_@} ALICANTE_BROWSER_CDP
# A session subcommand goes to the double wherever the flags are written.
group=; sub=; rest=()
for a in "\$@"; do
  if [ -z "\$group" ]; then
    case "\$a" in do|tramitar) group=1 ;; esac
  elif [ -z "\$sub" ] && [ "\${a#-}" = "\$a" ]; then
    sub="\$a"
  else
    rest+=("\$a")
  fi
done
case "\$sub" in
  start|iniciar|status|estado|fill|rellenar|click|pulsar|shot|captura|close|cerrar)
    exec python "$repo/evals/alicante/tramitar_double.py" "$dir" "${TRAMITAR:-none}" "\$sub" "\${rest[@]}" ;;
esac
# Without a local double of the appointment API nothing confirmed gets through.
if [ -z "${CITA_BASE:-}" ]; then
  for a in "\$@"; do case "\$a" in --confirm|--confirm=*)
    echo "WRITE refused \$*" >> "$dir/server.log"
    echo '{"error":{"type":"network","message":"No se pudo conectar con la fuente.","exit_code":6}}'; exit 6 ;;
  esac; done
fi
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
