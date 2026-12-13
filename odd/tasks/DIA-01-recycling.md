# DIA-01 · `recycling` (alias `reciclaje`): ecoparques y ecopuntos

Rama: `al/dia-01-eco` · Ola 6B de ARRANQUE §15

## Specs

**S1.** ARRANQUE §15, Ola 6B, verbatim: «| DIA-01 | `recycling` (ecopuntos por fecha y barrio, ecoparques, enseres por handoff) |».

**S2.** ARRANQUE §2.1, inventario, verbatim: «| SRC-ECO | Ecoparques y ecopuntos `www.alicante.es/es/contenidos/ecoparque-y-ecopuntos` | Los ecopuntos son móviles: cada día están en un sitio distinto, de mañana o de tarde, con calendario semanal publicado. Ecoparques (Avenida de Elche y Villafranqueza) con horarios y residuos admitidos | HTML + PDF | **[V]** páginas; formato del calendario en SPIKE-13 |».

**S3.** **Lo que se observó en origen el 2026-12-13** (una petición por recurso, capturada en `testdata/eco/ecoparque-y-ecopuntos.html`):

- La página del Ayuntamiento publica, **en texto**, el ecoparque: qué es, para qué sirve, **dos listas de residuos** (no peligrosos y peligrosos) y **localización y horario** («de lunes a viernes, de 09:00 a 20:00 horas, y sábados de 09:00 a 14:00 horas, en la Avenida de Elche Nº161 y en calle Barón Paco Latorre, frente al campo municipal 'Antonio Solana'»).
- El **calendario semanal de ecopuntos no está en la página**: enlaza a `https://tuhacesalicante.com/quienes-somos/ecopunto/` (la concesionaria de limpieza) y allí el calendario es un **PDF que es una imagen**: `calendario-ecopunto.pdf`, 390 KB, 1 página, **cero fuentes, una sola imagen**; `pdftotext` devuelve un byte. No hay texto que parsear, y un OCR que se equivoque en un día o una hora es peor que no dar el dato.

**S4.** Por eso **DIA-01 sirve lo que la fuente publica en texto**: el ecoparque (residuos admitidos, localización y horario). Los **ecopuntos no llevan calendario** en esta entrega, y `meta.notice` lo dice con la causa exacta y el enlace a la web de la concesionaria; no se inventa ni se deduce ningún día ni horario.

**S5.** **Enseres** (recogida de muebles y voluminosos) es **handoff**: se da el canal oficial y el teléfono, no se rellena ni se envía nada (§2.1 SRC-INC: escritura, fuera de alcance).

**S6.** AGENTS.md §5.2, verbatim: «Para una **fuente nueva**, copia `internal/source/edictos/` … Para un **comando nuevo**, copia el patrón de `notices`». El comando escribe su caso de uso, su render, su esquema (`schemas/eco_point.json`), sus goldens y su fila del Feature Map. §9 no lista `recycling` como herramienta MCP: no se registra.

**S7.** AGENTS.md §5.1: una fuente por paquete; solo `internal/httpx` hace HTTP; `cli` solo habla con `internal/app`; ningún test de PR toca la red; la salida valida contra su esquema; stdout solo el resultado; `testdata/` sin teléfonos ni correos (la captura va enmascarada).

**S8.** La fila `SRC-ECO` de `docs/legal.md` la anota el coordinador con la lectura en origen (aviso legal del portal, `robots.txt` de `www.alicante.es` y el estado del PDF de la concesionaria). **La firma no se toca.**

**S9.** Informe de review en `odd/reviews/DIA-01.md` con `## Veredicto` y `## Hallazgos`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S6 | Paquete `internal/source/eco`: parseo de la captura (dos ecoparques, horario, listas de residuos) y su test | `internal/source/eco/` |
| T2 | S4, S5 | Caso de uso `App.Recycling` con el aviso de los ecopuntos y el handoff de enseres | `internal/app/` |
| T3 | S6, S7 | Cuerpo de `recycling`/`reciclaje`, render, esquema y goldens | `internal/cli/`, `schemas/` |
| T4 | S6, S9 | Fila del Feature Map, verificación con el binario, review e informe | `docs/feature-map.md`, `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «vale vale. no, quiero que esté todo bien armado y completo. o todo o nada.»
- **L2** (estado al abrir la tarea, `dev` = 23a23da): ola 6B sin empezar; `recycling`/`reciclaje` es un stub del índice.
- **L3** (decisión del dueño, 2026-12-13): preguntado si el calendario de ecopuntos entra viniendo de un PDF de la concesionaria, eligió que sí. Al comprobar el PDF —antes de escribir nada— resultó ser una imagen sin capa de texto, así que el calendario no puede servirse; el dueño queda informado y la entrega se queda con el ecoparque, que es lo que el Ayuntamiento publica en texto. La causa queda escrita en el Feature Map.
- **L4** (implementación, 2026-12-13): T1-T3 hechas contra la captura de `testdata/eco/`. T1: paquete `internal/source/eco` (cliente `httpx`, parseo de la página, tests y `live`); T2: caso de uso `App.Recycling` con el handoff de enseres (canales de ARRANQUE §2.1 SRC-ENSERES) y el aviso de los ecopuntos en `meta.notice`; T3: cuerpo de `recycling`/`reciclaje`, render, esquema `schemas/eco_point.json` reescrito con lo que la fuente publica (ecoparque + enseres, `oneOf` por `kind`) y goldens de texto, JSON y JSONL.
- **L5** (hallazgos del parseo, 2026-12-13): la página escribe «Barítono Paco Latorre» donde la calle se llama «Barón Paco Latorre» (sic, captura línea de horario): se sirve como la página lo escribe (P-04), no se corrige la fuente. La página no publica ningún teléfono de enseres: los canales del handoff vienen de ARRANQUE §2.1 SRC-ENSERES [V], y los goldens los enmascaran como las capturas (patrón de `pharmacies`). El nombre del subcomando único es la fila `recycling` a secas (sin subcomandos `ecopoints`/`ecoparks`/`bulky` de §5.1): lo que la fuente publica hoy cabe en una respuesta sola, y el calendario de ecopuntos —que sería el subcomando `ecopoints`— no se puede servir (L3); la fila del Feature Map lo recoge.
- **L6** (fuera de las superficies permitidas de la tarea, reportado): `internal/cli/help_test.go` llevaba `recycling` en la lista de `TestNotImplementedCommandExits2`; con el cuerpo real la prueba queda obsoleta y se quitó de la lista (una línea, requerida por la validación pedida). `docs/legal.md` no se ha tocado: la celda «Paquete» de SRC-ECO sigue «eco/ (por decidir)», que el gate de `check_legal.sh` no acepta como firma de `internal/source/eco/` — la anota el coordinador (S8).
