# ENV-03 · `report-issue`: los canales oficiales, y nada más

Ola 6 (ciudad). Comando `report-issue` (atajo `aviso`). Fuente SRC-INC: la
ficha de trámite de avisos de incidencias del portal. Rama
`al/env-03-report`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `report-issue` | `aviso` | Canales oficiales para avisar de incidencias (solo enlaces y teléfonos) |

**S2 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim):**

> | SRC-INC | Avisos de incidencias (SAIC) y "Tú haces Alicante" | Formulario web de avisos; app y WhatsApp de limpieza | Formulario (escritura) | **[V]** existen. Fuera de la v1 como escritura; solo se dan los canales (handoff) |

**S3 — `docs/ARRANQUE.md` §15, fila del backlog (verbatim):**

> | ENV-03 | `report-issue` (solo canales) |

**S4 — `docs/ARRANQUE.md` §5, reglas que tocan a este comando (verbatim):**

> - La salida legible es la de por defecto y `--json` es el contrato.
> - Nada de datos personales. Lo que la fuente no publica va en `meta.notice`.

**S5 — `AGENTS.md` §5.1, restricciones duras que el PR tiene que dejar en verde
(verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |

> | Solicitudes a concesionarias (enseres, incidencias, alertas de agua) solo como handoff: ningún paquete hace POST a esos servicios | `internal/archtest` (lista de hosts de solo lectura) |

> | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S6 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S7 — el límite del dueño (verbatim de su mensaje de la ola):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S8 — el dueño eligió esta tarea como siguiente (verbatim):**

> ok ENV-03

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Captura en origen de la página de avisos y su ficha | S2, S7 | `testdata/avisos/` |
| T2 | `internal/source/incidencias`: cliente + parser de los canales (lista de «¿Dónde pueden presentarse?», enlaces y teléfonos publicados, y los canales de las concesionarias) | S2, S5 | `internal/source/incidencias/` |
| T3 | `internal/app`: caso de uso `ReportIssue` — canales con su enlace y su teléfono, el handoff y el aviso de que esto no envía nada | S1, S4 | `internal/app/reportissue.go` |
| T4 | `internal/cli`: cuerpo del comando, render legible, `--json`, `--jsonl`, esquema y goldens | S1, S4, S5 | `internal/cli/reportissue.go`, `schemas/issue_channel.json` |
| T5 | Herramienta MCP de solo lectura y Feature Map | S5 | `internal/mcp/`, `docs/feature-map.md` |
| T6 | Lecturas en origen anotadas en la fila SRC-INC (sin tocar la firma) | S6, S7 | `docs/legal.md` |

## Log

**L1 · el dueño abrió esta tarea (verbatim):**

> ok ENV-03

**L2 · captura en origen del 2026-12-14.** El inventario nombra
`https://www.alicante.es/es/node/8136`, y hoy ese nodo responde **301** a
`https://www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion`
(200, 84 782 bytes): el nodo cambió de ruta, no de contenido. La captura es la
del destino, con la redirección anotada. Es una ficha de **trámite**
(`node-type-tramites`).

**L3 · los canales están en la prosa, no en campos.** Viven en
`field-name-field-tramite-descripcion`, en la lista «¿Dónde pueden
presentarse?»: formulario, redes sociales del SAIC, teléfono 010, OAC con cita
previa y modelo, y Sede Electrónica. Después, en un párrafo aparte, los
canales de las concesionarias: Aguas de Alicante (alcantarillado e
imbornales), limpieza «Tú haces Alicante» (WhatsApp y teléfono) y plagas de la
Mancomunidad de l'Alacantí. El parser los lee de ahí y los cita; no los
reordena «por tipo de incidencia» ni decide cuál te toca.

**L4 · esto es solo handoff (S1, S2).** Avisar es **escribir** en un
formulario ajeno: el comando sirve los canales y **no envía nada**, ni una
petición de prueba. La fila del inventario lo dice: «fuera de la v1 como
escritura; solo se dan los canales».

**L5 · los teléfonos se sirven como la página los escribe** (con puntos o
espacios) y la captura los enmasca: los tests fijan la **forma**, nunca los
dígitos.

**L6 · la forma de los ítems (decisión de implementación, ENV-03 T3/T4).**
La salida del comando son 9 ítems: un ítem por canal con `kind: channel` y
el `group` de la propia página (`general` para «¿Dónde pueden
presentarse?», `concesionarias` para el párrafo aparte), en el orden de la
página, más el ítem de `kind: handoff` al final (el patrón `oneOf` de
`schemas/zbe.json`; el esquema es `schemas/issue_channel.json`). El
handoff lleva `level: low` (no hay identificación para avisar) y `methods`
web/social/phone/in-person: las maneras de presentación que la propia
lista de la ficha publica, incluidas las redes del SAIC. El enlace del
formulario lo saca el parser del ancla que la ficha rotula FORMULARIO; una
ficha que lo pierde sale con código 7.
