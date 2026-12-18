# VIV-02 · review

`housing census`: los cinco trámites del censo, y el recordatorio de
renovación. Rama `al/viv-02-census`. Ola 5B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra `testdata/censo/` servido en
`127.0.0.1` y tiendas aisladas. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** Sin bloqueantes. Lo que se verificó con el binario
y aguanta:

- **Ninguna salida concluye elegibilidad** («cumples», «tienes derecho») en
  texto, `--json`, `--jsonl`, goldens, esquemas ni avisos; y no hay campo, flag
  ni camino que pida o guarde ingresos, unidad de convivencia o situación.
- **La fecha de `--inscription-date` es solo aritmética dentro de la misma
  respuesta**: no entra en la consulta a la fuente (stub que graba queries), ni
  en stderr con `ALICANTE_DEBUG=1` (0 apariciones), ni en un store (handles a
  nil, pinneado), ni en disco (directorios XDG aislados **vacíos** tras las
  corridas). Aparece **una sola vez** en la salida: el eco del recordatorio.
- **El tramitador con Cl@ve** (`bpmpmv…/TramitadorExt.jsp`, `useClave`) no está
  en ninguna salida, golden, esquema ni ayuda, y no se pide nunca: solo se
  leen los cinco paths del portal.
- **Las cinco fichas** se sirven como las publican, y una pérdida de forma es
  `source_changed` (código 7), incluidas la regla de dos años en la renovación
  —que de verdad condiciona el recordatorio— y, tras esta ronda, el enlace de
  identificación.
- **Ningún esquema de `dev` se reescribió**: `git diff dev -- schemas/` vacío
  y el ítem del comando en su propio `schemas/housing_census_step.json`.
- **La fila legal**: firma byte a byte la de antes; las lecturas de las cinco
  fichas anotadas.

Los dos hallazgos medios eran de los que engañan a una persona o a un agente.
Los dos corregidos con su test.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/app/housing_census.go` (aritmética del fin de vigencia) | **El 29 de febrero daba un día de más**: `AddDate(2,0,0)` sobre `2024-02-29` devuelve **2026-03-01**; un periodo de dos años contado desde el 29-02-2024 termina el **2026-02-28** porque ese año no hay 29. Y la ficha avisa de que no renovar supone la baja de oficio: un día de más diría a alguien que todavía está dentro del periodo cuando ya no lo está. | **Corregido**: el fin se calcula como el **aniversario real**, y cuando ese año no existe el día acaba el último día del mes; la línea del recordatorio dice que se ajustó. Test de tabla (`2025-03-14 → 2027-03-14`; `2024-02-29 → 2026-02-28`; `2020-02-29 → 2022-02-28`; y casos de 31 que **no** necesitan tope, para que el test diga cuáles se ajustan). Verificado con el binario: no queda ningún «2026-03-01». |
| JD-A-002 | media | `internal/mcp/tools_ciudad.go` + `server_test.go` | **El handler MCP de `housing_census` no lo ejecutaba ningún test**: solo estaba pinneado por nombre y orden. Si el plumbing de `inscription_date` se rompiera, un agente que pasa la fecha recibiría **un recordatorio solo-regla sin señal de error**. | **Corregido**: `TestHousingCensusAnswersTheFixture` lo llama por stdio contra las cinco capturas, sin y con fecha, y con fecha inválida (sobre de error, no respuesta silenciosa), con la prueba de XDG vacío. |
| JD-A-003 | aviso | `internal/app/housing_census.go` | Una fecha **futura** (2099) se servía como hecho computado sin ninguna nota. | **Corregido**: la aritmética se sirve igual (va sobre la regla publicada) y el render añade «la fecha de alta que pasaste es posterior a hoy: comprueba la fecha». |
| JD-A-004 | aviso | `testdata/` | **Dos capturas divergentes de la misma ficha de alta** (`testdata/vivienda/censo-solicitud-inscripcion.html` de VIV-01 y `testdata/censo/inscripcion.html` de VIV-02), y cada capa leía la suya: si derivaban, las capas discrepaban en silencio. | **Corregido**: se conserva una (`testdata/censo/inscripcion.html`), la otra se borra y todos los tests y servidores de fixtures (pmva, app, cli, mcp) leen el mismo fichero. |
| JD-A-005 | sugerencia | `internal/cli/housing_test.go` | (a) una condición de frase prohibida se apoyaba en la precedencia de `&&`/`||` y era ilegible; (b) la frase del recordatorio **sin** fecha solo se cubría por substring. | **Corregido**: condición reescrita en código llano y la línea sin fecha pinneada exactamente como la escribe el renderer. |
| JD-A-006 | sugerencia | `internal/source/pmva/census_procedures.go` | `IdentificationRequired` se derivaba por regex sobre `field-tramite-enlace` sin que la tabla de forma pinnease que la ficha trae ese enlace: si el portal lo moviera, el bool pasaría a `false` en silencio. | **Corregido**: `WantsIdentification` en la tabla (true en las cinco), con test de que perderlo dentro del campo es `source_changed`. |

## Nota de contrato

El ajuste por aniversario y el aviso de fecha futura viajan en el **texto** del
recordatorio; en `--json` el contrato no gana claves: `validity_until` ya
lleva la fecha corregida (2026-02-28) y los dos hechos van con `json:"-"`
porque `schemas/housing_census_step.json` estaba fuera de las superficies de
la ronda. Un agente que lea el JSON obtiene la fecha correcta; el matiz de que
se ajustó está en el texto. Queda anotado por si se quiere en el contrato.

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde; `go test ./internal/model/` verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0**.
- Con el binario y tiendas aisladas, contra `testdata/censo/` en 127.0.0.1:
  `housing census` (los cinco bloques en orden de ciclo de vida),
  `--inscription-date 2025-03-14` → 2027-03-14, `--inscription-date 2024-02-29`
  → **2026-02-28** con la cláusula de ajuste, `--inscription-date 2099-01-01`
  → con la cláusula de fecha futura, `--json`, `--jsonl`, fecha inválida y flag
  desconocido → código 2, `--offline` en frío → código 6. Directorios XDG
  **sin ficheros** tras las corridas.
- `git diff dev -- schemas/`: vacío. `git diff docs/legal.md`: la celda de Firma
  de todas las filas SRC es byte a byte la de `dev`; SRC-PMVA anota las cinco
  lecturas del 2026-12-14.
