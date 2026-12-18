# DIA-04 · `water outages`: el canal oficial de los cortes, como handoff

Ola 6B (vida diaria). Comando `water` (atajo `agua`), subcomando `outages`.
Fuente EXT-AGUA: la página de cortes programados de Aguas de Alicante. Rama
`al/dia-04-water`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `water outages [--street]` | `agua cortes` | Cortes de agua programados (EXT-AGUA) |

**S2 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim):**

> | EXT-AGUA | Aguas de Alicante (concesionaria del ciclo integral del agua) | Cortes programados y avisos por calle; incidencias en curso; compromisos de servicio (Grado III, calidad del agua, cortes) | Web de la concesionaria | [V] la web publica cortes; el formato del listado está en SPIKE-13 |

**S3 — `docs/ARRANQUE.md` §5, reglas que tocan a este comando (verbatim):**

> - La salida legible es la de por defecto y `--json` es el contrato.
> - Nada de datos personales. Lo que la fuente no publica va en `meta.notice`.

**S4 — `AGENTS.md` §5.1, restricciones duras que el PR tiene que dejar en verde
(verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |

> | Solicitudes a concesionarias (enseres, incidencias, alertas de agua) solo como handoff: ningún paquete hace POST a esos servicios | `internal/archtest` (lista de hosts de solo lectura) |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S5 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S6 — el límite del dueño (verbatim de su mensaje de la ola):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S7 — decisión del dueño sobre el alcance (verbatim, respuesta del
2026-12-13):**

> Handoff honesto: mapa + teléfono + notice

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Captura en origen de la página de cortes y su ficha | S2, S6 | `testdata/agua/` |
| T2 | `internal/source/agua`: cliente + parser del artículo de Liferay (canal del mapa, teléfono de averías, texto introductorio) y su test contra la captura | S2, S4 | `internal/source/agua/` |
| T3 | `internal/app`: caso de uso `Water` — el canal oficial y el teléfono, el handoff, y el rechazo honesto de `--street` | S1, S3, S7 | `internal/app/water.go` |
| T4 | `internal/cli`: cuerpos de `water`/`water outages`, render legible, `--json`, `--jsonl`, esquema y goldens | S1, S3, S4 | `internal/cli/water.go`, `schemas/water_outage.json` |
| T5 | Herramienta MCP de solo lectura y Feature Map | S4 | `internal/mcp/`, `docs/feature-map.md` |
| T6 | Lecturas en origen anotadas en la fila EXT-AGUA (sin tocar la firma) | S5, S6 | `docs/legal.md` |

## Log

**L1 · el dueño abrió la ola (verbatim):**

> 2) Ola 6B, en este orden: DIA-05 ZBE (la ordenanza ya está en normativa; falta la FAQ), DIA-02 equipamientos, DIA-03 callejero, DIA-04 cortes de agua, DIA-06 grúa y objetos perdidos. Cada una: captura en origen primero (una petición por recurso) y, si la forma no está, SPIKE antes de escribir el parser.

**L2 · SPIKE-13 (lectura en origen del 2026-12-13).** La página
`www.aguasdealicante.es/cortes-programados` (Liferay 7, 160 161 bytes) tiene
**un solo artículo** de web-content con tres cosas: la introducción, un botón
que lleva a un dashboard externo de **ArcGIS Online**
(`amaem.maps.arcgis.com/apps/dashboards/6e98…`) y el teléfono de averías e
incidencias 24 h / 365 días. **No publica ni una calle, ni una fecha, ni una
hora**: no hay tabla, ni lista, ni RSS, ni JSON. El ARRANQUE §2 daba por hecho
un «listado» que no existe; los compromisos de servicio están en otra página.

**L3 · decisión del dueño (S7).** El comando es un **handoff honesto**: sirve
el canal oficial y el teléfono que la página sí publica, y `meta.notice` dice
que el detalle por calle vive en el dashboard de ArcGIS. **No** se consume el
servicio de ArcGIS (otro host, API sin documentar, fuente que habría que
declarar y firmar).

**L4 · `--street` se rechaza, no se ignora.** El ARRANQUE §5 nombra
`water outages [--street]`, pero esta fuente no publica cortes por calle: si
se aceptara la opción y se sirviera lo mismo, parecería que el filtro se
aplicó. Se rechaza con código 2 y un mensaje que dice por qué y a dónde ir.

**L5 · el artículo lleva un `<script>` del portal** con jQuery
(`$(window).on("load", …)`): el texto útil se lee de los párrafos, y el parser
tiene que dejar el script fuera en vez de servirlo como si fuera contenido.

**L6 · decisiones de la implementación (2026-12-13).** (a) `intro` es el
encabezamiento (h2) y los párrafos previos al botón, sin el párrafo del botón
y sin el del teléfono, cada cosa con su campo; unir todo el bloque habría
mezclado el script del portal con la prosa. (b) El rechazo de `--street` no
consulta la fuente: sale con código 2 antes de cualquier petición, para que
el rechazo nunca pueda parecer un filtro servido. (c) Los flags comunes que
no pueden cambiar una respuesta de un solo ítem (`--grep`, `--limit`,
`--since`, `--until`) se rechazan en el CLI en vez de ignorarse en silencio.
(d) `schemas/water_outage.json` ya estaba en dev (b82dca4) como contrato de la
entidad normalizada de §4 (`model.WaterOutage`, el corte que servirá el tipo
`water` de WATCH-02) y `internal/model` la valida. Un primer borrador lo
convirtió en un `oneOf` con la rama del handoff dentro; se descartó porque
mutaba un contrato publicado que ya consumen el modelo y `alicante schema`.
El estado final: `schemas/water_outage.json` queda **byte a byte como en
`dev`**, y el ítem del comando tiene su propio contrato,
`schemas/water_handoff.json`. (e) `internal/archtest` no lleva hoy ninguna «lista de
hosts de solo lectura»: la única protección vigente es que `httpx` solo
hace GET por defecto, la allowlist por petición de cada cliente y un test
propio de agua que fija el método GET y el host único; si la lista llega
algún día, el host `www.aguasdealicante.es` debería entrar en ella como de
solo lectura.
