# VIV-03 · `housing promotions`: la lista curada de promociones, cada estado con su evidencia

Ola 5B (vivienda). Comando `housing promotions` (atajo `vivienda promociones`).
Fuente SRC-PROMO: las noticias del portal que sostienen el estado de cada
promoción. Rama `al/viv-03-promos`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `housing promotions [--status] [--neighbourhood] [--regime]` | `vivienda promociones` | Promociones públicas y protegidas en Alicante con su estado y la evidencia de cada estado (fuente y fecha) |

**S2 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim):**

> | SRC-PROMO | Promociones de vivienda pública y protegida en Alicante | Estado de cada promoción: El Portón (15 de alquiler joven, entregadas en 2026), San Gabriel (14 de alquiler joven, en obras), calle Ceuta en San Blas (32 VPP adjudicadas en septiembre de 2026, 6 para el Patronato), solares cedidos al Plan Vive (más d… | Sin publicar una ficha por promoción: los estados salen de noticias y del cruce con PLACSP y boletines | **[V]** noticias; sin listado consolidado |

**S3 — `AGENTS.md` §5.1, restricción dura de vivienda (verbatim):**

> | `housing` no acepta ni guarda ingresos, unidad de convivencia ni situación de la persona; ninguna salida dice "cumples" o "tienes derecho"; cada estado de promoción lleva `status_date` y al menos una evidencia con URL | `internal/app/housing_test.go` + golden |

**S4 — `docs/ARRANQUE.md` §5, reglas que mandan sobre vivienda (verbatim):**

> - Vivienda: lista requisitos con su cita, pero nunca concluyas si alguien cumple o tiene derecho; eso lo decide el Patronato o la Generalitat. Da siempre la fecha del estado de una promoción y su fuente. No pidas ingresos ni datos de la unidad de convivencia.

**S5 — `AGENTS.md` §5.1, restricciones duras generales (verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` |

> | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S6 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S7 — el límite del dueño (verbatim):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S8 — decisión del dueño sobre las promociones (verbatim, respuesta del
2026-12-14 a la pregunta de SPIKE-14):**

> Lista curada + vigilancia de noticias

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Capturas en origen de las cinco noticias que sostienen los estados y su ficha | S2, S7 | `testdata/promociones/` |
| T2 | `internal/source/promociones`: la lista **curada** embebida (slug, nombre, barrio, régimen, estado, `status_date`, URL de la evidencia) y el parser de una noticia (fecha del texto y del meta, cuerpo) | S2, S3, S8 | `internal/source/promociones/` |
| T3 | `internal/app`: caso de uso `HousingPromotions` con `--status`, `--neighbourhood`, `--regime`, y la comprobación de que **cada estado lleva fecha y URL** | S1, S3, S4 | `internal/app/housing_promotions.go` |
| T4 | `internal/cli`: subcomando `housing promotions`, render, `--json`, `--jsonl`, esquema y goldens | S1, S5 | `internal/cli/housing.go` |
| T5 | Herramienta MCP de solo lectura y Feature Map | S5 | `internal/mcp/`, `docs/feature-map.md` |
| T6 | Lecturas en origen anotadas en la fila SRC-PROMO (sin tocar la firma) | S6, S7 | `docs/legal.md` |

## Log

**L1 · el dueño abrió la ola (verbatim):**

> sigue com vivienda que ahora no puedo hacer lo del toke

**L2 · SPIKE-14 (2026-12-14).** El Ayuntamiento **no publica ficha ni campo de
estado por promoción**: los estados viven en noticias dispersas, con la fecha
dentro de la prosa («Alicante, 31 de marzo de 2026.») y la de máquina en
`article:published_time`. Hay que decidir cómo servir `housing promotions`; la
decisión (S8) es **lista curada + vigilancia de noticias**.

**L3 · la lista curada vive en el repo y cada estado se sostiene en una
captura.** Las cinco noticias capturadas son la evidencia:

- El Portón (casco antiguo): 15 viviendas de alquiler joven terminadas
  (2025-12-15) y las primeras 10 **entregadas** (2026-04-01).
- San Gabriel: 14 viviendas jóvenes **en obras** (2026-01-12).
- Calle Ceuta (San Blas): 32 viviendas sociales **a concurso** (2025-03-13).
- Plan Vive en Rabasa: alquiler asequible **en obras** (2025-04-04).

**L4 · la regla dura manda sobre la forma.** Cada estado lleva su
`status_date` y **al menos una evidencia con URL**; si un día la lista curada
tuviera una promoción sin evidencia, el test falla en vez de servirse.

**L5 · dos fechas, sin corregir una con la otra.** La fecha que la noticia
escribe en el texto y la de `article:published_time` se sirven tal cual; cuando
no coinciden, se dicen las dos.

**L6 · la vigilancia de noticias llega con VIV-05** (`housing-promo`): esta
tarea deja la lista y el parser de noticias listos para que aquella los use.

**L7 · implementación (VIV-03).** El esquema `schemas/housing_promotion.json`
ya existía en dev (MODEL-01, la entidad de §4 que `internal/model` valida): no
se reescribió; el ítem del comando lleva su archivo propio
`schemas/housing_promotion_item.json`. La fila SRC-PROMO de `docs/legal.md`
pasó su celda Paquete a `internal/source/promociones/` con las lecturas en
origen del 2026-12-14 anotadas (sin tocar la firma), y el recuento de fuentes
«por decidir» bajó de 16 a 15.

**L8 · ronda de corrección tras la review (JD-A-001…JD-A-009).**

- **JD-A-001 + JD-A-004 — El Portón es UNA promoción con DOS evidencias.**
  Hasta esta ronda la lista llevaba dos entradas (porton-fin «entregada ·
  2025-12-15» y porton-entrega «entregada · 2026-04-01») y la primera
  estiraba el estado: su captura no dice entregada, dice que las obras
  terminan y que empieza el proceso de selección, con las llaves previstas
  para febrero. Decisión: **una entrada** para El Portón (casco antiguo) con
  **dos evidencias en orden de publicación** — la anterior (obras terminadas,
  su frase y sus fechas publicadas: meta 2025-12-15, texto 2025-12-13) queda
  como historia y el render lo dice («evidencia anterior: el estado servido
  es el de la última evidencia»); el estado y el `status_date` servidos son
  los de la **última** evidencia (entregada · 2026-04-01). Quedan 4 entradas,
  una por promoción física, que es lo que promete el doc comment del tipo. La
  regla dura sigue en pie para cada entrada. El comentario de `list.go` y el
  «cómo añadir» cambian: un estado nuevo de una promoción conocida es una
  evidencia nueva en su entrada, nunca una entrada nueva.
- **JD-A-002 — las dos fechas de cada pieza llegan a la persona.** Cada
  evidencia servida lleva la fecha del meta (`article:published_time`) Y la
  que la pieza escribe en su texto (el dateline, L5); cuando difieren, el
  render muestra las dos y dice cuál es cuál («meta AAAA-MM-DD, texto
  AAAA-MM-DD») y `--json`/`--jsonl` llevan el campo nuevo `dateline` por
  evidencia (`schemas/housing_promotion_item.json`, nuevo en esta rama, se
  amplió). Los tres goldens actualizados. El caso `&nbsp;` del parser sigue
  en pie: el dateline se lee sobre la línea plegada y el plegado ya colapsa
  el espacio duro.
- **JD-A-003 — la puerta del vocabulario ya encaja con el matcher.** «entregada
  hoy» antes contestaba 0 ítems con exit 0: la puerta aceptaba contención en
  las dos direcciones y el matcher solo en una. La puerta (`
  housingPromotionAnyFolded`) ahora aplica la misma dirección que el matcher
  (el token publicado lleva a la consulta) y un estado que no es uno de los
  publicados contesta exit 2 nombrando el vocabulario publicado.
- **JD-A-005 — los bytes de la ficha de captura.** La columna Bytes del README
  no medía los ficheros confirmados: se recalculó sobre lo confirmado (con el
  comentario de captura inyectado y el anonimizado) y se dice en una línea qué
  mide la columna.
- **JD-A-006 — calle Ceuta: el inventario registra un estado posterior sin
  captura.** ARRANQUE §2 dice «32 VPP adjudicadas en septiembre de 2026, 6
  para el Patronato», pero ninguna captura lo respalda: el comando sigue
  sirviendo `licitacion · 2025-03-13`. Se añadió la trampa al Feature Map y a
  este log, y `meta.notice` dice en una frase que la lista solo sirve lo que
  una captura respalda — sin estado ni fecha que la captura no publique.
- **JD-A-007 — el pin de la regla dura en el fichero que AGENTS nombra.**
  `internal/app/housing_test.go` lleva ahora su propio pin (TestHousingPromotions
  CuratedDataCarriesDateAndEvidenceURL: recorre los datos curados y exige
  `status_date` y al menos una evidencia con URL por entrada), y el comentario
  de `list.go` nombra los tres ficheros que pinnean la regla (`
  internal/app/housing_promotions_test.go`, `internal/app/housing_test.go` e
  `internal/source/promociones/list_test.go`).
- **JD-A-008 — flags silenciosamente no-op.** `housing promotions` rechaza
  `--refresh` y `--offline` con exit 2 explicando por qué (la lista es datos
  del repositorio, sin red y sin caché), como ya rechazaba `--grep`/`--limit`.
- **JD-A-009 — el chequeo contra capturas mira todas las evidencias.**
  TestCuratedStatusMatchesTheCapture recorre ahora cada evidencia de cada
  entrada (antes solo Evidence[0]): fecha del meta, dateline del texto y frase
  verbatim contra la captura de cada evidencia.

Verificación de la ronda (resumen): el RED observado fue 1) los tests nuevos
compilación-fallida por el campo `Dateline` inexistente (unificación y dos
fechas, en internal/source/promociones, internal/app e internal/cli), y 2) el
binario de antes respondiendo `--status "entregada hoy"` con «0 promociones» y
exit 0. Tras implementar: verde en internal/source/promociones,
internal/app, internal/cli (goldens regenerados) e internal/mcp.
