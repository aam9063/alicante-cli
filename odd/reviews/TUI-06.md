# TUI-06 · review

Pantallas TUI de solo lectura para la fila `vivienda` (VIVIENDA, atajo 11):
`vivienda` abre un menú con las cuatro sub-vistas que los casos de uso de
`internal/app` soportan sin entrada libre — **Programas** (listado con la
página citada y handoff; cada programa abre sus **requisitos** cláusula a
cláusula por `HousingRequirements`), **Censo** (handoff de las cinco fichas y
recordatorio de renovación; nunca pasa fecha de alta), **Convocatorias**
(cruce BDNS/Bono/DOGV con estado aritmético, ventana, cuantía, condiciones,
canales, bases, evidencias y procedencia) y **Promociones** (estado curado con
`status_date`, régimen/barrio y cada evidencia con su URL y su frase). Se
renderizan los mismos hechos que la salida legible del CLI con `metaNote` y
`Meta.Notice`, estados vacíos honestos, sin inventar datos y sin escrituras.
Restricciones duras de vivienda verificadas por la review y los tests: no se
piden ni guardan ingresos, unidad de convivencia ni situación de la persona;
ninguna salida dice «cumples» ni «tienes derecho»; cada estado de promoción
lleva `status_date` y al menos una evidencia con URL. Tests nuevos en
`cmd/alicante/screens_test.go` con fuentes falsas de vivienda/subvenciones
(sin red). `docs/feature-map.md` actualizado (fila «Pantalla TUI» de
`vivienda`). `internal/tui` sin tocar. Rama `al/tui-06` desde `dev`
(`86cab02`). Diff ~1340 líneas (740+ de tests); la review consideró el tamaño
cohesivo (un grupo del índice) y no recomendó dividirlo.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), dos rondas (la segunda de re-judgment tras las correcciones).
Gate del padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (7m 22s
antes de la ronda de correcciones; 7m 17s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH; la primera
ronda encontró dos LOW y dos NIT, todos corregidos y verificados en la ronda 2.
Las restricciones duras de vivienda y la fidelidad con los renderers del CLI
quedaron verificadas línea a línea.

## Hallazgos

- **JD-A-001 (LOW, corregido)** — El render TUI de convocatorias no plegaba
  saltos de línea interiores en `call.Title`, `call.Organ` ni la cuantía,
  mientras el CLI aplica `oneLine` (BDNS/DOGV pueden publicar títulos
  partidos). Se añadió `oneLine` (mismo comportamiento que
  `internal/cli/contracts.go`) y se aplicó en los tres puntos;
  `TestViviendaCallsScreenFoldsInteriorLineBreaks` fija que las líneas salen
  en una sola y sin `\r`/`\n`; mutation check del worker (sin el plegado el
  test falla) y restauración sin residuo.
- **JD-A-002 (LOW, corregido)** — La rama con fecha de
  `housingCensusReminderLines` no se ejercitaba. Se añadió
  `TestViviendaCensusReminderLinesCoverFallbackAndDateClauses` con los tres
  subcasos (regla publicada, `Adjusted=true`, `Future=true`) con la redacción
  exacta del CLI.
- **JD-A-003 (NIT, corregido)** — `TestViviendaCountHelpersSingular` fija las
  frases singulares (`1 programa`, `1 trámite`, `1 convocatoria`,
  `1 promoción`).
- **JD-A-004 (NIT, corregido)** —
  `TestViviendaCallAndPromotionHelpersRenderTheUntestedBranches` cubre
  `housingCallWindow` con solo `OpenTo` (`— → …`), `housingCallStatusDate`
  vacío (`sin fecha`) y `housingPromotionDates` con dateline distinto
  (`meta X, texto Y`).

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (`housingProgramsCount`,
  `housingCensusCount`, `oneLine`, etiquetas y fechas), misma deuda que
  TUI-04/TUI-05 JD-A-002.
- La línea de fallback del recordatorio del censo cita `--inscription-date`,
  flag que la TUI no puede pasar; es la redacción literal del CLI y remite al
  comando, manteniendo fidelidad.

## Verificación observada

- RED del worker: 11 tests de `vivienda` fallaban con «todavía no tiene
  pantalla»; GREEN: 13 tests iniciales + 4 de la ronda de correcciones en
  verde, incluidos los de restricciones duras (sin «cumples»/«tienes
  derecho»; `status_date` + evidencia con URL) y los de estados vacíos.
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` y `staticcheck
  ./cmd/alicante/...` ok; `go test ./cmd/alicante/... ./internal/tui/...
  ./internal/archtest/... -count=1` ok.
- Re-judgment ronda 2: JD-A-001..004 verificados, redacción del CLI coincidente
  y sin hallazgos nuevos ni residuo.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
