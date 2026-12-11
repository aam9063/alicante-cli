# UX-01 · Banner y pantalla de inicio de la TUI con el índice

Rama `al/ux-01-banner`, base `dev` (`927569e`, con PUB-01 dentro).
Dueño de superficie: `internal/tui/**`, `internal/index/**`, `tools/img2blocks.go`, `tools/drawbanner/**`, `assets/banner/**`, `internal/cli/cli.go`, `internal/cli/index.go`, `internal/cli/testdata/golden/index.txt`, `cmd/alicante/**`, `go.mod`, `go.sum`, `Makefile`, `scripts/check.sh`, `docs/feature-map.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| UX-01 | Banner (SPIKE-11) y pantalla de inicio de la TUI con el índice |»

**S2.** ARRANQUE §5.4, verbatim (bloque «Banner (UX-01)»):

> - Mismo pipeline que trafico-cli: un PNG propio en `assets/banner/banner.png`, convertido a medias celdas en varios anchos por `tools/img2blocks.go` (se copia tal cual), animación de revelado y versión sin color para terminales de 256 colores.
> - Nombre `ALICANTE-CLI` en letras FIGlet estándar, encima del dibujo, con un test que fija las letras (como `TestBannerSpellsTheName`).
> - Motivo propio y reconocible de la ciudad, y distinto del de alc-connect (que usa la Senyera, el castillo, la playa con palmeras, la uva y el turrón). Propuesta: el mosaico ondulado de la Explanada en primer plano y la silueta del Benacantil al fondo, de noche. Se dibuja nuevo; no se parte de fotos ni de obras de terceros (D-15).
> - El banner solo sale para personas: nunca en una tubería, con `--json`, en CI ni para un agente. `NO_COLOR=1` lo deja sin color y `ALICANTE_NO_BANNER=1` lo quita.

**S3.** AGENTS.md §5.1, verbatim: «Banner y color solo con terminal en stdin y stdout; nunca con `--json`, en tubería o en CI; `NO_COLOR` y `ALICANTE_NO_BANNER` respetados | `internal/tui/banner_test.go` + test punta a punta» y «Las letras del banner dicen `ALICANTE-CLI` | `TestBannerSpellsTheName`».

**S4.** AGENTS.md §2 (tabla de verificación), verbatim: «TUI | `make tui-smoke` (teatest con tamaño fijo y golden de pantalla: inicio con banner e índice, buscador, una pantalla por grupo)» y «Banner | `go generate ./internal/tui` (regenera desde `assets/banner/banner.png` con `tools/img2blocks.go`); mirarlo en 80x24 y 120x40, y con `NO_COLOR=1`».

**S5.** ARRANQUE §5.4, verbatim del índice y su pie:

> - Los números son atajos en la TUI (como `1`-`4` en trafico-cli) y el orden es fijo: un test compara el índice con su golden y falla si un comando visible no está en ningún grupo (P-14).
> - Cada grupo tiene su pantalla en la TUI con sus subcomandos y una frase de qué hace cada uno, como las descripciones del menú de trafico-cli.
> - Los nombres del índice son los alias en español; los comandos en inglés funcionan igual (D-01).

y el pie del bloque del índice: «`/  buscar en todo       ?  ayuda       q  salir`».

**S6.** AGENTS.md, verbatim: «Para personas, `alicante` sin argumentos abre la TUI con banner, índice agrupado y buscador universal; la salida legible es la de por defecto y `--json` es el contrato» y ARRANQUE §5.4: «en una tubería imprime la ayuda».

**S7.** AGENTS.md §5.1, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app`» — el índice compartido no puede vivir en `internal/cli` y ser importado por `internal/tui`; va a un paquete propio sin red ni dependencias de presentación.

**S8.** ARRANQUE §5.4, verbatim: «- En una terminal abre la interfaz (5.4). En una tubería, para un agente o en CI imprime el índice agrupado».

## Alcance de esta tarea

Entran: el PNG propio y su generador, `tools/img2blocks.go`, la generación de `internal/tui/banner_gen.go`, el paquete de índice compartido, la pantalla de inicio de la TUI (banner + índice + pie con `/`, `?`, `q`), el cableado de `alicante` sin argumentos, `make tui-smoke` con goldens a 80x24 y 120x40, y el banner fuera de la TUI para personas.

**No entran** (y quedan anotados): el buscador `/` (UX-03), las pantallas por grupo con detalle (TUI-01) y las herramientas MCP.

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S2, S4 | `tools/img2blocks.go` (PNG → medias celdas en 44, 66 y 88 columnas) y `//go:generate` en `internal/tui` que escribe `internal/tui/banner_gen.go` |
| T2 | S2 | Dibujo propio `assets/banner/banner.png` generado por `tools/drawbanner` (mosaico ondulado de la Explanada en rojo/crema/azul, cielo nocturno y silueta del Benacantil, pixel art; D-15), determinista y versionado |
| T3 | S2, S3, S7 | **Resuelto por inyección, no por paquete compartido** (L5): `internal/cli/index.go` sigue siendo la única fuente del índice y exporta sus filas; `cmd/alicante` las pasa a la TUI como `tui.Section`. La regla dura que importa —`tui` no importa `cli`— se cumple sin ampliar `layerContract` de `internal/archtest` |
| T4 | S2, S3, S5 | `internal/tui`: pantalla de inicio con banner (revelado), nombre `ALICANTE-CLI` en letras de bloque y el índice agrupado con su pie; `q` y `esc` salen; `NO_COLOR` y `ALICANTE_NO_BANNER` respetados; atajos numéricos que no salen del inicio |
| T5 | S6, S8 | `alicante` sin argumentos: en terminal (stdin y stdout son TTY) abre la TUI; en tubería, en CI o con `--json` sigue imprimiendo el índice agrupado, sin banner |
| T6 | S3, S4 | `internal/tui/banner_test.go` con `TestBannerSpellsTheName` y los tests de supresión; `make tui-smoke` con teatest a 80x24 y 120x40 y sus goldens; paso en `scripts/check.sh`; entrada en `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «me tengo que ir a dormir, lo digo porque no puedo estar contestando preguntas. Sigue la hoja de ruta y no pares, no me hagas preguntas. task, pr y merge y a seguir»
- **L2** (contexto): PUB-01 (`news` y `events`) mergeada en `dev` como PR #30. Siguiente fila sin bloqueo de la Ola 2: UX-01. `FARMA-01` sigue bloqueada por SPIKE-12 (no hay capturas de farmacias) y `UX-03` depende de los índices de normativa y pleno (Olas 3 y 4).
- **L3** (dependencias): entran `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/lipgloss` (v1) y, solo para tests, `github.com/charmbracelet/x/exp/teatest`. Es un cambio de dependencias: riesgo item 5, con su propio commit y su review.
- **L4** (alcance, cerrado): el buscador `/` no se implementa aquí; el pie lo anuncia y UX-03 lo rellena. Las pantallas por grupo son TUI-01. Así esta tarea cabe en una rebanada revisable.
- **L5** (T3, decisión): el plan pedía un paquete `internal/index` que leyeran `internal/cli` y `internal/tui`, pero `internal/archtest/rules.go` fija un contrato de imports por capa que no lo incluye, y ampliarlo es cambiar una restricción dura (§5.1). No hacía falta: S7 solo exige que `tui` no importe `cli`. El índice se queda donde está y cruza por la raíz de composición (`cmd/alicante`), que es quien conoce las dos capas. `layerContract` intacto y `archtest` verde.
- **L6** (alcance entregado): T1, T2, T4, T5 y T6 completas y verificadas con el binario en tubería (índice, exit 0, sin banner), `--json` (lo mismo), `make tui-smoke` y `scripts/check.sh` en verde. El banner queda en `assets/banner/banner.png` (2435 bytes, no ignorado por `.gitignore`) y `banner_gen.go` es idempotente con `go generate ./internal/tui`.
- **L7** (lo que no entra, como estaba previsto): el buscador `/` (UX-03) y las pantallas por grupo (TUI-01); el pie las anuncia.
