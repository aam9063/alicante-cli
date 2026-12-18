# TUI-03 · review

El buscador de la TUI sobre todos los índices: la tecla `/` abre una caja de
búsqueda real que consulta el mismo caso de uso `internal/app.Search` que
`alicante search` y la herramienta MCP `search`, pinta los resultados agrupados
por tipo con las etiquetas en español de la CLI y abre en `enter` la pantalla de
detalle o el resumen con el comando literal. Rama `al/tui-03`, worktree
`alicante-cli-wt/tui-03`, ola 8. Commits `c8afda3` (tarea), `86ab446` (ronda de
correcciones) y el de la documentación.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con sondas propias `-overlay` sobre el árbol y `XDG_DATA_HOME`
temporal. Dos rondas.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda encontró un defecto **medio** real: **Backspace no borraba** en la caja de
búsqueda (bubbletea manda `KeyBackspace` con `Runes` vacío y `KeyCtrlH` para
0x08, así que la rama `'\b'` era código muerto y una consulta mal escrita solo
se arreglaba con `esc` y reescribir), y dos bajos: reabrir `/` tras `esc`
mostraba la respuesta anterior con `enter` abriendo un acierto viejo, y la
proyección de comandos de la TUI difería de la de la CLI en las filas de varias
claves (sin descripción y solo la primera clave). La ronda de correcciones los
cerró con tests cuyo RED reprodujo el re-juez contra el código anterior: borrar
por runa completa en `backspace` y `ctrl+h` (probado con multibyte `añó·x`),
`openSearch` limpia la respuesta conservando la consulta editable, `?` se
escribe en la caja, y `commandIndexOf` emite una entrada por clave visible con
la descripción de la fila y las claves como alias. La re-judgment verificó los
seis hallazgos en ámbito como cerrados y con test; los dos nuevos son solo de
honestidad documental (un LOW: el texto de la tarea y el comentario del código
insinuaban recuentos de aciertos idénticos a la CLI, cuando la CLI da un acierto
por fila de varias claves y la TUI uno por clave; y un NIT de redacción del
comentario de `openSearch`), corregidos antes del PR.

Verificación tras la ronda: `gofmt -l internal/ cmd/` limpio, `go vet` y
`staticcheck` limpios en `internal/tui`, `go test ./internal/tui/...
./internal/app/... ./internal/archtest/... -count=1` en verde, `make tui-smoke`
en verde, `scripts/lint_comments.sh` y `scripts/scan_pii.sh` OK, `bash
scripts/check.sh > check.log 2>&1; echo EXIT=$?` → **EXIT=0** (9m 3s; el primer
gate de la tarea también salió verde). Los tests nuevos usan `XDG_DATA_HOME`
temporal y fixtures, sin red; el directorio real de datos del dueño no se tocó
por esta tarea. Deuda pre-existente señalada, fuera de este PR: `TestZbe*` en
`internal/app` resuelve el directorio real de datos (está en `dev`).

## Hallazgos

- **JD-A-001 · medio · `internal/tui/search.go`.** Backspace no borraba un
  carácter: `editQuery` solo recortaba con `runes[0] == '\b'`, pero bubbletea
  manda `KeyBackspace` con `Runes` vacío y `KeyCtrlH` para 0x08. *Corregido:*
  la rama de `backspace`/`ctrl+h` borra la última runa directamente (con guarda
  de longitud) y `editQuery` desaparece; test con `citax` y ambas formas más
  sonda multibyte.

- **JD-A-002 · bajo · `internal/tui/search.go` (`openSearch`).** Reabrir `/`
  tras `esc` mostraba los aciertos anteriores (`submitted` seguía a `true`) y
  `enter` abría un acierto viejo. *Corregido:* `openSearch` reinicia
  `submitted`/`searching`/`searchErr` y conserva la consulta editable en la
  caja; test de reabrir y comprobar que la caja aparece y no se abre nada.

- **JD-A-006 · nit · `internal/tui/home.go`.** `?` dentro de la caja abría la
  ayuda en vez de escribirse en la consulta. *Corregido:* `?` pasa por
  `searchKey` cuando la vista es la búsqueda, como `q`; test.

- **JD-A-007 · bajo · `internal/tui/search.go` (`commandIndexOf`).** La
  proyección de comandos omitía la descripción y las claves segunda y siguientes
  de las filas de varias claves, así que palabras que solo están en la
  descripción o claves como «aire» no encontraban la fila en la TUI. *Corregido:*
  una entrada por clave visible con la descripción de la fila y todas las claves
  como alias; tests de palabra de descripción («huecos») y segunda clave
  («aire»).

- **JD-A-005 · nit · `odd/tasks/TUI-03-buscador.md` (L3).** La frase sobre el
  vocabulario de ámbitos del caso de uso era falsa (`procedures`, `jobs`,
  `notices` y `council` sí están en el vocabulario y responden con el aviso
  honesto «Sin índice todavía»; solo los valores de fuera son error de uso).
  *Corregido:* L3 corregida y L4 con la ronda.

- **JD-A-004 · nit · `cmd/alicante/screens.go`.** El comentario decía que
  `internal/tui` no puede importar `internal/app`; la regla de archtest sí lo
  admite (solo `internal/source` está vetado). *Corregido:* comentario al día.

- **JD-A-003 · bajo, pre-existente en `dev`, fuera de este PR · `internal/app/zbe_test.go`.**
  `TestZbe*` con índice nil resuelve y crea el directorio real de datos del
  dueño. *No se toca aquí:* anotado como seguimiento.

### Ronda 2 (re-judgment)

- **JD-A-001, 002, 004, 005, 006, 007:** cerrados en código y con test cuyo
  RED reproduce el re-juez contra el código previo. Nuevos: JD-A-R2-001 (LOW,
  honestidad: multiplicidad de aciertos por clave frente a la CLI) y
  JD-A-R2-002 (NIT, redacción del comentario de `openSearch`), corregidos en
  documentación tras la re-judgment.
