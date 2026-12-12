# UX-02 · Índice agrupado, plantilla de ayuda y `help TEMA`

Rama `al/ux-02-index`, worktree `C:/Users/alber/orca/alicante-cli-wt/ux-02-index`, base `dev` con CORE-01 dentro.
Dueño de superficie: `internal/cli/`, `cmd/alicante/`, `go.mod`, `go.sum`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| UX-02 | Índice agrupado (grupos de cobra, plantilla de ayuda propia, `help TEMA`), `alicante` sin argumentos fuera de terminal | Golden del índice; test de comando visible sin grupo |»

**S2.** ARRANQUE §5.4, verbatim: «**Índice agrupado (UX-02).** Es lo primero que se ve: en la pantalla de inicio de la TUI y en `alicante`, `alicante --help` y `alicante help` fuera de ella. Cobra tiene grupos de comandos (`AddGroup`/`GroupID`); se usan con una plantilla de ayuda propia:»

**S3.** ARRANQUE §5.4, verbatim (bloque del índice):

```
ALICANTE-CLI · el Ayuntamiento de Alicante desde la terminal       v0.1.0

  CITAS Y TRÁMITES
    1  cita        Cita previa: huecos, reservar, anular
    2  tramites    Catálogo de trámites y fichas
    3  tramitar    Hacer un trámite con navegador (tú te identificas y firmas)
    4  acceder     Enlaces a tu carpeta ciudadana

  NORMATIVA Y PUBLICACIONES
    5  normativa   Ordenanzas, reglamentos y ordenanzas fiscales
    6  urbanismo   Normativa urbanística y criterios
    7  edictos     Tablón de anuncios y edictos
    8  boletin     BOP, BOE y DOGV del Ayuntamiento

  EMPLEO PÚBLICO
    9  oposiciones Convocatorias, estados y listas
   10  bolsas      Bolsas de empleo temporal

  VIVIENDA
   11  vivienda    Censo, programas, promociones y convocatorias

  DEPORTES
   12  calendario  Fechas de preinscripción, sorteo y matrícula
   13  cursos      Natación y actividades por edad e instalación
   14  pista       Pista de atletismo: abierta ahora, horario, abonos
   15  reservar    Pistas, abonos e inscripciones (tu cuenta)
   16  escolar     Deporte Escolar: calendarios y clasificaciones
   17  entidades   Reservas de temporada, eventos, campus, subvenciones

  AYUNTAMIENTO Y DINERO PÚBLICO
   18  pleno       Próximo pleno y órdenes del día
   19  contratos   Licitaciones (PLACSP)
   20  subvenciones Convocatorias (BDNS)
   21  presupuesto Presupuesto y modificaciones
   22  tributos    Calendario del contribuyente
   23  plazo       Días inhábiles y cómputo de plazos

  CIUDAD
   24  bus · tram · parking · aire · playas

  VIDA DIARIA
   25  farmacias   Farmacias de guardia ahora
   26  reciclaje   Ecopuntos, ecoparques y enseres
   27  agua        Cortes de agua programados
   28  zbe         Zona de Bajas Emisiones
   29  grua        Grúa y depósito de vehículos
   30  equipamientos Bibliotecas, mercados, oficinas: horarios
   31  calle · objetos-perdidos · aviso

  HERRAMIENTAS
       buscar · vigilar · doctor · mcp · skills · schema

  /  buscar en todo       ?  ayuda       q  salir
```

**S4.** ARRANQUE §5.4, verbatim: «Los números son atajos en la TUI (como `1`-`4` en trafico-cli) y el orden es fijo: un test compara el índice con su golden y falla si un comando visible no está en ningún grupo (P-14).»

**S5.** ARRANQUE §5.4, verbatim: «Cada grupo tiene su pantalla en la TUI con sus subcomandos y una frase de qué hace cada uno, como las descripciones del menú de trafico-cli.» — la pantalla es TUI-01; aquí solo se fija el grupo y la frase corta que la TUI consumirá.

**S6.** ARRANQUE §5.4, verbatim: «Los nombres del índice son los alias en español; los comandos en inglés funcionan igual (D-01).»

**S7.** ARRANQUE §3 P-14, verbatim: «**Se usa sin leer el manual.** Cada comando tiene salida legible pensada para leerse (no un volcado de JSON), aparece en el índice de su grupo y se encuentra con el buscador. Si no está en el índice, no está terminado.»

**S8.** ARRANQUE §5.1, verbatim: «| `help [TEMA]` | `ayuda` | Índice agrupado y guías por tema (`alicante help citas`) |»

**S9.** ARRANQUE §5.1, verbatim: «| *(sin argumentos)* | | En una terminal abre la interfaz (5.4). En una tubería, para un agente o en CI imprime el índice agrupado |»

**S10.** AGENTS.md §5.1, verbatim: «Todo comando visible está en un grupo del índice; el índice y la ayuda coinciden con su golden | `internal/cli/help_test.go`»

**S11.** AGENTS.md §5.1, verbatim: «Banner y color solo con terminal en stdin y stdout; nunca con `--json`, en tubería o en CI; `NO_COLOR` y `ALICANTE_NO_BANNER` respetados | `internal/tui/banner_test.go` + test punta a punta» — el banner es UX-01; aquí solo la regla de que fuera de terminal no hay nada de eso.

**S12.** ARRANQUE §5.2, verbatim: «`--json`, `--jsonl`, `--limit`, `--since`, `--until`, `--grep` (texto plano, sin regex por defecto), `--refresh` (ignora caché), `--offline` (solo caché e índice), `--lang es|va` (D-09), `--quiet`.»

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S2, S4, S6, S7, S10, S12 | Árbol de cobra con un grupo por sección del índice, comando por entrada con su alias en español, descripción corta y `GroupID`; flags comunes persistentes de §5.2 | pendiente |
| T2 | S2, S3, S4 | Plantilla de ayuda propia que imprime el índice agrupado tal como el bloque de S3, con la versión y el ancho de terminación correctos | pendiente |
| T3 | S8 | `help TEMA` (alias `ayuda`): guía por tema (`citas`, `normativa`, `empleo`, `vivienda`, `deportes`, `dinero`, `ciudad`, `vida-diaria`, `herramientas`) y error de uso que lista los temas válidos con código 2 | pendiente |
| T4 | S9, S11 | `alicante` sin argumentos: fuera de terminal imprime el índice agrupado y sale con 0; en terminal, sin TUI todavía, tampoco imprime banner ni color (la TUI es UX-01) | pendiente |
| T5 | S1, S4, S10 | `internal/cli/help_test.go`: golden del índice, golden de `--help` por grupo, y test que falla si un comando visible no está en ningún grupo | pendiente |

## Log

- **L1** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L2** (petición del humano, verbatim): «Vamos a empezar este proyecto. Dentro tienes los dos md para que los leas. Lo primero de todo crea la rama main y push al repo remoto y como default branch, sacas dev e igual al repo y a partir de ahi empiezas a trabajar»
- **L3** (decisión): UX-02 se ejecuta después de que CORE-01 entrara en `dev`, porque la plantilla de ayuda y los errores de uso consumen `internal/output` e `internal/errs`. Va en su propio worktree porque su superficie (`internal/cli/`, `cmd/alicante/`) no la toca ninguna unidad viva.
- **L4** (restricción de esta unidad): los comandos se registran con su nombre, alias, descripción y grupo, pero **no** implementan todavía ningún caso de uso: cada uno devuelve el error de «no implementado» por la vía de `internal/errs` con el código que le corresponde, para que el índice sea real y el hueco visible. Las Olas 2 a 8 rellenan el cuerpo.
- **L5** (restricción de esta unidad): no importar `internal/app`, `internal/tui`, `internal/mcp` ni ninguna `internal/source/*`; no existen todavía y se están escribiendo en otras ramas. Solo `internal/output`, `internal/errs`, `internal/config` y `internal/model` están disponibles.
- **L6** (corrección de review UX-02, decisión para las olas que siguen): un comando del §5.1 que no está en el índice (`version`, `tui`, `holidays`, `data`, `news`, `events` y los atajos de deportes tipo `sports calendar`) o entra en el índice o vive como subcomando de un comando del índice. La ola que lo implementa decide cuál de las dos; pero la trampa queda escrita: nunca puede quedar como comando suelto sin grupo, porque P-14 (`TestEveryVisibleCommandHasGroupAndIndexRow`) lo falla.
