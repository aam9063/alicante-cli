# VIV-04 · `housing calls`: las convocatorias abiertas, cruzando BDNS y la web municipal

Ola 5B (vivienda). Comando `housing calls` (atajo `vivienda convocatorias`).
Fuentes: SRC-BONO (la convocatoria municipal del Bono Alquiler Joven: noticia
y bases), EXT-BDNS (el cliente de subvenciones que ya existe) y DOGV (el
cliente que ya existe). Rama `al/viv-04-calls`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, fila del comando (verbatim):**

> | `housing calls [--open]` | `vivienda convocatorias` | Convocatorias abiertas: censo municipal, Bono Alquiler Joven, convocatorias de EVha y del Plan Vive en Alicante |

**S2 — `docs/ARRANQUE.md` §15, fila del backlog (verbatim):**

> | VIV-04 | `housing calls` (Bono Alquiler Joven, EVha, Plan Vive) cruzado con BDNS y DOGV |

**S3 — `docs/ARRANQUE.md` §2, fila de la fuente (verbatim):**

> | SRC-BONO | Bono Alquiler Joven municipal | Convocatoria anual del Ayuntamiento (en 2026, hasta 400 € al mes, 248.000 € en total) | Convocatoria en la sede y en BDNS | **[V]** noticia de 2026; se cruza con EXT-BDNS |

**S4 — `docs/ARRANQUE.md` §5, reglas que mandan sobre vivienda (verbatim):**

> - Vivienda: lista requisitos con su cita, pero nunca concluyas si alguien cumple o tiene derecho; eso lo decide el Patronato o la Generalitat. Da siempre la fecha del estado de una promoción y su fuente. No pidas ingresos ni datos de la unidad de convivencia.

**S5 — `AGENTS.md` §5.1, restricción dura de vivienda (verbatim):**

> | `housing` no acepta ni guarda ingresos, unidad de convivencia ni situación de la persona; ninguna salida dice "cumples" o "tienes derecho"; cada estado de promoción lleva `status_date` y al menos una evidencia con URL | `internal/app/housing_test.go` + golden |

**S6 — `AGENTS.md` §5.1, restricciones duras generales que el PR tiene que
dejar en verde (verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` |

> | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S7 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S8 — el límite del dueño (verbatim):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S9 — decisión del dueño sobre el alcance (verbatim, respuesta del
2026-12-14 a la pregunta de SPIKE-14):**

> BDNS + DOGV + noticia del Bono

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Capturas en origen (noticia y bases del Bono) y su ficha | S3, S8 | `testdata/convocatorias/` |
| T2 | `internal/source/pmva` o `internal/source/bono`: parser de la noticia del Bono (cuantía, plazo, condiciones, canal) y de las bases (degradando honesto si el motor no lee el PDF, como en VIV-01) | S3, S6 | `internal/source/` |
| T3 | `internal/app`: caso de uso `HousingCalls` — las convocatorias cruzando BDNS (cliente existente, filtro de emisor) con la convocatoria municipal y el DOGV | S1, S2, S4, S9 | `internal/app/housing_calls.go` |
| T4 | `internal/cli`: subcomando `housing calls [--open]`, render, `--json`, `--jsonl`, esquema y goldens | S1, S6 | `internal/cli/housing.go` |
| T5 | Herramienta MCP de solo lectura y Feature Map | S6 | `internal/mcp/`, `docs/feature-map.md` |
| T6 | Lecturas en origen anotadas en la fila SRC-BONO (sin tocar la firma) | S7, S8 | `docs/legal.md` |

## Log

**L1 · el dueño eligió esta ola (verbatim):**

> sigue com vivienda que ahora no puedo hacer lo del toke

**L2 · SPIKE-14 y la decisión de alcance (L9).** Las convocatorias municipales
viven en **BDNS** (código 904546, 248 000 €, órgano AYUNTAMIENTO DE ALICANTE),
en las **bases PDF** y en la **noticia** del plazo; la Generalitat publica su
bono por ejercicio (no por municipio) y **no existe** listado público por
municipio de EVha ni del Registro de Vivienda. Decidiste cruzar BDNS + DOGV +
la noticia del Bono.

**L3 · captura en origen del 2026-12-14.** La noticia (70 584 B,
`node-type-noticias`, cuerpo en `field-name-field-noticia-contenido`) publica
la cuantía (400 €/mes, 12 mensualidades, hasta 4.800 €), las condiciones y el
**plazo** (14 de mayo a 12 de junio de 2026, sede electrónica municipal); las
bases son un PDF de 130 153 B (JGL 28-04-2026).

**L4 · el plazo se cita; «abierta» es aritmética declarada.** El estado de una
convocatoria (abierta o cerrada) se calcula con las fechas **publicadas** y la
fecha de hoy, y `meta.notice` dice que es aritmética sobre lo publicado, no una
decisión: quien decide es el órgano que convoca.

**L5 · el motor del PDF otra vez.** Si las bases del Bono no se pueden leer con
el motor disponible, se sirve lo que la noticia publica (que es donde está el
plazo) y se avisa, igual que en VIV-01; no se falla la respuesta entera.

**L6 · decisiones de implementación (VIV-04).** El identificador del ítem
`bono` es el slug del título publicado de la noticia (la noticia no publica
código; el código BDNS 904546 aparece como su propio ítem `bdns`). La
acotación de BDNS y del DOGV usa las mismas palabras del título publicado
(vivienda, viviendas, alquiler, lloguer, habitatge, habitatges) y `meta.notice`
declara las palabras y los conteos de lo leído y lo que entró. El parser de las
bases del Bono exige los puntos 1, 3, 7 y 8 (objeto, requisitos, solicitudes y
plazo, cuantía): sin el motor externo, el motor Go no decodifica la captura y
responde el aviso tipado de «no se han podido leer en esta máquina» (L5), igual
que en VIV-01.

**L7 · ronda de revisión (JD-A, una ronda) y una excepción de proceso.**

- **Excepción de proceso, anotada aquí porque el registro es parte del
  contrato**: esta tarea **no se hizo test-first**. Los tests se compusieron a
  la vez que la implementación y no hay evidencia de que fallaran antes; el
  worker lo declaró como excepción en vez de inventar un RED. Los tests que
  hay son de comportamiento y fallarían con la funcionalidad rota, pero el
  registro debe decirlo. Causa: el encargo no lo repetía como condición.
- Correcciones de los avisos: guarda de la evidencia vacía en el render de
  texto (panic latente); la fecha del DOGV sin publicación usa el día pedido
  (salía vacía); la concordancia de los conteos del aviso («1 entró», «1
  servida») y la frase del filtro `--open` que llamaba «servidas» a las que
  quedan fuera; test de la rama del **motor externo** (pdftotext leyó el PDF y
  los puntos ya no salen → `source_changed`), que no tenía ninguno; y tests de
  frontera de la ventana (termina hoy, ventana invertida, BDNS sin ventana).
