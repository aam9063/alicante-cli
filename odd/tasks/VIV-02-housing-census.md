# VIV-02 · `housing census`: los cinco trámites del censo, y el recordatorio de renovación

Ola 5B (vivienda). Comando `housing census` (atajo `vivienda censo`). Fuente
SRC-PMVA: las cinco fichas de trámite del censo de demandantes del Patronato.
Rama `al/viv-02-census`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `housing census` | `vivienda censo` | Cómo inscribirse, renovar, modificar datos o darse de baja (handoff, y candidato a `tramitar`), con el recordatorio de renovación |

**S2 — `docs/ARRANQUE.md` §5, reglas que mandan sobre vivienda (verbatim):**

> - Vivienda: lista requisitos con su cita, pero nunca concluyas si alguien cumple o tiene derecho; eso lo decide el Patronato o la Generalitat. Da siempre la fecha del estado de una promoción y su fuente. No pidas ingresos ni datos de la unidad de convivencia.

**S3 — `AGENTS.md` §5.1, restricción dura de vivienda (verbatim):**

> | `housing` no acepta ni guarda ingresos, unidad de convivencia ni situación de la persona; ninguna salida dice "cumples" o "tienes derecho"; cada estado de promoción lleva `status_date` y al menos una evidencia con URL | `internal/app/housing_test.go` + golden |

**S4 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim, extracto):**

> | SRC-PMVA | Patronato Municipal de la Vivienda (organismo autónomo; Plaza Santísima Faz, 5) | Censo de demandantes de vivienda pública en arrendamiento: requisitos (inscripción previa en el Registro de Demanda de Vivienda de la Comunitat Valenciana, empadronamiento...), alta por declaración responsable, vigencia de dos…

**S5 — `AGENTS.md` §5.1, restricciones duras generales que el PR tiene que
dejar en verde (verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` |

> | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S6 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S7 — el límite del dueño (verbatim):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S8 — el dueño eligió esta ola (verbatim):**

> sigue com vivienda que ahora no puedo hacer lo del toke

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Capturas en origen de las cinco fichas y su ficha de captura | S4, S7 | `testdata/censo/` |
| T2 | `internal/source/censo` (o el paquete de vivienda): parser de las cinco fichas — objeto, observaciones, documentación, modelos y presentación — con `source_changed` si falta lo servido | S1, S5 | `internal/source/pmva/` o nuevo |
| T3 | `internal/app`: caso de uso `HousingCensus` — los cinco procedimientos, el handoff y el recordatorio de renovación | S1, S2, S3 | `internal/app/housing_census.go` |
| T4 | `internal/cli`: subcomando `housing census`, render, `--json`, `--jsonl`, esquema y goldens | S1, S5 | `internal/cli/housing.go` |
| T5 | Herramienta MCP de solo lectura y Feature Map | S5 | `internal/mcp/`, `docs/feature-map.md` |
| T6 | Lecturas en origen anotadas en la fila SRC-PMVA (sin tocar la firma) | S6, S7 | `docs/legal.md` |

## Log

**L1 · el dueño abrió la ola (verbatim):**

> sigue com vivienda que ahora no puedo hacer lo del toke

**L2 · captura en origen del 2026-12-14.** Las **cinco** fichas de trámite del
censo (`node-type-tramites`): inscripción (ya capturada en VIV-01), **renovación**,
modificación de datos, baja de la persona y baja de toda la unidad convivencial.
Dos URL construidas por patrón dieron **403 con cuerpo «Página no encontrada»**
(es así como el portal sirve un nodo que no existe: no fue un bloqueo); los
slug reales estaban en el listado de la Concejalía de Vivienda, que además
mostró la **renovación**, que el inventario no nombraba.

**L3 · la renovación está publicada.** La ficha lo dice: «Las inscripciones
mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de
alta. La renovación deberá solicitarse dentro del periodo de vigencia.» El
recordatorio es aritmética sobre esa regla publicada: si la persona da la fecha
de alta, el comando dice hasta cuándo llega la vigencia y que la renovación se
pide dentro de ese periodo — sin guardar la fecha y sin concluir nada más.

**L4 · nada de identificación (S1, S3).** Las fichas enlazan un tramitador con
Cl@ve en `bpmpmv.alicante.es`: el comando **no** lo llama ni lo presenta como
parte del CLI. Inscribirse, renovar, modificar o darse de baja es un handoff con
los canales publicados (modelos, documentación y dónde se presenta).

**L5 · ni datos personales ni elegibilidad.** La fecha de alta que la persona
pase por argumento **no se guarda** en ningún sitio, y ninguna salida dice
«cumples» ni «tienes derecho»: `internal/app/housing_test.go` lo pinnea, igual
que en VIV-01.

**L6 · decisiones de implementación (2026-12-14).** El contrato de forma de
las cinco fichas se fija por ficha en la tabla del parser (`censusProcedureDefs`):
pérdida es `source_changed`, ficha nueva es tolerada. La renovación y la
modificación no publican bases ni toda la documentación: esa es su forma, no
un error. El recordatorio de renovación viaja como campo `renewal_reminder`
del ítem `renovacion` (esquema `housing_census_step.json`, archivo nuevo: en
dev no había ningún `housing_census*.json` que reescribir), con la regla
publicada verbatim y las fechas solo cuando la persona pasa
`--inscription-date`; el `published_at` del meta es el de la ficha de alta,
ancla de la respuesta.

**L7 · ronda de corrección del review (JD-A, 2026-12-14).** Seis hallazgos,
corregidos con su test donde hay código.
**JD-A-001 — regla del 29 de febrero (media).** El fin del bienio nunca cae
después del aniversario de la alta: con `AddDate(2,0,0)` una alta el
2024-02-29 normalizaba a 2026-03-01; ahora, si el año del fin no tiene ese
día (29-02), el periodo acaba el último día de ese mes (2024-02-29 →
2026-02-28) y el render lo dice con una cláusula corta cuando tuvo que
ajustar («El aniversario de la alta no existe en el año en que los dos años
terminan: la vigencia acaba el último día de ese mes.»). Tabla de casos en
`internal/app/housing_test.go`
(TestHousingCensusReminderEndsOnTheRealAnniversary), punta a punta en
`internal/cli/housing_test.go`
(TestHousingCensusReminderLeapDayAndFutureEndToEnd): solo el 29-F bisiesto
necesita el ajuste — ningún día 31 de un mes de 31 cae en un mes de 30 dos
años completos después (2024-08-31 → 2026-08-31 y 2025-01-31 → 2027-01-31
pinneados sin ajuste). Los campos `Adjusted` y `Future` viajan con
`json:"-"`: el contrato JSON no cambia (el `validity_until` ya lleva la
fecha ajustada) y `schemas/housing_census_step.json` no se toca.
**JD-A-002 — el handler MCP se ejecuta en un test (media).**
`TestHousingCensusAnswersTheFixture` en `internal/mcp/server_test.go` llama
`housing_census` por stdio contra las cinco fichas de `testdata/censo`: sin
fecha (recordatorio solo-regla, cinco pasos), con fecha (2025-03-14 →
2027-03-14) y con fecha inválida (sobre de error usage/2, nunca un
recordatorio silencioso); los XDG aislados de la ejecución quedan sin
ningún fichero.
**JD-A-003 — fecha futura (aviso).** Una fecha posterior a hoy se sirve
igual — la aritmética va sobre la regla publicada — y el render añade
«La fecha de alta que pasaste es posterior a hoy: la aritmética se sirve
igual (va sobre la regla publicada), pero comprueba la fecha.» Probado con
2099-01-01 (TestHousingCensusReminderSaysWhenTheDateIsFuture en app y el
test punta a punta del CLI).
**JD-A-004 — captura duplicada (aviso).** La ficha de alta vivía dos veces:
`testdata/vivienda/censo-solicitud-inscripcion.html` (VIV-01) y
`testdata/censo/inscripcion.html` (VIV-02), misma página con distinto bytes
(comentario de captura y scrub). Se unificó: queda `testdata/censo/
inscripcion.html` (la de VIV-02, con el comentario de procedencia), se
borró la copia de `testdata/vivienda/` y todos los tests y servidores de
fixtures (pmva, app, cli, mcp) leen un solo fichero; la feature map lo
documenta. El documento de VIV-01 no se reescribe (es historia).
**JD-A-005 — dos nits de test (sugerencia).** La condición de frases
prohibidas de TestHousingCensusOutputCarriesNoEligibilityAndNoTramitador se
reescribió en código plano (crudo y case-insensitive, sin mezclar &&/||
con precedencia); y la línea del recordatorio sin fecha queda pinneada
exacta como la escribe el renderer en
TestHousingCensusServesTheFiveProceduresOnBothPaths (los goldens llevan
siempre el recordatorio con fecha).
**JD-A-006 — el enlace de identificación es requisito de forma
(sugerencia).** La tabla de forma por ficha lleva `WantsIdentification`
(true en las cinco): perder el tramitador de `field-tramite-enlace` sin
perder el campo es `source_changed` (caso nuevo en TestCensusProceduresChanged
y aserto flag-vs-def en TestCensusProcedureTableMatchesTheCaptures).
