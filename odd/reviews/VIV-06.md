# VIV-06 · review (PR de esquema)

PR de esquema de VIV-06: `schemas/housing_census_step.json` añade `handoff.url`
opcional y nullable (`type: ["string","null"]`, `minLength: 1`, no requerido),
con la descripción del enlace directo del tramitador de identificación que
publica la ficha para que la persona se identifique con certificado o Cl@ve y
siga por su cuenta; las descripciones raíz y de `handoff` dejan de decir que
el ítem «nunca lleva el tramitador de identificación» (el programa sigue sin
llamarlo, rellenarlo ni presentar nada). `additionalProperties: false` se
mantiene en raíz y en `handoff`; `required` no cambia. `internal/cli/housing_test.go`
añade `TestHousingCensusSchemaHandoffURL` (acepta string válido, null y
ausente; rechaza booleano, cadena vacía y propiedades desconocidas en raíz y
en `handoff`) con el helper `compileHousingCensusSchema` extraído del test de
contrato existente. `CHANGELOG.md` `[Unreleased]` gana el grupo `### Schema`
con la nota del cambio aditivo y por qué `schema_version` sigue en `"1"`.
Esta entrega es **solo el esquema** (T1): sin cambios de parser, caso de uso,
render ni goldens; la emisión de la URL llega en T2.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda. Gate del padre: `bash scripts/check.sh > check.log
2>&1` → `EXIT=0` (9m 53s).

## Veredicto

**Aprobado. Listo para mergear.** Sin hallazgos. El esquema es correcto para
draft 2020-12 (`minLength` solo aplica a strings; `null` pasa; `""` falla),
mantiene `additionalProperties: false` y la compatibilidad con los ítems ya
emitidos (los goldens no cambian). `schema_version` sigue en `"1"` por ser un
cambio aditivo y opcional, coherente con la convención del repo (vive en el
sobre de `internal/output`, no en el esquema del ítem) y con la nota del
CHANGELOG.

## Hallazgos

Sin hallazgos (BLOCKER/HIGH/MEDIUM/LOW/NIT: ninguno). Verificado:
- Forma de `handoff.url` idéntica a la de `schemas/handoff.json`.
- Descripciones honestas: la URL viaja como dato para la persona; el programa
  no llama, no rellena y no presenta.
- Test de contrato significativo (acepta string/null/ausente, rechaza
  booleano, vacío y propiedades desconocidas en raíz y `handoff`); la
  extracción del helper no debilita el test previo.
- Alcance: solo los tres ficheros declarados + el documento de tarea; sin
  código de feature/parser, sin goldens tocados, sin datos personales.

## Pendiente para T2 (feature)

- Emitir `handoff.url` desde el parser (`internal/source/pmva`), el caso de
  uso y el render (texto/JSON/JSONL/TUI/MCP), y actualizar los pines de
  ausencia (`TestHousingCensusTramitadorNeverTravels`,
  `TestHousingCensusOutputCarriesNoEligibilityAndNoTramitador`,
  `TestParseCensusNeverCarriesTheTramitadorURL`,
  `TestCensusProceduresNeverCarryTheTramitadorURL`) a fijar que viaja
  exactamente el `href` publicado y que el programa no lo llama.
- Regenerar goldens `housing-census.*` y actualizar `docs/feature-map.md`,
  `docs/sources.md`, `testdata/censo/README.md` y `CHANGELOG.md`.

# VIV-06 · review del PR de feature (T2)

Segundo PR de VIV-06 (rama `al/viv06` sobre `dev` con el esquema ya mergeado):
`vivienda census` extrae el `href` exacto que publica cada ficha del censo en
`field-tramite-enlace` (`internal/source/pmva`, sin hosts ni códigos
hardcodeados; perder el enlace sigue siendo `source_changed` código 7), lo
lleva en `HousingCensusHandoff.URL` (`json:"url,omitempty"`), lo renderiza en
texto (`Enlace al tramitador: <url>` + instrucción), JSON/JSONL, la pantalla
TUI del Censo y la descripción MCP `housing_census`; avisos, ayuda, docs,
`testdata/censo/README.md` y CHANGELOG dejan de decir «no se llama ni se
enlaza» y dicen con verdad que el programa no llama, no rellena y no presenta,
y que el enlace es dato para que la persona se identifique con certificado o
Cl@ve y siga por su cuenta. `tramites show` ya traía la URL directa y no se
toca; PV02 no entra en el catálogo de `tramitar`. Tests renombrados fijan que
viaja exactamente la URL publicada por paso y que no se llama al tramitador;
goldens `housing-census.*` regenerados.

Revisor: `jd-judge-a`, una ronda. Gate del padre: `bash scripts/check.sh >
check.log 2>&1` → `EXIT=0` (7m 53s antes de la corrección del fixture; gate
final repetido antes del PR).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM. La
decisión del dueño queda implementada exactamente: la URL viaja literal como
dato en `handoff.url` por parser, app, CLI texto/JSON/JSONL, TUI y MCP, el
programa no llama al tramitador (pinneado con contador de peticiones y modo
de test loopback), perder el enlace sigue siendo código 7, el PR de esquema va
aparte y docs/avisos/CHANGELOG son coherentes y honestos.

## Hallazgos

- **JD-A-101 (LOW, residual preexistente)** — `TestNoCodeOpensTheTramitador`
  escanea `internal/app` e `internal/source/tramites`, pero no
  `internal/source/pmva`, donde el regex de reconocimiento
  `TramitadorExt|useClave` (preexistente en dev, no introducido aquí) vive en
  código no-test. No hay llamada ni impacto; queda anotado como deuda (ampliar
  el escáner a `pmva` permitiendo solo el regex de reconocimiento o añadir un
  equivalente local).
- **JD-A-102 (NIT, corregido)** — El fixture de renovación de
  `cmd/alicante/screens_test.go` había perdido `PublishedAt`/`RetrievedAt`;
  restaurados junto a `TramitadorURL` en el padre. Sin cambio de producción.
- **JD-A-103 (NIT, residual anotado)** — `tramitadorLinkOf` entrega el primer
  ancla del tramitador del campo; las capturas actuales traen una sola. Si el
  portal publicara dos variantes (castellano/valenciano), solo viajaría la
  primera; anotado para el flujo «la web del Ayuntamiento ha cambiado».
- **JD-A-104 (NIT, residual anotado)** — `CensusSheet.TramitadorURL` se extrae
  en `FetchCensus/parseCensus`, camino sin llamador de producción desde
  VIV-01; se conserva por la forma compartida del parser, sin impacto.

## Residuales y verificación

- `pmva/doc.go` puesto al día en el padre (ya no dice que el tramitador no
  viaja en la respuesta).
- Verificado por la review con el binario contra capturas: `housing census`
  (texto, `--json`, `--jsonl`) emite exactamente las URLs PV02/PV14/PV03/PV04/
  PV05 publicadas por las cinco fichas; sin palabras de elegibilidad ni datos
  personales; `schemas/` y `tramitar` sin tocar en este PR.
