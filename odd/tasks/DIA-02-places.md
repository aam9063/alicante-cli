# DIA-02 · `places`: equipamientos con horario, y el inventario por `sync`

Ola 6B (vida diaria). Comando `places` (atajo `equipamientos`), con su
`places sync` y su índice local. Fuente SRC-EQUIP: fichas de equipamiento del
portal (`node-type-equipamientos`). Rama `al/dia-02-places`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `places [--kind] [--open-now] [--grep]` / `places show ID` | `equipamientos` | Bibliotecas, centros sociales, mercados, oficinas, polideportivos, museos: dirección, teléfono, horario y si está abierto ahora |

**S2 — `docs/ARRANQUE.md` §15, fila del backlog (verbatim):**

> | DIA-02 | `places` (equipamientos con horario y "abierto ahora", excepciones por festivo y verano) |

**S3 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim):**

> | SRC-EQUIP | Equipamientos y directorio municipal `www.alicante.es/es/equipamientos/...` y `/es/directorio/...` | Bibliotecas (red municipal), centros sociales y comunitarios, mercados, cementerio, museos, oficinas (OAC, SAIC, Oficina de Información Urbanística), con dirección, teléfono, horario y enlace a la Guía Urbana | HTML Drupal | **[V]** existen; estructura en SPIKE-13 |

**S4 — `docs/ARRANQUE.md` §5, reglas que tocan a este comando (verbatim):**

> - La salida legible es la de por defecto y `--json` es el contrato.
> - Nada de datos personales. Lo que la fuente no publica va en `meta.notice`.

**S5 — `docs/ARRANQUE.md` §7.2, caché (verbatim):**

> | Ecopuntos, equipamientos, cortes de agua | 24 h, 24 h y 6 h |

**S6 — `AGENTS.md` §5.1, restricciones duras que el PR tiene que dejar en verde
(verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S7 — `AGENTS.md` §5.1, firma legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S8 — el límite del dueño (verbatim de su mensaje de la ola):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S9 — decisión del dueño sobre el inventario (verbatim, respuesta del
2026-12-13 a la pregunta de alcance):**

> `places sync` con índice local (patrón `regs sync`)

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Captura en origen de una ficha y anonimizado, con su ficha de captura | S3, S8 | `testdata/equip/` |
| T2 | `internal/source/equip`: parser de la ficha (título, tipo, dirección, horario, contacto, descripción, barrio, actualización, enlaces hermanos) y del inventario que enlaza | S3, S6 | `internal/source/equip/` |
| T3 | `internal/store`: tabla de equipamientos y su índice de búsqueda; `places sync` incremental que descubre por enlaces hermanos respetando `Crawl-delay: 10` y salta lo ya guardado por sha256 | S1, S9 | `internal/store/`, `internal/app/places_sync.go` |
| T4 | `internal/app`: caso de uso `Places` (`--kind`, `--open-now`, `--grep`, `--limit`) y `PlacesShow` (ficha completa), con el cálculo de «abierto ahora» solo cuando el horario publicado se puede interpretar, y `meta.notice` cuando no | S1, S2, S5, S8 | `internal/app/places.go` |
| T5 | `internal/cli`: cuerpos de `places` y `places show`, `places sync`; render legible, `--json`, `--jsonl`, esquema y goldens | S1, S4, S6 | `internal/cli/places.go`, `schemas/place.json` |
| T6 | Herramienta MCP de solo lectura y Feature Map | S6 | `internal/mcp/`, `docs/feature-map.md` |
| T7 | Lecturas en origen anotadas en la fila SRC-EQUIP (sin tocar la firma) | S7, S8 | `docs/legal.md` |
| T8 | Corregir la fila del backlog y la nota de SPIKE-13 en `docs/ARRANQUE.md` solo si el dueño lo pide | — | — |

## Log

**L1 · el dueño abrió la ola (verbatim):**

> 2) Ola 6B, en este orden: DIA-05 ZBE (la ordenanza ya está en normativa; falta la FAQ), DIA-02 equipamientos, DIA-03 callejero, DIA-04 cortes de agua, DIA-06 grúa y objetos perdidos. Cada una: captura en origen primero (una petición por recurso) y, si la forma no está, SPIKE antes de escribir el parser.

**L2 · SPIKE-13 (lectura en origen del 2026-12-13, P-12).** El portal **no
publica un listado de equipamientos**: `/es/equipamientos` responde 404,
`/es/directorio` es un listado de departamentos (Views, sin `content:encoded`),
`/jsonapi/node/equipamientos` redirige y `/es/jsonapi/…` da 404 (JSON:API
deshabilitado), `/es/area-tematica/cultura-y-ocio` solo enlaza dos fichas
destacadas y `/es/buscar?busqueda=biblioteca` devuelve 2 de las 11
bibliotecas. Lo que **sí** existe y es estable: la ficha individual
(`/es/equipamientos/<slug>`, `node-type-equipamientos`), con la dirección, el
horario **en texto**, el contacto y el barrio, y con las fichas hermanas
enlazadas en su bloque de contenido relacionado (la ficha de la Biblioteca
Central lista las **11** bibliotecas municipales).

**L3 · decisión del dueño.** El inventario se construye con `places sync` y su
índice local, con el mismo patrón que `regs sync` (S9). Nada de rastrear en
cada ejecución del comando.

**L4 · el horario no está en formato de máquina.** La ficha lo publica como
texto libre, por temporada y por sala: «Invierno / Sala adultos: De lunes a
viernes, de 9:30 h a 20:00 h / Sábados, domingos y festivos, cerrado / Verano
(desde 15 de junio, julio, agosto y hasta 15 de septiembre)…». «Abierto ahora»
se calcula **solo** cuando el texto encaja con una forma reconocible; cuando
no encaja, el campo sale nulo y `meta.notice` dice que ese horario no se pudo
interpretar. No se inventa ni se redondea.

**L5 · lo que el portal no publica.** No hay estado «abierto ahora» publicado,
ni horario en formato de máquina, ni listado de equipamientos, ni una ficha
por cada oficina y polideportivo que el inventario del §2 nombra. Todo eso va
en `meta.notice` y en las trampas del Feature Map.

**L6 · festivos fuera de la aritmética.** El cálculo de «abierto ahora» no
lee ningún calendario de festivos: la línea «Sábados, domingos y festivos,
cerrado» cierra sábado y domingo con certeza, pero un festivo en día
laborable no se detecta. La notice de la fila lo declara siempre («open_now
es aritmética sobre el texto publicado y no detecta festivos»), de modo que
la respuesta nunca se lee como garantía (P-04: no se adivina).

**L7 · los enlaces hermanos se recogen de toda la ficha.** El
sincronizador sigue todos los `href` de la forma
`/es/equipamientos/<slug>` que la ficha publica (excluida la propia), no
solo los del bloque de contenido relacionado: en la captura del 2026-12-13
ambas lecturas dan las 10 hermanas, y seguir la página entera no depende de
la clase del bloque. Una ficha nueva con enlaces ajenos al bloque podría
aumentar el recorrido; la trampa queda anotada en el Feature Map.

**L8 · un solo almacén.** La tabla `facilities` (migración 4 de
internal/store) y su FTS viven en la misma base local que abre el índice de
normativa (AGENTS.md §7.3): `placesIndex` reutiliza el manejador que
`localIndex` abre en la ruta de datos y no abre un segundo archivo. El
adaptador se reconstruye si la base se cerró, y uno inyectado por tests es
la respuesta directa.
