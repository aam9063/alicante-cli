# DIA-03 · `street`: el callejero oficial de la Guía Urbana

Ola 6B (vida diaria). Comando `street` (atajo `calle`). Fuente SRC-GUIA: el
servicio de direcciones de `guiaurbana.alicante.es`, el mismo host del visor.
Rama `al/dia-03-street`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `street NOMBRE` | `calle` | Callejero oficial (SRC-OPEN y SRC-GUIA): nombre oficial, barrio o distrito y equipamientos cercanos |

**S2 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim):**

> | SRC-GUIA | Guía Urbana y mapas municipales (incluye `pgou.alicante.es`) | Callejero, capas de equipamientos, planeamiento (PGMOU, PGOU87), catastro | Visor SIG; servicios WMS/WFS o API por confirmar | [S] SPIKE-13 |

**S3 — `docs/ARRANQUE.md` §14, riesgo (verbatim):**

> | Dar un callejero sin fuente | `street` cita el sistema de coordenadas y el código oficial de la vía; sin dato, `meta.notice` |

**S4 — `docs/ARRANQUE.md` §5, reglas que tocan a este comando (verbatim):**

> - La salida legible es la de por defecto y `--json` es el contrato.
> - Nada de datos personales. Lo que la fuente no publica va en `meta.notice`.

**S5 — `AGENTS.md` §5.1, restricciones duras que el PR tiene que dejar en verde
(verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |

> | Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx` (dos excepciones fijadas y pinneadas en `internal/archtest`…) | `internal/archtest` |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S6 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S7 — el límite del dueño (verbatim de su mensaje de la ola):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S8 — decisión del dueño sobre la vía de acceso (verbatim, respuesta del
2026-12-13):**

> Sí: cliente de la API de la Guía Urbana

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Capturas en origen del servicio de direcciones y su ficha | S2, S7 | `testdata/guia/` |
| T2 | `internal/source/guia`: cliente del servicio (sugerencias y geometría), tipos del JSON y su test contra las capturas | S2, S5 | `internal/source/guia/` |
| T3 | `internal/app`: caso de uso `Street` — nombre oficial con su código, caja de la geometría en el sistema de la fuente, y el cruce opcional con el índice de `places` para los equipamientos cercanos | S1, S3, S4 | `internal/app/street.go` |
| T4 | `internal/cli`: cuerpo de `street`, render legible, `--json`, `--jsonl`, esquema y goldens | S1, S4, S5 | `internal/cli/street.go`, `schemas/street.json` |
| T5 | Herramienta MCP de solo lectura y Feature Map | S5 | `internal/mcp/`, `docs/feature-map.md` |
| T6 | Lecturas en origen anotadas en la fila SRC-GUIA (sin tocar la firma) | S6, S7 | `docs/legal.md` |

## Log

**L1 · el dueño abrió la ola (verbatim):**

> 2) Ola 6B, en este orden: DIA-05 ZBE (la ordenanza ya está en normativa; falta la FAQ), DIA-02 equipamientos, DIA-03 callejero, DIA-04 cortes de agua, DIA-06 grúa y objetos perdidos. Cada una: captura en origen primero (una petición por recurso) y, si la forma no está, SPIKE antes de escribir el parser.

**L2 · SPIKE-13 (lectura en origen del 2026-12-13).** `guiaurbana.alicante.es`
es una SPA Angular y su HTML no lleva ni una calle. Leyendo su bundle
(`/main-77JJRPKB.js`) aparece la búsqueda que la SPA usa:
`searchUrl = '/callejero/servicios/direccion/'` (ruta **relativa**: el mismo
host), `GET {searchUrl}?query=<texto>` → `{query, suggestions:[{value,
data}]}` y `GET {searchUrl}{data}/geojson` → una geometría en **EPSG:25830**.
Las tres respuestas están capturadas en `testdata/guia/` con su ficha.

**L3 · lo que el servicio no publica.** El GeoJSON **no trae `properties`**:
no hay barrio, distrito ni equipamientos cercanos, y la S1 los pedía. El
comando sirve el nombre oficial y el código de la vía (que sí publica), la
caja de la geometría **en el sistema de la fuente** con su EPSG declarado, y
lo que falta va a `meta.notice`. Los equipamientos cercanos se pueden calcular
**solo** desde el índice local de `places` (DIA-02), por distancia en UTM: si
el índice está vacío, se dice, nunca se inventa.

**L4 · nada de proyecciones inventadas.** No se convierte EPSG:25830 a
WGS84: la fuente publica UTM y el comando cita UTM con su código. Una
conversión a medias daría coordenadas que parecen geográficas y no lo son.

**L5 · una consulta sin resultados no es un error.** El servicio responde 200
con `suggestions: []` (captura `direccion-sin-resultados.json`): el comando
sale con código 0 y lo dice, como el resto de la casa.

**L6 · la ola del CLI (2026-12-13, T3-T6).** TTL elegido: 7 días para las
dos lecturas (el callejero es dato municipal estático; §7.2 no nombra
ventana para él y la tabla solo publica la de 7 días para los estáticos:
«calendario fiscal, inhábiles»); queda registrado en el doc del paquete
`internal/source/guia`. La ola no añade `--grep`: el texto buscado es el
argumento posicional y el servicio ya responde con su propio orden, así
que el CLI rechaza `--grep`/`--since`/`--until` como no-ops (exit 2).
Radio de los equipamientos cercanos: 500 m sobre el trazo, por distancia
en UTM (EPSG:25830) contra el índice local de `places`; las filas del
índice sin coordenadas no se pueden situar y la notice lo cuenta. El
candidato elegido (el de la geometría) es el primero del propio orden del
servicio. El atajo del índice es el 31 («31 calle · objetos-perdidos ·
aviso», ARRANQUE §5.4), no el 29 que decía el encargo; feature-map dice
«Buscable con `search`: no todavía» (la ola no añade el callejero al
buscador universal). La prosa de docs/legal.md que lista las fuentes «por
decidir» sigue nombrando SRC-GUIA: se dejó tal cual porque el encargo era
anotar solo la fila; la fila ya lleva `internal/source/guia/`.
