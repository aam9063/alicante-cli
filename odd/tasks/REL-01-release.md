# REL-01 · Publicación: GoReleaser, `install.sh`, Homebrew, Scoop y README con capturas

Rama `al/rel-01` (worktree `alicante-cli-wt/rel-01`) desde `dev` · ola 8 (agentes
y publicación) · los ficheros de distribución que pide la estructura del
ARRANQUE: `.goreleaser.yaml`, `.github/workflows/release.yml`, `scripts/install.sh`,
la receta de Homebrew tap y el manifiesto de Scoop, `LICENSE` (MIT), `CLAUDE.md`,
`CHANGELOG.md` y el `README.md` con aviso de no oficial, atribución y capturas de
la terminal. No se publica ninguna release ni se crea ningún tag desde aquí: la
configuración queda lista para que el dueño la dispare.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 8: agentes y publicación»), verbatim:
  > | REL-01 | GoReleaser, `install.sh`, Homebrew, Scoop, README con capturas |

- **S2** — Stack de releases (docs/ARRANQUE.md §8.1), verbatim:
  > | Releases | GoReleaser, `install.sh`, Homebrew tap, Scoop | |

- **S3** — Estructura del repositorio (docs/ARRANQUE.md §8.3), verbatim (solo los ficheros que esta tarea crea o actualiza):
  > ├── AGENTS.md
  > ├── CLAUDE.md                     una línea: @AGENTS.md
  > ├── README.md                     aviso de no oficial, fuentes y atribución
  > ├── LICENSE                       MIT
  > ├── NOTICE                        solo si algún día se reutiliza código de terceros
  > ├── CHANGELOG.md
  > ├── go.mod                        module github.com/aam9063/alicante-cli
  > ├── Makefile
  > ├── .goreleaser.yaml
  > ...
  > ├── scripts/  (check.sh, require_review.sh, install.sh)
  > └── .github/workflows/ (ci.yml, release.yml)

- **S4** — Licencia (docs/ARRANQUE.md §11, decisiones), verbatim:
  > | D-04 | Licencia | MIT |

- **S5** — Contrato del CHANGELOG y la versión (docs/ARRANQUE.md §3 P-09), verbatim:
  > | P-09 | **El esquema es un contrato** con `schema_version`. Cambios en PR aparte y en el CHANGELOG. |

- **S6** — Política de ramas (AGENTS.md §6), verbatim:
  > - Ramas largas: `main` (protegida, solo releases, solo la mueve una persona) y `dev` (integración).
  > - El agente commitea, pushea, abre el PR contra `dev` y lo mergea con rebase cuando el CI está verde y el informe de review existe. La rama se borra al mergear.
  > - **Nunca** push ni merge a `main`. **Nunca** `--force` sobre `dev`.

- **S7** — Límites del dueño (2026-12-16), verbatim:
  > LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anotá las lecturas en origen con fecha, P-12); no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona; los nombres oficiales de instalaciones se dejan (decisión mía); ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

## Tasks

- T1 · S1, S2, S3, S5, S6 · escritor `gentle-ai-worker` · `.goreleaser.yaml` (formato v2 de GoReleaser): `cmd/alicante`, `goos` linux/darwin/windows, `goarch` amd64/arm64 (excluyendo combinaciones que no compilan si hace falta), `ldflags` con `-s -w -X main.version={{.Version}}` (la versión es `var version` en `cmd/alicante/main.go`), archivos `tar.gz` y `zip` para windows, `checksums.txt`, `changelog` desde git, `builds` con `CGO_ENABLED=0`; `release.yml` en `.github/workflows/` que dispare con tags `v*` y ejecute GoReleaser (preparado para que lo dispare el dueño, sin ejecutarlo aquí); configuración de Homebrew tap y Scoop documentada y con su plantilla en el repo (p. ej. `packaging/homebrew/` y `packaging/scoop/`) sin inventar un repositorio de tap que no existe: se deja claro qué URL/entorno (`HOMEBREW_TAP_GITHUB_TOKEN`, `GITHUB_TOKEN`) necesita el dueño · commit: (pendiente)
- T2 · S1, S3, S4, S7 · escritor `gentle-ai-worker` · `scripts/install.sh` (POSIX sh): detecta OS y arquitectura, descarga el asset de la última release de GitHub (o de la versión que se le pase), verifica `checksums.txt` con `sha256sum`/`shasum`, instala en `~/.local/bin` por defecto con opción de destino; funciona sin red solo en `--help`/validación de argumentos (los tests no tocan la red); `LICENSE` MIT con titular «alicante-cli contributors» (sin nombre de persona, S7); `CLAUDE.md` con la línea `@AGENTS.md`; `CHANGELOG.md` con la versión actual y la sección de cambios del esquema si aplica (P-09) · commit: (pendiente)
- T3 · S1, S3 · escritor `gentle-ai-worker` · `README.md`: aviso de no oficial y atribución de fuentes, qué es, instalación (binario, `install.sh`, Homebrew, Scoop) y **capturas reales de la terminal** hechas con el binario del repo (índice, búsqueda, una pantalla de la TUI —usa los mecanismos ya existentes del repo, p. ej. `make preview`/`teatest`, y datos de `testdata/`, sin datos personales ni capturas inventadas), secciones de uso por grupos, `--json`, MCP, vigilancias, tramitar (con la regla de que la persona se identifica y firma ella misma) y enlace a las docs; sin prometer nada que no exista · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-16, verbatim):
> Después de la ola 2B: TUI-03, REL-01 y las docs públicas (docs/sources.md no existe; faltan cli-spec.md, mcp.md, adr/ y glossary.md).

L2 (decisión técnica del agente, 2026-12-17): REL-01 deja la publicación **lista para disparar**, no publica nada: ni tag, ni release, ni push a `main` (S6 y S7). El titular del copyright de la licencia MIT es «alicante-cli contributors» (sin el nombre de ninguna persona, S7). No se inventa un repositorio de Homebrew tap ni de Scoop: se dejan las plantillas y las variables que necesita el dueño, con la documentación de qué falta para activarlos. Las capturas del README salen del binario y de los datos de `testdata/`, nunca de datos reales de una persona.

L3 (implementación T1–T3, 2026-12-17):

**Creados:** `.goreleaser.yaml` (v2: `cmd/alicante`, `CGO_ENABLED=0`, las seis combinaciones linux/darwin/windows × amd64/arm64, ldflags `-s -w -X main.version={{.Version}}`, archivos tar.gz con zip para Windows, `checksums.txt` sha256, changelog de git filtrado excluyendo `docs:`/`test:`/`ci:`/merges; los bloques `brews` y `scoops` quedan **comentados** hasta que el dueño cree el tap y el bucket, con las variables `HOMEBREW_TAP_GITHUB_TOKEN`/`GITHUB_TOKEN` documentadas en el propio fichero), `.github/workflows/release.yml` (tags `v*`, `contents: write`, checkout `fetch-depth: 0`, `setup-go` con `go-version-file: go.mod`, GoReleaser en modo release; y el job opcional `packaging` que solo publica Homebrew/Scoop cuando existen el secret y el repositorio del tap — sin el tap sale exit 0 con el aviso de salto — y que renderiza las plantillas de `packaging/` con los checksums de la release recién publicada), `packaging/render.sh` + `packaging/publish_homebrew.sh` + `packaging/publish_scoop.sh`, `packaging/homebrew/Formula/alicante.rb.tmpl` y `packaging/homebrew/README.md`, `packaging/scoop/alicante.json.tmpl` y `packaging/scoop/README.md` (los dos README dicen qué repositorio crear el dueño y qué token fijar; ninguno existe todavía y no se ha inventado ninguno), `scripts/install.sh` (POSIX sh `set -eu`), `LICENSE` (MIT, 2026, «alicante-cli contributors»), `CLAUDE.md` (exactamente `@AGENTS.md`), `CHANGELOG.md` (Keep a Changelog, solo `[Unreleased]`, sin fechas inventadas, con el catálogo vacío de tramitar y las fuentes pendientes declaradas) y `README.md` reescrito (aviso de no oficial, atribución, instalación en las cuatro vías diciendo cuáles esperan el tap del dueño, capturas reales, grupos, `--json`, MCP con `--allow-tramitar`, vigilancias, tramitar con la regla de que la persona se identifica y firma, enlaces a docs). `ci.yml`, `.gitignore` y `check.log` no se han tocado.

**Verificado ejecutando** (todo en `C:/Users/alber/orca/alicante-cli-wt/rel-01`, rama `al/rel-01`):
- Matriz de builds: `GOOS/GOARCH` con `CGO_ENABLED=0 go build ./cmd/alicante` — `linux/amd64` OK, `linux/arm64` OK, `darwin/amd64` OK, `darwin/arm64` OK, `windows/amd64` OK, `windows/arm64` OK. Las seis combinaciones compilan: **no se ha excluido ninguna**.
- `make build` y las capturas del README: `./bin/alicante` (índice completo), `./bin/alicante search cita --in commands` (índice de comandos, determinista y sin red; el bloque de normativa del buscador se describe, no se captura, porque depende del índice local de `regs sync`) y `go run ./tools/tuipreview` (marco «pantalla del grupo (atajo 1)», el mecanismo del repo para enseñar la TUI sin terminal). El ejemplo del sobre `--json` sale del golden `internal/cli/testdata/golden/notices.json` (capturas de `testdata/edictos/`) y está etiquetado como tal.
- `gofmt -l internal/ cmd/` → vacío (ningún fichero Go cambia en esta tarea).
- `go build ./...` → OK.
- `go test ./internal/cli/... -count=1` → `ok … 46.117s` (los goldens no cambian).
- `bash scripts/scan_pii.sh` → OK; `bash scripts/lint_comments.sh` → OK (los tres scripts nuevos de `packaging/` y `install.sh` pasan sin comentarios narrativos).
- `sh -n scripts/install.sh` y `bash -n` de los tres scripts de `packaging/` → OK.
- `install.sh` sin red: `--help` exit 0; flag desconocido, argumento inesperado, `--version` sin valor y `--version 1.2` (tag mal formado) exit 2 cada uno; OS y arquitectura no soportados rechazados con exit 2 usando un shim de `uname` en el PATH (SunOS y mips), sin tocar la red.
- `packaging/render.sh` con un `checksums.txt` fabricado en un directorio temporal: rinde la fórmula y el manifiesto con los sha256, sin dejar ningún placeholder, y el JSON del manifiesto parsea (`python -c json.load`). `publish_homebrew.sh`/`publish_scoop.sh`: probadas solo las rutas de error (falta el fichero renderizado → mensaje y salida con error); el camino de commit/push no se ha ejecutado.
- `.goreleaser.yaml` y `release.yml` parsean como YAML (PyYAML) y el bloque `builds` se ha asertado campo a campo por script.

**Verificado solo por lectura / huecos honestos:**
- **GoReleaser no está instalado** en esta máquina y instalarlo queda fuera de la tarea: la configuración está validada por parseo YAML y por conocimiento del esquema v2, **no** por `goreleaser check`. Antes de la primera release el dueño debería correr `goreleaser check`. Además, `format` está deprecado en favor de `formats` desde GoReleaser 2.4: se eligió `format` porque cualquier 2.x lo acepta, y el comentario del fichero lo dice.
- El camino con red de `install.sh` (resolver el último tag por la redirección `releases/latest`, descargar, verificar el sha256, extraer, instalar) **no se ha ejecutado**: los tests no tocan la red. Solo se han probado `--help`, la validación de argumentos y las negativas de OS/arquitectura.
- `release.yml` no se ha corrido en CI: el job `goreleaser` y la puerta del job `packaging` (secret ausente → skip exit 0) están revisados por lectura, no observados en una ejecución real.
- La plantilla Ruby de Homebrew no pasa `brew audit` (no hay `brew` en esta máquina y es una plantilla, no una fórmula).
- Los bloques `brews`/`scoops` de GoReleaser quedan comentados: el tap y el bucket no existen. Cuando el dueño los active, una `goreleaser check` de verdad es el primer paso.
- Directorios temporales dejados fuera del árbol y que el padre puede borrar: `/tmp/alicante-rel01-matrix.phz2P6` (binarios de la matriz), `/tmp/alicante-rel01-uname.DK2Wmt` y `/tmp/alicante-rel01-uname2.RjJ1Fh` (shims de `uname`), `/tmp/alicante-rel01-render.wqGDEp` (ensayo de `render.sh`), y `/tmp/alicante-rel01-index.txt`, `/tmp/alicante-rel01-search.txt` y los `/tmp/rel01-*.txt` (salidas de verificación).

**Cobertura de specs:** S1 (fila de la ola 8), S2 (stack GoReleaser + install.sh + Homebrew tap + Scoop, el tap y el bucket documentados como pendientes del dueño), S3 (los ficheros de estructura de §8.3 que esta tarea crea), S4 (MIT, D-04), S5 (el CHANGELOG lleva los cambios y el contrato del esquema en su grupo; P-09), S6 (nada de tag, release ni push: la configuración queda lista para disparar), S7 (sin datos personales: las capturas son del índice y del buscador de comandos; titular de licencia «alicante-cli contributors»; nada inventado: lo pendiente se declara).

L4 (corrección tras la review adversarial jd-judge-a, 2026-12-17): ronda de corrección sobre `al/rel-01` rebaseada a dev 174e469 (HEAD 94f2d37). Los seis hallazgos quedan cerrados:

- **JD-A-001 (crítico)** — `.goreleaser.yaml`: la sección de checksums usaba la clave inexistente `checksums` (lista); es ahora `checksum:` (mapa) con `name_template: "checksums.txt"` y `algorithm: sha256`. Verificado por parseo PyYAML: las claves top-level son exactamente `archives, builds, changelog, checksum, metadata, project_name, release, version` — ninguna desconocida contra el esquema v2; `metadata`, `release` y los bloques comentados `brews`/`scoops` no cambian.
- **JD-A-002 (crítico)** — `install.sh`: `verify()` escribía la línea esperada de `sha256sum -c` con el nombre del asset de la release mientras el archivo en disco era `${work}/archive.tar.gz`, así que toda instalación moría con exit 2. Ahora la línea lleva el basename del archivo en disco. Ejercitado sin red: checksum correcto → instala (exit 0, binario ejecutable); checksum corrupto → «sha256 mismatch», exit 2 y el directorio de instalación no llega a crearse.
- **JD-A-003 (alto)** — `install.sh`: al `curl` de `resolve_latest_tag()` le faltaba `-L`, así que `%{url_effective}` devolvía la URL pedida y la ruta por defecto moría siempre. Añadido `-L`. Sonda con servidor de bucle (302 en `/releases/latest` → `/releases/tag/v1.2.3-rc1`) y shim de `curl`: con `-L` el tag se resuelve; control negativo sin `-L` devuelve la URL pedida y no resuelve — el arreglo es el que carga el comportamiento.
- **JD-A-005 (medio)** — `release.yml`: el job `packaging` autenticaba el `gh release download` con `HOMEBREW_TAP_GITHUB_TOKEN`, que solo cubre el tap. El paso se ha partido: «Download the checksums of the release» usa `secrets.GITHUB_TOKEN`, y el paso de publicación conserva `HOMEBREW_TAP_GITHUB_TOKEN` para el clon/push al tap y al bucket. Verificado por parseo YAML (tokens por paso).
- **JD-A-006 (medio)** — elegido pasar el token: el job `goreleaser` de `release.yml` lleva ahora `HOMEBREW_TAP_GITHUB_TOKEN: ${{ secrets.HOMEBREW_TAP_GITHUB_TOKEN }}` en su env, así que el comentario del bloque comentado `brews`/`scoops` de `.goreleaser.yaml` («release.yml passes HOMEBREW_TAP_GITHUB_TOKEN through») es verdad y no ha hecho falta tocarlo. Los README de `packaging/` no hacían la afirmación equivocada (solo hablan del token para los caminos de publicación): sin cambio.
- **JD-A-007 (aviso)** — `README.md`: la fila `council` decía «sin asunto propio» y `internal/watch/kind.go` da a council `SubjectGrep` (texto plano). Corregida a «texto plano (término de búsqueda en la orden del día del pleno)». El resto de la tabla re-cotejada fila a fila contra `kinds` de `kind.go`: coincide (intervalos, taxas sin asunto, pendientes DIA-01/DIA-04/DEP-05, deporte-categoría, fecha de alta).
- **JD-A-008 (aviso)** — `install.sh`: el `sed` del tag truncaba sufijos de pre-release y los fallos de descarga dejaban escapar los códigos de curl/wget (22/6/7) en vez del exit 2 documentado. Dos matices observados: (1) con solo `-` en la clase, `v1.2.3-rc1` se truncaba a `v1.2.3-` (la clase se come el guion y para en la letra), así que la clase lleva alfanuméricos: `[0-9A-Za-z.-]` — `v1.2.3` y `v1.2.3-rc1` se resuelven completos; (2) cada invocación de curl/wget de `fetch()` va ahora con `|| die`, y una descarga 404 (v9.9.9 inexistente) sale con «download failed», exit 2 y nada instalado.

**Verificado ejecutando** (todo offline, sin tocar la red; servidor HTTP de bucle `127.0.0.1` que solo sirve capturas fabricadas en un directorio temporal, con shim de `curl` que reescribe las URLs de GitHub al bucle y shim de `uname` que reporta Linux/x86_64 en este host Windows): `sh -n scripts/install.sh` OK; `bash -n` de los tres scripts de `packaging/` OK; `sh scripts/install.sh --help` exit 0; matriz de argumentos: `--bogus`→2, `extra`→2, `--version` sin valor→2, `--version 1.2`/`v1.2`/`foo`→2 («expects a tag»), `--help`→0; sondas de `verify()` y de `-L` arriba descritas; parseo PyYAML de `.goreleaser.yaml` y `release.yml` con asertos de claves y tokens; `bash scripts/scan_pii.sh` OK; `bash scripts/lint_comments.sh` OK; `gofmt -l internal cmd` vacío y el diff no toca ningún fichero Go (`git diff --name-only | grep -c '.go$'` → 0). El servidor del bucle se paró al terminar.

**Queda honesto:** `goreleaser check` sigue sin poder correrse aquí (no está instalado); la configuración se valida por esquema v2 y parseo. La sonda es un shim de bucle, no la redirección real de GitHub. Directorios temporales fuera del árbol que el padre puede borrar: `/tmp/rel01-fix-AOQtfxIv` (servidor, shims, capturas falsas, salidas de instalación de prueba), `/tmp/rel01-fix-probes-dir.txt` y su par en `C:/tmp/rel01-fix-AOQtfxIv` (los ficheros escritos con herramienta de escritura aterrizan en `C:\tmp`). No se ha creado ningún tag, release ni push.
