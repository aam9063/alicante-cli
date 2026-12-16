# DEP-07 · review

Las vigilancias de deportes: se activan `sports-window` (ventanas de la temporada
de la página de actividades), `sports-course` (catálogo de actividades) y
`sports-grant` (líneas del hub de subvenciones y filas de subvención del listado);
`sports-school` sigue en `Pending` porque su fuente da 429 y DEP-05 está bloqueada.
Rama `al/dep-07`, worktree `alicante-cli-wt/dep-07`, ola 5C (deportes).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con los dos motores de `pdftext` (con `pdftotext` y sin él). Una
ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez verificó ejecutando: `check.sh` en verde
(gofmt, vet, staticcheck, govulncheck, tests, archtest, goldens, TUI smoke,
lint_comments, scan_pii, check_legal, check_feature_map, check_pdf_engine sin
`pdftotext`); los tests nuevos pasan con `pdftotext` y sin él; las sondas solo
tocan `httptest` en `127.0.0.1`; `kind.go` mantiene los 20 tipos con sus intervalos
y `sports-school` en `Pending`; la ayuda de `watch` coincide con el código; los
hechos de las capturas son los servidos (6 ventanas, 9 líneas del hub).

## Hallazgos

- **JD-A-001 · alto · la promesa «una actividad nueva es un id nuevo para el
  motor» era falsa.** El motor compara **solo el ancla (`entries[0]`)** y el
  catálogo conserva el orden del documento: un curso nuevo añadido al final de la
  tabla nunca es `entries[0]` y nunca entregaba. *Corregido:* cada sonda antepone
  una **entrada resumen** (tamaño y hash de los pares id|estado ordenados del
  conjunto filtrado), que cubre cualquier alta, baja o cambio en cualquier posición
  porque cambia la huella de `entries[0]`; comentarios y L2 de la tarea corregidos;
  test de motor (`TestWatchRunSportsDigestDeliversAMidListChange`) que añade una
  actividad en medio de la lista y exige el evento.

- **JD-A-002 · medio · `sports-window` perdía la fecha de cierre.** La huella es
  id+estado+día+título y el estado era el tipo constante: mover solo el `To` no
  entregaba. *Corregido:* el estado de cada ventana lleva su tramo (`kind from →
  to`), con test que exige tramos en los estados.

- **JD-A-003 · medio · las líneas del hub no eran ancla jamás** (sin día, la
  ordenación las deja detrás de cualquier fila con fecha). *Corregido:* el resumen
  delante las cubre.

- **JD-A-004 · bajo · `+8` de capacidad con nueve líneas del hub.** *Corregido:*
  `+9`.

- **JD-A-005 · bajo · `sportsWindowDay` también fecha cierres de trámite.**
  *Corregido:* renombrada a `sportsDayOf` con el comentario ajustado.

- **JD-A-006 · bajo · comentario de `kind_test.go`.** Se actualizó al habla de los
  tipos servidos (incluidos `track` y los tres de deportes).
