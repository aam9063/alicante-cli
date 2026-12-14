# VIV-01 · `housing programs` y `housing requirements`: programas y requisitos citados

Ola 5B (vivienda). Comandos `housing programs` (atajo `vivienda programas`) y
`housing requirements PROGRAMA` (atajo `vivienda requisitos`). Fuente SRC-PMVA:
el Patronato Municipal de la Vivienda (ficha de trámite del censo, página de
programas municipales de arrendamiento y las bases generales en PDF). Rama
`al/viv-01-programs`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, filas de los comandos (verbatim):**

> | `housing programs` | `vivienda programas` | Programas del Patronato y de la Generalitat con requisitos citados de sus bases y cómo apuntarse (handoff) |

> | `housing requirements PROGRAMA` | `vivienda requisitos` | Lista de requisitos de un programa, artículo por artículo de sus bases. No decide si alguien cumple |

**S2 — `docs/ARRANQUE.md` §5, regla que manda sobre este comando (verbatim):**

> - Vivienda: lista requisitos con su cita, pero nunca concluyas si alguien cumple o tiene derecho; eso lo decide el Patronato o la Generalitat. Da siempre la fecha del estado de una promoción y su fuente. No pidas ingresos ni datos de la unidad de convivencia.

**S3 — `AGENTS.md` §5.1, restricción dura de vivienda (verbatim):**

> | `housing` no acepta ni guarda ingresos, unidad de convivencia ni situación de la persona; ninguna salida dice "cumples" o "tienes derecho"; cada estado de promoción lleva `status_date` y al menos una evidencia con URL | `internal/app/housing_test.go` + golden |

**S4 — `docs/ARRANQUE.md` §14, riesgo (verbatim):**

> | `requirements` se lee como "cumples" o "no cumples" | Solo lista requisitos con su cita; la skill prohíbe concluir elegibilidad y remite al Patronato (965 206 329 / 965 206 364) |

**S5 — `docs/ARRANQUE.md` §15, fila del backlog (verbatim):**

> | VIV-01 | `housing programs` y `housing requirements` (requisitos citados de las bases; sin decidir elegibilidad) |

**S6 — `AGENTS.md` §5.1, restricciones duras generales que el PR tiene que dejar
en verde (verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |

> | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S7 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S8 — el límite del dueño (verbatim de su mensaje de la ola):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S9 — el dueño eligió esta ola (verbatim):**

> sigue com vivienda que ahora no puedo hacer lo del toke

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Capturas en origen y su ficha (`docs/spikes/SPIKE-14-vivienda.md` ya está) | S8 | `testdata/vivienda/` |
| T2 | `internal/source/pmva`: parser de la página de programas, de la ficha de trámite del censo y de las bases en PDF (con `internal/pdftext`, sin `pdftotext`) | S1, S6 | `internal/source/pmva/` |
| T3 | `internal/app`: casos de uso `HousingPrograms` y `HousingRequirements` — requisitos citados cláusula por cláusula, sin concluir elegibilidad | S1, S2, S3 | `internal/app/housing.go` |
| T4 | `internal/cli`: los dos subcomandos de `housing`, renders, `--json`, `--jsonl`, esquema y goldens | S1, S6 | `internal/cli/housing.go` |
| T5 | Herramienta MCP de solo lectura y Feature Map | S6 | `internal/mcp/`, `docs/feature-map.md` |
| T6 | Lecturas en origen anotadas en la fila SRC-PMVA (sin tocar la firma) | S7, S8 | `docs/legal.md` |

## Log

**L1 · el dueño abrió la ola (verbatim):**

> sigue com vivienda que ahora no puedo hacer lo del toke

**L2 · SPIKE-14 (lectura en origen del 2026-12-14).** Ver
`docs/spikes/SPIKE-14-vivienda.md`: la ficha de trámite del censo
(`node-type-tramites`, 85 438 B), las **bases generales** en PDF (475 121 B, 70
páginas, **con capa de texto**) y la página de programas municipales de
arrendamiento (96 353 B, `node-type-contenidos`).

**L3 · los requisitos viven en las cláusulas del PDF.** Las bases traen los
requisitos numerados (8ª y 9ª inscripción previa en el Registro de Demanda y
empadronamiento, 12ª necesidad de vivienda, 13ª límite IPREM), la variación de
datos (19ª), la vigencia de dos años (20ª) y los tres programas (7ª). Se citan
**con su cláusula**; no se resumen en una lista de la compra ni se concluye
nada.

**L4 · lo que la fuente no publica.** No hay estado de expediente, ni baremo
en HTML, ni viviendas libres, ni resultados de adjudicación: el comando lo dice
en `meta.notice` y remite al Patronato.

**L5 · nunca elegibilidad ni datos personales (S2, S3, S4).** Ninguna salida
dice «cumples» ni «tienes derecho»; el comando no pide ni guarda ingresos,
unidad de convivencia ni situación de la persona; y el test de vivienda
(`internal/app/housing_test.go`) lo pinnea, igual que el golden.

**L6 · decisiones de implementación (Ola 5B).** (1) La salida cita por
**grupos**: cada grupo lleva `{origin, citation, url}` (el apartado de la
página para la prosa, el número de cláusula para el PDF) y sus líneas
verbatim; `schemas/housing_program.json` quedó en `oneOf` (forma servida de
VIV-01 + entidad genérica de `internal/model`, que no se toca en esta ola) y
nace `schemas/housing_requirement.json`. (2) La ficha del censo se parsea y
el cliente la sirve (`FetchCensus`), pero su caso de uso llega con VIV-02:
hoy solo alimenta los tests y el handoff de `programs` sale de la página.
(3) El PDF de las bases lleva el sello PortaFirmas en las 70 páginas: el
limpiador de `internal/source/pmva` quita ese bloque con la forma exacta de
la captura y nada más; un sello distinto es `source_changed` (código 7).
(4) Los identificadores de programa derivan del nombre publicado plegado
(`programa-municipal-de-emancipacion-para-jovenes-casco-antiguo`), y
`housing requirements PROGRAMA` acepta nombre o identificador, con el
emparejado por pliegue: 0 coincidencias → `not_found` (código 4) con los
programas publicados; varias → error de uso con las candidatas.

**L7 · el motor Go no decodifica el cuerpo del PDF de las bases.** La capa
de texto del PDF de las bases la decodifica `pdftotext`; el motor puro Go
de `internal/pdftext` solo lee el sello PortaFirmas (los tipos de letra del
cuerpo no los decodifica). En una máquina sin `pdftotext`, `parseBases`
responde con el error tipado de «no se ha podido leer en esta máquina»
(`upstream_unavailable`, código 5, con el enlace al original) cuando el
motor es el de reserva Go, y `source_changed` (7) cuando el motor externo
leyó y las cláusulas ya no salen: nunca una lista más corta ni un falso
cambio de web. Los tests de la captura son conscientes del motor, como los
del corpus de `internal/pdftext` (S8: un test con PDF pasa sin
`pdftotext`); los goldens de `internal/cli` no dependen del motor.

**L8 · correcciones del dueño tras verificar la rama con el binario.**
(1) Degrade honesto cuando el PDF de las bases no se puede leer en esta
máquina (la corrección importante): sin `pdftotext`,
`housing requirements` entero fallaba con el error tipado de «no se ha
podido leer en esta máquina» (código 5) aunque la página de programas sí
se había leído. La respuesta se compone ahora con lo que se pudo leer:
cuando el motor disponible no puede decodificar el texto del PDF de las
bases, se sirven los requisitos que la página publica (con su cita de
apartado) y `meta.notice` dice en español, para la persona, que las
cláusulas de las bases generales no se han podido leer en esta máquina
porque el motor de extracción propio no puede decodificar el texto de ese
PDF, con el enlace al PDF publicado y que con la herramienta pdftotext
instalada aparecen las citas de las cláusulas; el aviso dice cuántas
citas lleva la respuesta (las de la página) y que de las bases no se cita
ninguna y no se inventa ninguna (P-04: nada inventado y nada callado).
La procedencia del ítem degradado es la página, el único documento que
sirve. El comando falla con el error tipado solo cuando no hay nada
legible (página también perdida → `source_changed`, 7); cuando el PDF sí
se lee y sus cláusulas ya no salen, sigue `source_changed` (7); y cuando
se lee, las cláusulas se citan como hoy. Tres casos en tests (PDF leído;
PDF ilegible en esta máquina; página perdida) y aviso pinneado.
(2) `schemas/housing_program.json` es la entidad de §4 que ya estaba en
`dev` — la valida `internal/model` y la sirve `alicante schema
housing_program` —: restaurada byte a byte desde `dev`, y la forma
servida de `housing programs` tiene su propio fichero
`schemas/housing_program_cited.json` (con su `$id` y su título, la rama
servida movida verbatim sin el envoltorio `oneOf`), el patrón de DIA-04:
un contrato publicado que consumen otros no se reescribe para encajar a
un consumidor nuevo. El test del CLI valida contra el fichero nuevo y el
Feature Map dice qué fichero es cuál y que el contrato de la entidad no
se tocó. (3) `scripts/check_pdf_engine.sh` añade
`./internal/source/pmva/` a su lista `pdfPackages`, para que la puerta
reproduzca siempre el comportamiento consciente del motor del lector
nuevo; el resto del script no se toca.
