# TUI-01 · pantallas por grupo y detalle de cita y trámite

Rama: `al/tui-01` · Propietario: Albert (`aam9063`) · Ola 2 / Ola 8 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §15, Ola 2, fila TUI-01, verbatim: «| TUI-01 | Pantallas por grupo y detalle de cita y trámite |».

**S2.** ARRANQUE §15, Ola 8, fila TUI-01, verbatim: «| TUI-01 | TUI: cita, normativa, oposiciones, edictos |».

**S3.** ARRANQUE §5.4, índice y TUI: la TUI conserva lo que ya está —el banner, el nombre en letras de bloque, el índice agrupado y su pie— y añade pantallas. El pie del índice es exactamente `  /  buscar en todo       ?  ayuda       q  salir` (constante `homeFooter` de `internal/tui/home.go`).

**S4.** AGENTS.md §2, fila TUI, verbatim: «`make tui-smoke` (teatest con tamaño fijo y golden de pantalla: inicio con banner e índice, buscador, una pantalla por grupo)». Es decir: cada grupo del índice tiene al menos un golden de pantalla en `internal/tui/testdata/golden/`, generado con `go test ./internal/tui -update-golden`, nunca a mano.

**S5.** AGENTS.md §5.1, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app`» y «Cada fuente vive en un solo paquete». La TUI no gana red propia, ni conoce HTML, RSS ni PDF: los datos entran por funciones inyectadas desde la raíz de composición (`cmd/alicante`), igual que hoy cruzan las `Section` y la búsqueda de la línea de uso.

**S6.** AGENTS.md §5.1, verbatim: «Banner y color solo con terminal en stdin y stdout; nunca con `--json`, en tubería o en CI; `NO_COLOR` y `ALICANTE_NO_BANNER` respetados». Toda pantalla nueva respeta `colorEnabled()`, no escribe en stdout nada fuera del render de Bubbletea y no toca red en tests.

**S7.** AGENTS.md §5.1, verbatim: «Las letras del banner dicen `ALICANTE-CLI`» y «Comentarios que narran historia, chats o decisiones ("X dijo que nunca") están prohibidos. [...] Permitidos: doc comments de Go». Los tests existentes `TestBannerSpellsTheName` y los de supresión siguen verdes sin cambios.

**S8.** Estado actual observado (evidencia: `internal/tui/home.go:159-200`, `internal/tui/home.go:330-345`): al pulsar un atajo numérico, `commitDigits` abre `viewUsage`, una pantalla de una línea que dice «Todavía no hay pantalla para esta fila; esta es su línea de uso.», y `helpView` dice «`/` buscar en todo (todavía no está disponible)». TUI-01 sustituye esa pantalla provisional por la pantalla del grupo y su detalle.

**S9.** Las dos pantallas que el backlog nombra con detalle son la de **cita** (servicios, días y huecos de CITA-01/CITA-02, en solo lectura: la TUI nunca reserva ni anula) y la de **trámite** (búsqueda y ficha con `handoff` de SEDE-03, que es un objeto de datos con URL y datos de contacto, nunca una escritura). Ninguna pantalla de la TUI envía una petición que escriba contra un servidor real (AGENTS.md §2, «Nunca»).

**S10.** AGENTS.md §3, mantenimiento del Feature Map, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Este PR actualiza la fila «Pantalla TUI:» de cada comando que gana pantalla y la sección «Pantalla de inicio de la TUI (UX-01)».

**S11.** AGENTS.md §2, rule: «Si la herramienta de verificación está rota, arreglarla tiene prioridad sobre la tarea, y lo dices.» Si `make tui-smoke` o los goldens fallan por un defecto previo del arnés, se arregla el arnés en este mismo PR y se anota en el informe.

**S12.** `internal/archtest` es restricción dura (AGENTS.md §5.1). TUI-01 **no** cambia ninguna regla de `internal/archtest`; si la implementación necesita una regla nueva o una excepción, el trabajo se para y se pregunta: es cambio de restricción, no de producto.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S5, S8 | Modelo de navegación: `viewHome → viewGroup → viewDetail`, con `esc` volviendo un nivel y `q` saliendo. La pantalla del grupo lista los comandos del grupo con su descripción; la línea de uso sigue accesible | `internal/tui/home.go` |
| T2 | S5, S9 | Datos inyectados: un tipo de funciones de carga en `internal/tui` (interfaz pura, sin red) y su adaptador en la raíz de composición, que los conecta a los casos de uso de `internal/app` ya existentes | `internal/tui/*.go`, `cmd/alicante/main.go`, `internal/cli/cli.go` |
| T3 | S1, S9 | Pantalla de cita: servicios disponibles y, por servicio, días y huecos; solo lectura, con `esc` atrás | `internal/tui/` |
| T4 | S1, S9 | Pantalla de trámite: resultados de la búsqueda y ficha con sus campos y el `handoff` | `internal/tui/` |
| T5 | S2 | Pantalla de normativa, oposiciones y edictos: listados con sus filtros ya existentes expuestos como teclas, sin duplicar la lógica del comando | `internal/tui/` |
| T6 | S4 | Goldens de pantalla por grupo en 80x24 y 120x40, y un test de navegación teatest que entra y sale de cada pantalla | `internal/tui/smoke_test.go`, `internal/tui/testdata/golden/` |
| T7 | S10 | Feature Map: fila «Pantalla TUI:» de cada comando que gana pantalla, y la sección de la pantalla de inicio | `docs/feature-map.md` |
| T9 | S14 | Banner fiel al dibujo en los tres anchos: rejilla compartida entre el dibujo y el terminal, sin barras ni chevrones, con test objetivo de fidelidad | `tools/drawbanner/`, `tools/img2blocks.go`, `internal/tui/banner_gen.go`, goldens |
| T8 | S13 | Preview sin terminal: `make preview` renderiza el inicio en 80x24 y 120x40, la pantalla de un grupo y el detalle de un comando, con las capturas de `testdata/` | `tools/tuipreview/`, `Makefile` |

**S13.** L4: el propietario pidió ver una preview de la TUI antes de dar la tarea por buena. Como la TUI solo se abre con terminal en stdin y stdout, la preview se rinde desde el propio modelo a un tamaño fijo, con `ALICANTE_FIXTURES=1` y `NO_COLOR=1`, y se sirve con `make preview`; es la misma pantalla que ve una persona, sin el color.

**S14.** L6: el propietario comparó el banner de la terminal con `assets/banner/banner.png` y no coinciden en el mosaico de abajo: la terminal muestra barras verticales y picos en V donde el dibujo tiene bandas continuas. El banner tiene que verse como el dibujo, a color, en los tres anchos. Criterio objetivo, comprobable en un test:

- El arte generado, leído de vuelta (media celda arriba = color de arriba, media celda abajo = color de abajo), coincide con el dibujo de `assets/banner/banner.png` en la rejilla que ese ancho pueda representar: ninguna banda del mosaico se rompe en barras verticales ni en chevrones, y las estrellas y las líneas finas de una celda del dibujo sobreviven donde el ancho las permite.
- Si el dibujo y el tamaño de la terminal no comparten rejilla, el dibujo se genera a la rejilla del terminal (es un dibujo determinista, `tools/drawbanner`), no se remuestrea a ciegas.
- El criterio vale para 44, 66 y 88 columnas, y con `NO_COLOR=1` el mismo dibujo sale en rampa de sombras sin barras.

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. Lee mem_context, luego docs/ARRANQUE.md §15 y docs/feature-map.md. El estado y las decisiones vigentes están en memoria. Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (decisión de sesión anterior, vigente): el release va sin el asistente de navegador; `tramitar` es release posterior. Por eso la pantalla de trámite de TUI-01 es de solo lectura y handoff, igual que el comando.
- **L6** (petición del humano, verbatim): «creo que la parte de abajo de los colores se puede ajustar un poco [...] como ves no son iguales» (dos capturas: el asset y la pantalla 120x40) → S14, T9.
- **L5** (cierre): los commits de la tarea son `e02da2e` (T1, T2, T3, T4, T5: pantallas y loader), `94b938f` (T6: tests y goldens), `379c81b` (T7, T8: Feature Map y `make preview`) y el `fix(tui)` que sigue a la revisión (T2: resultado de una carga abandonada). Informe en `odd/reviews/TUI-01.md`.
- **L4** (petición del humano, verbatim): «cuando tengas una preview de la tui para ver el banner y eso quiero que me la enseñes» → T8 y S13: `make preview`.
- **L3** (estado al abrir la tarea, `dev` = 6e2a50b): la TUI tiene banner, nombre, índice agrupado, ayuda y línea de uso; no hay pantalla por grupo ni detalle, y `/` no busca todavía (UX-03 hizo el comando `search`, no la pantalla).
