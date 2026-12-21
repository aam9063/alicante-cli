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
