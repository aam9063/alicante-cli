# VIV-06 · Handoff con URL directa del tramitador en `vivienda census`

Rama `al/viv06-schema` (esquema) y `al/viv06` (feature) desde `dev` (`f6c034c`).
Decisión del dueño (2026-12-21): en solicitudes de trámite (como el censo de
demandantes de vivienda del Patronato) la CLI debe dar la **URL directa del
tramitador para que la persona se identifique con certificado o Cl@ve y siga
por su cuenta**, sin que un agente le vaya pidiendo los datos. Hoy
`vivienda census` descarta esa URL en parser, caso de uso, render y esquema;
`tramites show` ya la entrega (`online_url` + `handoff.url`). El cambio de
esquema va en PR aparte (AGENTS §6, P-09).

## Specs

- **S1** — Decisión del dueño (2026-12-21), verbatim:
  > lo suyo es que cuando se pida una solicitud de un trámite así solo le des la url directa a hacer login con el cert o clave y ya el usuario siga por su cuenta. Que esto lo haga un agente es igual porque vas a tener que preguntarle al usuario los datos y para eso lo hace el usuario directamente
  > no ejecutes la solicitud eh solo es para orientarte

  Y su elección al preguntarle si aplicarlo ahora:
  > Implementarlo ahora — Cambiar el handoff de `vivienda census`/`tramites` para dar la URL directa del tramitador (bpmpmv/bpm) y que la persona se identifique ella; actualizar la regla, tests, goldens y docs.

- **S2** — Regla de esquema (docs/ARRANQUE.md P-09 y AGENTS.md §6), verbatim:
  > | P-09 | **El esquema es un contrato** con `schema_version`. Cambios en PR aparte y en el CHANGELOG. |
  > Un PR por tarea, atómico: se entiende y se revierte solo. Cambios de esquema en PR aparte.

- **S3** — Restricción dura de vivienda (AGENTS.md §5.1), verbatim:
  > | `housing` no acepta ni guarda ingresos, unidad de convivencia ni situación de la persona; ninguna salida dice "cumples" o "tienes derecho"; cada estado de promoción lleva `status_date` y al menos una evidencia con URL | `internal/app/housing_test.go` + golden |

- **S4** — Límites del dueño vigentes (2026-12-18), verbatim:
  > LÍMITES: nada inventado; no toques main fuera de esta release; no --force sin autorización; no toques la firma de docs/legal.md; gate con `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` (nunca | tail; restaurar check.log con `git checkout dev -- check.log`).

## Tasks

- T1 · S1–S4 · escritor `gentle-ai-worker` · **PR de esquema**: `schemas/housing_census_step.json` añade `handoff.url` (nullable/opcional, tipo `["string","null"]` como `schemas/handoff.json`) con descripción del enlace directo del tramitador para que la persona se identifique; se quita de las descripciones la frase «never a link to the identification tramitador»; `schema_version` según convención del repo (revisar historial de cambios de esquema/CHANGELOG); CHANGELOG `[Unreleased]` con la nota del cambio de esquema; tests de contrato de `housing census` siguen verdes sin cambiar goldens (el campo es opcional y aún no se emite) · commit: b2dfc1d
- T2 · S1–S4 · escritor `gentle-ai-worker` · **PR de feature**: `internal/source/pmva` extrae el `href` del `field-tramite-enlace` (las cinco fichas del censo; URL publicada por la ficha) y lo lleva en `CensusProcedure`; `internal/app/housing_census.go` lo expone en `HousingCensusHandoff.URL` (`json:"url"`, nullable/omitempty según esquema) y reescribe avisos/ayuda («el programa no lo llama ni lo rellena; ábrelo tú, identifícate con certificado o Cl@ve y sigue»), sin perder la restricción de vivienda (sin elegibilidad, sin datos personales); `internal/cli/housing.go` render de texto/JSON/JSONL con la URL directa; `cmd/alicante/screens.go` pantalla TUI Censo muestra la URL; descripción MCP `housing_census`; tests y goldens actualizados (`housing-census.txt/.json/.jsonl`, `internal/source/pmva/*_test.go`, `internal/app/housing_test.go`, `internal/cli/housing_test.go`, `cmd/alicante/screens_test.go`) — los pines de «la URL no viaja» pasan a fijar que viaja exactamente el href publicado y que el programa no la llama; `docs/feature-map.md`, `docs/sources.md` (SRC-PMVA/SRC-BPM con las URLs PV02/PV14/PV03/PV04/PV05 de las fichas), `testdata/censo/README.md` y CHANGELOG; `tramites show` ya trae la URL directa (no se cambia; comprobar que sigue verde) · commit: (pendiente)
- T3 · S1–S4 · escritor `gentle-ai-worker` + padre · tests, `gofmt`/`go vet`/`staticcheck`, gate completo y `check.log` restaurado, review adversarial con informe en `odd/reviews/VIV-06.md`, PRs a `dev` con CI verde y merge `--rebase` · commit: (pendiente)

## Log

L1 (decisión del dueño, 2026-12-21, verbatim):
> lo suyo es que cuando se pida una solicitud de un trámite así solo le des la url directa a hacer login con el cert o clave y ya el usuario siga por su cuenta. Que esto haga un agente es igual porque vas a tener que preguntarle al usuario los datos y para eso lo hace el usuario directamente

Y después:
> no ejecutes la solicitud eh solo es para orientarte

Eligió la opción «Implementarlo ahora» para aplicar el criterio a `vivienda census`/`tramites`.

L2 (estado hallado en el repo, 2026-12-21): `tramites show` ya entrega la URL directa del tramitador (`online_url` y `handoff.url`, `internal/app/procedures.go:206-222`, goldens `procedures-show.*`). En cambio `vivienda census` la descarta deliberadamente en tres/cuatro niveles: el parser (`internal/source/pmva/parse_census.go:41-43,117-121` y `census_procedures.go:95-98`) lee el `field-tramite-enlace` pero solo valida que sea tramitador con identificación y guarda un flag, sin conservar el `href`; `HousingCensusHandoff` (`internal/app/housing_census.go:76-89`) no tiene URL y sus avisos dicen «no se llama ni se enlaza»; `schemas/housing_census_step.json` tiene `handoff` con `additionalProperties:false` sin `url`; y hay tests de ausencia en `internal/source/pmva/parse_test.go`, `census_procedures_test.go`, `internal/app/housing_test.go:1062-1081` y `internal/cli/housing_test.go:1011-1045`. `AGENTS.md` §5.1 no fija la ausencia; vive en tests, feature-map (`docs/feature-map.md:264`), `testdata/censo/README.md` y la tarea histórica VIV-02.

L3 (decisión técnica del agente, 2026-12-21): el cambio de esquema (`handoff.url` nullable/opcional en `schemas/housing_census_step.json`) se hace en PR aparte (T1) y la extracción/render en otro (T2), según AGENTS §6/P-09. La URL es la que publica cada ficha en `field-tramite-enlace` (las cinco: alta/PV02, renovación/PV14, modificación/PV03, baja-persona/PV04, baja-unidad/PV05); no se inventa ninguna. El programa sigue sin llamar al tramitador ni rellenar la solicitud: solo muestra el enlace directo para que la persona se identifique (certificado o Cl@ve) y siga por su cuenta. `tramites` no se toca. No se añade PV02 al catálogo de `tramitar` (decisión del dueño: las solicitudes así se resuelven con la URL directa, no con un agente pidiendo datos). El recorrido de orientación de PV02 (`bpmpmv.alicante.es`, robots 404, pantallas/formulario observados) se anota sin datos personales y sin presentar la solicitud.

L4 (evidencia observada al cierre de T2, 2026-12-21): el parser `internal/source/pmva` extrae el `href` exacto de `field-tramite-enlace` de las cinco fichas (PV02/PV14/PV03/PV04/PV05; sin hosts ni códigos hardcodeados; perder el enlace sigue siendo `source_changed` código 7); `HousingCensusHandoff.URL` (`json:"url,omitempty"`) viaja por app, texto (`Enlace al tramitador: <url>` + instrucción), JSON/JSONL, TUI (pantalla Censo) y descripción MCP; avisos/ayuda/docs (`feature-map`, `sources` SRC-PMVA, `testdata/censo/README.md`) y CHANGELOG actualizados; `pmva/doc.go` corregido; `tramites show` sin tocar (ya trae la URL directa) y PV02 no entra en el catálogo de `tramitar`. Tests renombrados fijan la URL publicada por paso y que el programa no llama al tramitador (contador de peticiones); goldens `housing-census.txt/.json/.jsonl` regenerados. Review adversarial `jd-judge-a` en una ronda (`odd/reviews/VIV-06.md`, sección T2): sin BLOCKER/HIGH/MEDIUM; JD-A-102 (NIT, timestamps del fixture de renovación) corregido en el padre; JD-A-101 (LOW preexistente: `TestNoCodeOpensTheTramitador` no escanea `pmva`), JD-A-103 (NIT, primer ancla si hubiera dos) y JD-A-104 (NIT, `CensusSheet.TramitadorURL` sin llamador de producción) quedan anotados como residuales. Gate del padre `bash scripts/check.sh > check.log 2>&1` → EXIT=0 (7m53s antes de la corrección del fixture; 7m47s final); `check.log` restaurado con `git checkout dev -- check.log`. Esquema en PR aparte (#130, mergeado). `docs/legal.md` y `docs/ARRANQUE.md` sin tocar.
