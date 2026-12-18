# DOCS-01 · Las docs públicas: `sources.md`, `cli-spec.md`, `mcp.md`, `adr/` y `glossary.md`

Rama `al/docs-publicas` (worktree `alicante-cli-wt/docs-pub`) desde `dev` · ola 8
(agentes y publicación) · `docs/` sin tocar el ARRANQUE ni la firma de
`docs/legal.md`. Hoy faltan los cinco documentos que la estructura del ARRANQUE
manda y que AGENTS.md y el README ya citan: `docs/sources.md` (no existe),
`docs/cli-spec.md`, `docs/mcp.md`, `docs/adr/` y `docs/glossary.md`.

## Specs

- **S1** — Estructura de `docs/` (docs/ARRANQUE.md §8.3), verbatim:
  > ├── docs/
  > │   ├── ARRANQUE.md
  > │   ├── sources.md                resultado de los SPIKE: URL, formato, cabeceras, ejemplos
  > │   ├── legal.md                  gate H-01, una fila firmada por fuente
  > │   ├── feature-map.md            comando → fuente → código → cómo reproducir
  > │   ├── cli-spec.md
  > │   ├── mcp.md
  > │   └── adr/

- **S2** — El glosario (AGENTS.md §9), verbatim:
  > - **Glosario:** `docs/glossary.md` (edicto, OEP, turno libre, promoción interna, estabilización, BOP, DOGV, PLACSP, BDNS, DIR3, Cl@ve, handoff, día inhábil, JGL, ROP, ITA).

- **S3** — Lo que el proyecto ya promete de `docs/sources.md` (AGENTS.md §0), verbatim:
  > > Lee `docs/ARRANQUE.md`, `docs/sources.md` y `docs/legal.md` antes de tu primera tarea.

  Y AGENTS.md §4, verbatim:
  > - Antes de tocar una fuente, lee su sección en `docs/sources.md` y su fila en `docs/legal.md`.

- **S4** — Orden del dueño (2026-12-16), verbatim:
  > Después de la ola 2B: TUI-03, REL-01 y las docs públicas (docs/sources.md no existe; faltan cli-spec.md, mcp.md, adr/ y glossary.md).

- **S5** — Límites del dueño (2026-12-16), verbatim:
  > LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anotá las lecturas en origen con fecha, P-12); no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona; los nombres oficiales de instalaciones se dejan (decisión mía); ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

## Tasks

- T1 · S1, S3, S5 · escritor `gentle-ai-worker` · `docs/sources.md`: una sección por fuente con lo que el repositorio ya verificó — fila de `docs/legal.md` (SRC-*), URL(s) y formato, cabeceras capturadas en `testdata/<fuente>/` (una lista de ficheros, no descripciones inventadas), frescura/caché si está en `docs/feature-map.md`, y lo que la fuente no publica o está bloqueado (meta.notice, con la fecha de la captura si se conoce). Todo derivado de `docs/legal.md`, `docs/feature-map.md`, `docs/spikes/*.md` y `testdata/`: nada inventado; lo que no esté verificado se dice como pendiente · commit: (pendiente)
- T2 · S1, S5 · escritor `gentle-ai-worker` · `docs/cli-spec.md`: el contrato de la CLI derive de la fuente de verdad: la ayuda y el índice reales (`bin/alicante --help`, grupos y alias de `internal/cli`), el sobre de §6.1 (`schema_version`, `data`, `meta`), los códigos de salida de §6.3, el objeto `handoff` de §6.4, `--json`/`--jsonl`, `--offline`, `ALICANTE_DEBUG`, qué va por stdout y qué por stderr, `NO_COLOR`/`ALICANTE_NO_BANNER` (citados verbatim de ARRANQUE cuando existan) · commit: (pendiente)
- T3 · S1, S5 · escritor `gentle-ai-worker` · `docs/mcp.md`: el servidor MCP tal como está: `alicante mcp` stdio y `--http` (loopback por defecto, `--token` fuera y con `--allow-tramitar`), la lista **real** de herramientas de lectura del registro (cuéntala con el binario o el registro, 53 hoy), las seis de tramitar tras `--allow-tramitar` con `destructiveHint` y la elicitación de `tramitar_click`, resources y prompts existentes, y las reglas de §9 citadas verbatim · commit: (pendiente)
- T4 · S1, S5 · escritor `gentle-ai-worker` · `docs/adr/`: un fichero por decisión de la tabla de §11 del ARRANQUE (D-01..D-21, con `0001-...md` etc.), con contexto, decisión (citada de la tabla, sin adornos) y consecuencias verificables en el repo; sin inventar decisiones nuevas ni cambiar el sentido · commit: (pendiente)
- T5 · S2, S5 · escritor `gentle-ai-worker` · `docs/glossary.md`: los dieciséis términos de la lista de S2 (edicto, OEP, turno libre, promoción interna, estabilización, BOP, DOGV, PLACSP, BDNS, DIR3, Cl@ve, handoff, día inhábil, JGL, ROP, ITA), definidos con lo que el repositorio y las fuentes legales ya dicen (y lo que no se puede afirmar, dicho como tal) · commit: (pendiente)
- T6 · S1–S5 · escritor `gentle-ai-worker` · verificación: ningún fichero de código cambia; `bash scripts/check_legal.sh`, `bash scripts/lint_comments.sh`, `bash scripts/scan_pii.sh` y, si es posible, `bash scripts/check_feature_map.sh` o su comprobación manual; revisar que los enlaces relativos entre docs (`docs/legal.md#...`, `docs/feature-map.md`, `docs/spikes/...`) existen; Log con la evidencia y lo que quede pendiente · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-16, verbatim):
> Después de la ola 2B: TUI-03, REL-01 y las docs públicas (docs/sources.md no existe; faltan cli-spec.md, mcp.md, adr/ y glossary.md).

L2 (decisión técnica del agente, 2026-12-17): las docs públicas se escriben **desde el repositorio**, no de memoria: `docs/sources.md` sale de las filas de `docs/legal.md`, los `docs/spikes/*.md` y los ficheros de `testdata/`; `cli-spec.md` de la ayuda y los códigos reales; `mcp.md` del registro real de herramientas (contado); `adr/` de la tabla de decisiones del ARRANQUE §11 sin cambiarla; `glossary.md` de la lista de AGENTS §9. No se toca `docs/legal.md` (ni su firma) ni `docs/ARRANQUE.md`; lo que no esté verificado se dice como pendiente, nunca se inventa.

L3 (2026-12-17, T1 y T5 — `docs/sources.md` y `docs/glossary.md`):

**Escrito:**
- `docs/sources.md` (879 líneas): cabecera con el propósito (resultado de los SPIKE, ARRANQUE §8.3) y una sección por fuente, en el orden del inventario de `docs/legal.md`: las filas SRC-* y EXT-*, cada una con publicador, URLs, formato, robots/cabeceras cuando el repo los registra, capturas reales de `testdata/` (listas de ficheros, no descripciones), caché/frescura de `docs/feature-map.md` y lo que la fuente no publica o está bloqueado (meta.notice, pendientes, con fechas de captura solo donde el repo las declara).
- `docs/glossary.md` (129 líneas): los términos de la lista de AGENTS.md §9 tal cual está escrita (edicto, OEP, turno libre, promoción interna, estabilización, BOP, DOGV, PLACSP, BDNS, DIR3, Cl@ve, handoff, día inhábil, JGL, ROP, ITA). Nota honesta: la tarea dice «diecisiete términos», pero la lista verbatim de S2/AGENTS §9 tiene 16 entradas; se cubren las 16, ninguna inventada.

**Verificado:**
- `bash scripts/scan_pii.sh` → `scan_pii: OK` (exit 0).
- `bash scripts/lint_comments.sh` → `lint_comments: OK` (exit 0).
- Enlaces relativos markdown escritos (`]…(docs|odd|testdata|internal)/…`): todos existentes (0 MISSING).
- Rutas citadas con extensión de fichero en ambos docs: todas existentes en el árbol (0 MISSING).
- `git status --short`: solo ficheros sin trackear de esta tarea (`docs/sources.md`, `docs/glossary.md`) más los que ya existían sin trackear antes de este trabajo (`docs/adr/`, `docs/cli-spec.md`, `docs/mcp.md`, `odd/tasks/DOCS-01-publicas.md`); ningún fichero trackeado modificado.

**Gaps honestos:**
- Las fechas de la nueva doc son solo las que el repo declara (spikes, filas legales, feature-map); donde no había fecha registrada, no se indica.
- `docs/sources.md` no reproduce nombres de personas (las firmas de `docs/legal.md` no se copian); las decisiones se citan por su fuente.
- Secciones con «no registrado» / «pendiente» donde el repo no tiene evidencia: SRC-OOAA (sin spike), SRC-OPEN (bloqueado, sin pasada en vivo), SRC-BPM (pendiente de SPIKE-09), SRC-DEP-PLAT y SRC-DEP-ESC (fetch fallido / 429), EXT-AEMET (sin SPIKE), EXT-EXTR (solo enlace), EXT-GVA-VIV (listados por municipio no encontrados), EXT-FARMA (capturas retiradas por el no-go legal).

L4 (corrección de la tarea, 2026-12-17): la lista de AGENTS.md §9 tiene **16** términos (no «diecisiete», como decía T5 por un recuento mío); corregido en T5 y anotado en el Log por el escritor de `glossary.md`. Las tres unidades de la tarea se escribieron en paralelo sobre superficies disjuntas (`sources.md`+`glossary.md`, `cli-spec.md`+`mcp.md`, `adr/`) y el ADR que faltaba (D-22, la tabla vive en ARRANQUE §16, no §11) se añadió después.

L5 (ronda de correcciones tras la revisión adversarial jd-judge-a, 2026-12-17): cerrados JD-A-001 (`docs/mcp.md`: la divergencia con §9 cita `grants_list`, no un «grua-afines» inventado), JD-A-002 (`docs/cli-spec.md`: `meta` tiene nueve campos, sin el paréntesis confuso), JD-A-003 (`schemas/notice.json` en vez de un `edict.json` inexistente), JD-A-004 (`docs/glossary.md`: OEP = Oferta de Empleo Público, con la nota de que el repo solo lo nombra y los spikes hablan del «año del OEP de origen de la plaza»), JD-A-005 (`docs/adr/0007`: el empadronamiento *será* el primer trámite certificado, pendiente de SPIKE-09/TRAMITA-05; el catálogo sigue vacío) y JD-A-006 (`docs/glossary.md`: la cita del handoff es de ARRANQUE §1.1, no «§intro»). Sin cambios de código; `scan_pii.sh` y `lint_comments.sh` en verde; enlaces relativos comprobados.
