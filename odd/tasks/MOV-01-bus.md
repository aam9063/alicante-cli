# MOV-01 · `bus`: paradas y horarios del bus urbano, desde el GTFS del NAP

Ola 6 (ciudad). Comando `bus` con `stops`, `arrivals` y `route`. Fuente
SRC-MOV: el conjunto **NAP 1392** «Autobuses urbanos de Alicante» (publica
Vectalia / UTE MIA). Rama `al/mov-01-bus`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `bus stops\|arrivals\|route` | | Ola 6 |

**S2 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim):**

> | SRC-MOV | "Alicante se mueve" `movilidad.alicante.es` | Tiempos de paso de bus por parada, plazas libres en parkings de concesión municipal, incidencias, cámaras (imagen fija), calidad del aire, eventos | Web y app; backend desconocido | **[V]** existe; API [S] SPIKE-07, y H-01 decide si se puede usar |

**S3 — `docs/ARRANQUE.md` §15, fila del backlog (verbatim):**

> | MOV-01 | Bus: paradas y horarios desde GTFS |

**S4 — `docs/ARRANQUE.md` §14, riesgo (verbatim):**

> | SRC-MOV | Si los datos en tiempo real tienen licencia o condiciones; si la API es interna, no-go hasta que se publique o se pida permiso |

**S5 — `docs/ARRANQUE.md` §5, reglas que tocan a este comando (verbatim):**

> - La salida legible es la de por defecto y `--json` es el contrato.
> - Nada de datos personales. Lo que la fuente no publica va en `meta.notice`.

**S6 — `AGENTS.md` §5.1, restricciones duras que el PR tiene que dejar en verde
(verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |

> | Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx` | `internal/archtest` |

> | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S7 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S8 — el límite del dueño (verbatim de su mensaje de la ola):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S9 — los datos que el dueño verificó el 2026-12-13 sobre el NAP (verbatim):**

> - Conjunto NAP 1392 «Autobuses urbanos de Alicante» (publica Vectalia / UTE MIA):
>   https://nap.transportes.gob.es/ConjuntoDato/Detail/1392
> - Credencial: cabecera `ApiKey: <key>`. Lo declara el Swagger
>   (https://nap.transportes.gob.es/api/swagger/v2/swagger.json:
>   securitySchemes → JWT: {type: apiKey, name: ApiKey, in: header}). Sin ella: 401 «Api Key was not provided.».
> - La key la pasa el dueño por entorno: `ALICANTE_NAP_TOKEN` (nunca al repositorio; tests con doble local).
> - Flujo de DOS pasos:
>   1) GET https://nap.transportes.gob.es/api/v2/fichero/1607/descarga  con cabecera ApiKey
>      → 200
>  {"success":true,"data":{"enlaceDescarga":"https://…amazonaws.com/GTFS/archive/20261201_130057_Vectalia_Alicante/Vectalia_Alicante.zip?X-Amz-…"}}
>   2) descargar esa URL (prefirmada de S3; no necesita la cabecera). El ZIP es el GTFS estándar
>      (~1,6 MB; el de Alicante se llama Vectalia_Alicante.zip).
> - Sin GTFS-Realtime: `bus` sirve paradas y HORARIOS PROGRAMADOS, no llegadas en vivo (el aviso lo dice).
> - Licencia: LDA del NAP (reutilización con atribución «Powered by MITRAMS» y enlace); las condiciones
>   propias de Vectalia no están publicadas → anotarlo en la fila SRC-MOV de docs/legal.md sin tocar la firma.
> - Paquete: `internal/source/movilidad/` (el mismo del tram, MOV-02); el parser GTFS ya existe y es
>   reutilizable; añade el cliente de dos pasos con la cabecera y su test con doble local.

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Cliente de dos pasos con la cabecera `ApiKey`, el token por entorno y su test con doble local | S6, S9 | `internal/source/movilidad/` |
| T2 | Reutilizar el parser GTFS del tram para las paradas y los horarios del bus (sin duplicarlo) | S9 | `internal/source/movilidad/` |
| T3 | `internal/app`: casos de uso de `bus stops`, `bus arrivals` y `bus route` con el aviso de que son horarios programados y no tiempo real | S1, S5, S9 | `internal/app/bus.go` |
| T4 | `internal/cli`: cuerpo de `bus` con sus tres subcomandos, renders, `--json`, `--jsonl`, esquema y goldens | S1, S5, S6 | `internal/cli/bus.go` |
| T5 | Herramienta MCP de solo lectura y Feature Map | S6 | `internal/mcp/`, `docs/feature-map.md` |
| T6 | Lecturas en origen y licencia anotadas en la fila SRC-MOV (sin tocar la firma) | S7, S8, S9 | `docs/legal.md` |
| T7 | Captura real del GTFS del bus en `testdata/bus/` con su ficha, test del parser contra ella, atribución y `live_test` | S6, S9 | `testdata/bus/`, `internal/source/movilidad/`, `docs/legal.md` |

## Log

**L1 · el dueño desbloqueó la tarea (verbatim):**

> para cuando llegues a lo de NAP: MOV-01 (bus) — desbloqueado. Datos verificados el 2026-12-13: …

**L2 · lo que hay hoy en el repo.** El paquete `internal/source/movilidad/`
ya existe con el **parser GTFS** del tram (MOV-02) y su captura
`testdata/tram/google_transit.zip`; el cliente del tram lee el feed del
operador sin credencial. Para el bus, la fuente es **otra**: el conjunto NAP
1392, con credencial y flujo de dos pasos (S9).

**L3 · el token no está en este entorno.** `ALICANTE_NAP_TOKEN` no está
definido en la máquina del agente, así que **no se pudo capturar el GTFS real
del bus**: los tests usan un **doble local** que sirve los dos pasos (200 con
`enlaceDescarga` en el primero, el ZIP en el segundo) y el ZIP GTFS real que ya
está capturado del tram, que es GTFS estándar y ejercita el mismo parser. La
captura real del bus se hace el día que el dueño ejecute con su token
(`ALICANTE_NAP_TOKEN=… alicante bus stops`), y hasta entonces el aviso dice de
dónde salen los datos.

**L4 · sin GTFS-Realtime (S9).** `bus` sirve paradas y **horarios
programados**; el aviso lo dice con esas palabras y ninguna salida promete
«próximo paso en tiempo real».

**L5 · atribución y licencia.** La LDA del NAP pide atribución «Powered by
MITRAMS» con enlace; las condiciones propias de Vectalia **no están
publicadas**. Se anota en la fila SRC-MOV sin tocar la firma (P-12) y la
atribución de la respuesta lo lleva.

**L6 · implementación (agente).** El cliente de dos pasos vive en
`internal/source/movilidad/bus.go` junto al del tram (T1): paso 1 con la
cabecera `ApiKey` leída de `ALICANTE_NAP_TOKEN` en el momento de la llamada,
paso 2 con la URL prefirmada sin la cabecera y con el host derivado de la
respuesta como lista de hosts; el ZIP va al parser GTFS que ya existe (T2,
sin segundo parser). El TTL de la caché es de 7 días, justificado en el
doc.go y en el Feature Map (el GTFS se republica por mes; §7.2 no nombra el
bus). Casos de uso en `internal/app/bus.go` (T3), cuerpo en
`internal/cli/bus.go` con las tres vistas, refusals y goldens (T4),
herramientas MCP `bus_stops`/`bus_arrivals`/`bus_route` pinneadas en
`registry_test.go` (T5) y fila SRC-MOV anotada sin tocar la firma (T6). Los
tests usan el doble local sobre 127.0.0.1 con el ZIP GTFS ya capturado del
tram; el token de prueba se deriva del nombre del test en tiempo de
ejecución, así que no queda ningún literal de credencial en el diff.

**L3 · la captura real del GTFS del bus (2026-12-15, verbatim del dueño en chat):**
el dueño puso `ALICANTE_NAP_TOKEN` en su ventana de PowerShell, comprobó que
`.\bin\alicante.exe bus stops --json` devuelve el sobre con `schema_version: 1` y
las paradas (p. ej. id `3172`), y bajó el ZIP con el flujo de dos pasos a
`testdata\bus\Vectalia_Alicante.zip` (**1 908 265 bytes**). El ZIP está ahora en
este worktree (`al/mov-01-gtfs`): 7 ficheros (`agency.txt`, `calendar_dates.txt`,
`routes.txt`, `shapes.txt`, `stops.txt`, `stop_times.txt`, `trips.txt`), 6 146 133
bytes desempaquetados, sello de los ficheros 2026-12-13 13:39, agencia `UTE MIA`
(`https://alicante.vectalia.es/`). La URL prefirmada no se imprimió ni se guardó.

**L7 · T7 ejecutado (agente, 2026-12-15).** La captura real quedó en el
worktree (`testdata/bus/Vectalia_Alicante.zip`, 1 908 265 bytes, sha256
`468e621f…`, 7 ficheros) con su ficha `testdata/bus/README.md`; el parser
existente del tram la lee sin cambios (los cuatro test de
`bus_capture_test.go` pasan contra el ZIP real: BOM en todas las cabeceras,
calendario solo con `calendar_dates.txt`, integridad referencial,
horas 24+ de viajes que cruzan medianoche — no hizo falta arreglar nada del
parser). El test lee el ZIP directamente y no se versiona ninguna copia
extraída: `agency.txt` lleva el teléfono y el correo del operador, que
`scan_pii.sh` cazaría en texto. `live_test.go` cubre ahora el feed del bus
(solo `ALICANTE_NAP_TOKEN`, skip limpio sin la variable, sin imprimir token
ni URL prefirmada). Fila SRC-MOV de `docs/legal.md` anotada con la captura
del 2026-12-15 en la celda de lectura en origen, sin tocar la firma
(12 columnas intactas).
