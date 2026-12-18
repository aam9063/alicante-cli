# Pantallas TUI pendientes (TUI-04..)

Rama `al/tui-04` desde `dev` (5bc5669) · ampliar la TUI de la 0.1.0 para que las
filas del índice que hoy dicen «Todavía no hay pantalla para esta fila» tengan
su pantalla de lectura, con el patrón `screenLoader` + tests, por PRs atómicos.
No se añaden escrituras ni capacidades nuevas a la interfaz.

## Specs

- **S1** — Orden y selección del dueño (2026-12-18), verbatim:
  > pues venga a trabajar, que mas cosas faltan?
  > Pantallas TUI que faltan — Empezar por un grupo concreto (p. ej. boletín/noticias/agenda); patrón screenLoader + teatest, por PRs atómicos.

- **S2** — Síntoma que motivó la tarea (dueño, 2026-12-18), verbatim:
  > muchas partes me dice que no tiene pantalla, que pasa?

- **S3** — Arquitectura de la TUI y restricciones duras aplicables (docs/feature-map.md y AGENTS.md §5.1), verbatim:
  > El índice vive en `internal/cli/index.go` y cruza a la TUI por la raíz de composición (`cmd/alicante`), porque `cli`, `mcp` y `tui` no se importan entre sí (AGENTS.md §5.1).
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

- **S4** — Contrato de honestidad de las fuentes (AGENTS.md §0 y §4), verbatim:
  > Nunca afirmes una causa sin evidencia del código que has leído y del comportamiento que has observado.
  > Un endpoint, un campo o un estado de una web del Ayuntamiento que no esté en `docs/sources.md` no existe para ti hasta que lo captures y lo documentes.

- **S5** — Límites del dueño (2026-12-18), verbatim:
  > LÍMITES: nada inventado; no toques main fuera de esta release; no --force sin autorización; no toques la firma de docs/legal.md; gate con `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` (nunca | tail; restaurar check.log con `git checkout dev -- check.log`).

## Tasks

- TUI-04 · S1–S5 · escritor `gentle-ai-worker` · NORMATIVA Y PUBLICACIONES: pantallas TUI de `urbanismo`, `boletin`, `noticias` y `agenda` en `cmd/alicante/screens.go` (lectura vía `internal/app`, `metaNote`, estados vacíos y notice honestos, sin escrituras), tests en `cmd/alicante/screens_test.go` con fuentes falsas (sin red), `docs/feature-map.md` al día (filas «Pantalla TUI»), gate completo y review adversarial · commit: 346a2d7
- TUI-05 · S1–S5 · EMPLEO PÚBLICO: pantalla TUI de `bolsas` (pools) · commit: 2e928f4
- TUI-06 · S1–S5 · VIVIENDA: pantalla TUI de `vivienda` (programs/requirements/census/calls/promotions en lo que el loader permita) · commit: (pendiente)
- TUI-07 · S1–S5 · DEPORTES: pantallas TUI de `calendario`, `cursos`, `pista`, `entidades`, `instalaciones`, `cuenta`, `natacion`, `precios`, `devoluciones` (las que tengan caso de uso en `internal/app`; `reservar`/`escolar` si siguen pendientes, no) · commit: (pendiente)
- TUI-08 · S1–S6 · AYUNTAMIENTO Y DINERO PÚBLICO: `pleno`, `contratos`, `subvenciones`, `presupuesto`, `tributos`, `plazo`, `inhabiles` · commit: (pendiente)
- TUI-09 · S1–S5 · CIUDAD: `bus`, `tram`, `aire`, `playas` (`parking` pendiente de MOV-03, no) · commit: (pendiente)
- TUI-10 · S1–S5 · VIDA DIARIA: `farmacias`, `reciclaje`, `agua`, `zbe`, `grua`, `equipamientos`, `calle`, `objetos-perdidos`, `aviso` · commit: (pendiente)
- TUI-11 · S1–S5 · CITAS Y TRÁMITES: `acceder` (handoff de la carpeta ciudadana) · commit: (pendiente)

## Log

L1 (orden del dueño, 2026-12-18, verbatim):
> pues venga a trabajar, que mas cosas faltan?

Y al ofrecerle el mapa de pendientes eligió:
> Pantallas TUI que faltan

con la descripción de la opción:
> Empezar por un grupo concreto (p. ej. boletín/noticias/agenda); patrón screenLoader + teatest, por PRs atómicos.

L2 (síntoma reportado por el dueño, 2026-12-18, verbatim):
> muchas partes me dice que no tiene pantalla, que pasa?

Diagnóstico del agente: la TUI de la 0.1.0 solo instala pantallas para `cita`, `tramites`, `tramitar`, `normativa`, `oposiciones` y `edictos` (cmd/alicante/screens.go); el resto de filas usa `usageView` («Todavía no hay pantalla para esta fila; esta es su línea de uso»). Esta feature cubre las que faltan por grupos, empezando por `urbanismo`, `boletin`, `noticias` y `agenda`.

L3 (decisión técnica del agente, 2026-12-18): primer PR = TUI-04, el grupo NORMATIVA Y PUBLICACIONES completo (las cuatro filas que aún no tienen pantalla). Las pantallas son de solo lectura, leen por los casos de uso de `internal/app` a través de `screenLoader` (sin que `internal/tui` importe fuentes ni cli), renderizan los mismos hechos que el CLI con `metaNote` y `meta.notice` si lo hay, con estados vacíos honestos y sin inventar datos. `noticias` y `agenda` comparten fila del índice; sus claves de loader son las del índice (`noticias`, `agenda`) y se llega a ambas por el buscador `/` además de la fila. Los tests usan fuentes falsas inyectadas con las opciones `With*Source` de `internal/app` y no tocan la red.

L4 (evidencia observada al cierre de TUI-04, 2026-12-18): pantallas de `urbanismo`, `boletin`, `noticias` y `agenda` implementadas en `cmd/alicante/screens.go` (loader por clave, solo lectura vía `internal/app`, `metaNote`/`meta.notice`, estados vacíos honestos) con `cmd/alicante/screens_test.go` (13 tests nuevos con fuentes falsas inyectadas; RED previo en los cuatro comandos y GREEN; `TestScreenLoaderKeepsTheExistingScreens` fija las cinco pantallas previas y el mensaje de clave no mapeada). `docs/feature-map.md` al día (cuatro filas «Pantalla TUI» y la fila `access` a TUI-11). Review adversarial `jd-judge-a` en dos rondas (`odd/reviews/TUI-04.md`): JD-A-001 (MEDIUM) corregido con `TestUrbanismoScreenCannotResolveFichaWithoutSlug` y mutation check; JD-A-003 (NIT) corregido; JD-A-002 (LOW, espejos de helpers no exportados de `internal/cli`) queda como residual anotado y fuera de alcance. Gate del padre `bash scripts/check.sh > check.log 2>&1` → EXIT=0 (11m49s antes de correcciones; 9m20s final) y `check.log` restaurado con `git checkout dev -- check.log`. `internal/tui`, `docs/legal.md` y `docs/ARRANQUE.md` sin tocar.

L5 (evidencia observada al cierre de TUI-05, 2026-12-18): pantalla de `bolsas` implementada en `cmd/alicante/screens.go` (`poolList` vía `app.JobPools` con `Limit: listLimit`; cabecera, título numerado, convocatoria/grupo/turno, acceso/estado, ficha y documentos, `metaNote`, estado vacío honesto, hojas sin detalle inventado) con 5 tests nuevos en `cmd/alicante/screens_test.go` (`fakePools` por `app.WithPoolsSource`, sin red; RED previo con «todavía no tiene pantalla» y GREEN) y `docs/feature-map.md` al día. Review adversarial `jd-judge-a` en dos rondas (`odd/reviews/TUI-05.md`): JD-A-001 (LOW, nil guards sin cubrir) corregido con `TestBolsasScreenRendersDashForAbsentFieldsAndEmptyDocumentURL` y mutation check de las cuatro guardas; JD-A-002 (NIT, rama `Meta.Notice` inalcanzable hoy) corregido en docs; JD-A-003 (NIT, espaciado `%d` vs `%2d`) corroborado sin cambio por ser patrón de la casa; espejos de helpers de `internal/cli` quedan como residual. Gate del padre `bash scripts/check.sh > check.log 2>&1` → EXIT=0 (7m27s antes de correcciones; 7m25s final); `check.log` restaurado con `git checkout dev -- check.log`. `internal/tui`, `docs/legal.md` y `docs/ARRANQUE.md` sin tocar.

L6 (evidencia observada al cierre de TUI-06, 2026-12-18): pantallas de `vivienda` implementadas en `cmd/alicante/screens.go` (menú con Programas + requisitos citados por `HousingRequirements`, Censo como handoff con recordatorio sin fecha de alta, Convocatorias con cruce BDNS/Bono/DOGV y Promociones curadas con `status_date` y evidencias con URL; `metaNote`/`Meta.Notice`, estados vacíos honestos, sin inventar datos, restricciones duras de vivienda respetadas y testeadas: sin «cumples»/«tienes derecho», sin pedir ni guardar datos personales; `oneLine` pliega saltos interiores como el CLI) con tests en `cmd/alicante/screens_test.go` (fakes de vivienda/subvenciones, sin red; RED previo con «todavía no tiene pantalla» y GREEN) y `docs/feature-map.md` al día. Review adversarial `jd-judge-a` en dos rondas (`odd/reviews/TUI-06.md`): JD-A-001 (LOW, saltos de línea en convocatorias) y JD-A-002 (LOW, rama con fecha del recordatorio) corregidos; JD-A-003/004 (NIT, frases singulares y tres ramas de render) cubiertos con tests; espejos de helpers de `internal/cli` quedan como residual. Gate del padre `bash scripts/check.sh > check.log 2>&1` → EXIT=0 (7m22s antes de correcciones; 7m17s final); `check.log` restaurado con `git checkout dev -- check.log`. `internal/tui`, `docs/legal.md` y `docs/ARRANQUE.md` sin tocar.
