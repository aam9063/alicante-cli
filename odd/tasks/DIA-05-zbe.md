# DIA-05 · `zbe`: la ordenanza y la FAQ, citadas, y el alta como handoff

Ola 6B (vida diaria). Comando `zbe`. Fuente SRC-ZBE: la ordenanza está en
SRC-NORMA (PDF del Boletín, `testdata/normativa/pdf/zbe.pdf`) y las preguntas
frecuentes las publica el portal como página HTML. Rama `al/dia-05-zbe`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `zbe [--label 0\|ECO\|C\|B\|none] [--resident]` | `zbe` | Qué dice la ordenanza de la ZBE para tu caso, citando el artículo; alta en la plataforma (handoff). No interpreta: cita |

**S2 — `docs/ARRANQUE.md` §5, reglas (verbatim):**

> - ZBE: cita el artículo de la ordenanza; no digas "puedes entrar" o "no puedes".

**S3 — `docs/ARRANQUE.md` §14, riesgos (verbatim):**

> | La ordenanza ZBE se lee como permiso | `zbe` cita artículo y BOP, no dice "puedes entrar"; enlaza la plataforma oficial |

**S4 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim):**

> | SRC-ZBE | Zona de Bajas Emisiones | Ordenanza (Pleno de 30-12-2024, BOP nº 5 de 9-1-2025), anillos, restricciones permanentes solo en el Anillo I (Casco Antiguo), preguntas frecuentes, alta en la plataforma de control | Ordenanza en SRC-NORMA + FAQ HTML | **[V]** |

**S5 — `docs/ARRANQUE.md` §15, fila del backlog (verbatim):**

> | DIA-05 | `zbe` (artículos de la ordenanza + FAQ + handoff a la plataforma) |

**S6 — `AGENTS.md` §5.1, restricciones duras que tocan a este comando
(verbatim, las cuatro que el PR tiene que dejar en verde):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S7 — `docs/AGENTS.md` §5.1, firma legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S8 — el límite que puso el dueño en la ola (verbatim del mensaje que abrió
la ola):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta

## Tasks

| T | Qué | Specs | Ruta | Commit |
|---|---|---|---|---|
| T1 | Captura en origen de la FAQ y anonimizado de la fixture, con su ficha | S4, S8 | `testdata/zbe/` | 1 |
| T2 | `internal/source/zbe`: cliente + parser de la FAQ (número, pregunta, respuesta, enlaces) y su test contra la captura | S4, S6 | `internal/source/zbe/` | 1 |
| T3 | `internal/app`: caso de uso `Zbe` — ordenanza desde el índice local de SRC-NORMA, FAQ desde SRC-ZBE, selección por `--label`/`--resident`, handoff del alta y `meta.notice` | S1, S3, S5 | `internal/app/zbe.go` | 1 |
| T4 | `internal/cli`: cuerpo del comando, render legible, `--json`, `--jsonl`, esquema y goldens | S1, S2, S6 | `internal/cli/zbe.go`, `schemas/zbe.json` | 1 |
| T5 | Herramienta MCP de solo lectura y Feature Map | S6 | `internal/mcp/`, `docs/feature-map.md` | 1 |
| T6 | Lecturas en origen anotadas en la fila SRC-ZBE (sin tocar la firma) | S7, S8 | `docs/legal.md` | 1 |

## Log

**L1 · el dueño abrió la ola (verbatim):**

> 2) Ola 6B, en este orden: DIA-05 ZBE (la ordenanza ya está en normativa; falta la FAQ), DIA-02 equipamientos, DIA-03 callejero, DIA-04 cortes de agua, DIA-06 grúa y objetos perdidos. Cada una: captura en origen primero (una petición por recurso) y, si la forma no está, SPIKE antes de escribir el parser.

**L2 · decisión de fuente.** La ordenanza no se vuelve a capturar: ya está en
SRC-NORMA (`testdata/normativa/pdf/zbe.pdf`, 28 páginas, 17 artículos, calidad
`ok`). Lo que faltaba era la FAQ, que es lo que captura T1.

**L3 · lectura en origen del 2026-12-13 (P-12).** Una petición a
`https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante`
(HTTP 200, 75 347 bytes, Drupal 10, `og:updated_time` 2026-07-27) y una a
`https://www.alicante.es/robots.txt` (`User-agent: *`, `Crawl-delay: 10`, sin
`Disallow` sobre `/es/contenidos/`). La captura guarda la página **completa**,
como la de `testdata/eco/`.

**L4 · anonimizado de la captura.** `scripts/scan_pii.sh` es el juez y pasa
limpio: el correo de la oficina de la ZBE y los tres teléfonos institucionales
que publica la página van como `[[CORREO_OCULTO]]` y `[[TELEFONO_OCULTO]]`.
No se toca nada más: el resto son bytes del servidor.

**L5 · la forma de la FAQ.** El cuerpo vive en
`div.field-name-body > div.field-items > div.field-item[property="content:encoded"]`,
un `<p>` por párrafo. La pregunta es el `<p>` cuyo contenido es **solo**
`<strong>` y empieza por `N.`; los párrafos siguientes son su respuesta y dos
enlaces publicados (`nuevo-alicante-zona-bajas-emisiones-alicante` en la 2 y
un `mailto:` en la 11).

**L6 · qué NO decide el comando.** La página dice, en prosa suya, que todos los
vehículos podrán circular; eso se sirve **como cita de la fuente**, con su
número de pregunta, y el render lleva la línea de que este programa no decide
si alguien puede entrar (S2, S3). La selección de `--label` y `--resident` es
literal: los pasajes que mencionan ese distintivo o esa condición, no un
veredicto.
