# TUI-04 · review

Pantallas TUI de solo lectura para el grupo NORMATIVA Y PUBLICACIONES que
faltaban en la 0.1.0: `urbanismo` (listado + ficha por `UrbanShow`), `boletin`
(menú BOE/DOGV/BOP con los anuncios del día por defecto), `noticias` (listado
del portal con su aviso de profundidad) y `agenda` (eventos con fechas,
categoría, descripción y enlace). Se añaden al `screenLoader` de
`cmd/alicante/screens.go` con el patrón existente (solo lectura vía
`internal/app`, `metaNote` y `meta.notice` cuando existe, estados vacíos
honestos, sin inventar datos, sin escrituras). Tests nuevos en
`cmd/alicante/screens_test.go` con fuentes falsas inyectadas por las opciones
`With*Source` (sin red), más un test que fija que las pantallas previas
(`cita`, `tramites`, `normativa`, `oposiciones`, `edictos`) siguen cargando y
el mensaje de clave no mapeada. `docs/feature-map.md` actualizado (filas
«Pantalla TUI» de los cuatro comandos y la fila `access`, que pasa a decir que
su pantalla llega con TUI-11). `internal/tui` no se tocó. Rama `al/tui-04`
desde `dev` (`5bc5669`).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), dos rondas (la segunda de re-judgment tras las correcciones).
Gate del padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (11m 49s
antes de la ronda de correcciones; repetido antes del PR).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** La revisión adversarial
encontró un defecto material medio y dos nimiedades; no hay BLOCKER/CRITICAL.

## Hallazgos

Los hallazgos corregidos y verificados en la ronda 2:

- **JD-A-001 (MEDIUM, corregido)** — `cmd/alicante/screens_test.go` tenía un
  comentario que nombraba un test inexistente
  (`TestUrbanismoScreenCannotResolveFichaWithoutSlug`) y la regla de `urbanList`
  que deja como hoja una fila sin slug (`Next == nil`) no la fijaba ningún test:
  todos los fixtures llevaban slug. Se añadió
  `TestUrbanismoScreenCannotResolveFichaWithoutSlug` (fila con `Slug: ""`,
  `id = "urban-"` pasa el prefijo con slug vacío, `loadKey` por `urbanismo`,
  `Next == nil`) y se comprobó con mutation check: con la guarda cambiada a
  `... || true` el test falla el leaf; restaurada, verde. Comentarios corregidos.
- **JD-A-003 (NIT, corregido)** — `docs/feature-map.md:99` (fila `access`) decía
  «llega con TUI-01»; ahora dice «llega con TUI-11» (acceder = TUI-11 en
  `odd/tasks/tui-missing-screens.md`).

## Residuales anotados (no bloqueantes)

- **JD-A-002 (LOW)** — TUI-04 añade espejos de helpers de render de
  `internal/cli` no exportados (etiquetas de tipo/grupo urbanístico, fechas de
  boletín y agenda, contadores/etiquetas del boletín), siguiendo el patrón ya
  aceptado en el composition root (`spanishDay`, `jobState`, `regsReference`).
  Un cambio de palabras en `internal/cli` no rompería la TUI. Fuera del alcance
  de TUI-04; deuda candidata a un PR de refactor (exportar los helpers desde
  `internal/cli` o moverlos a un paquete hoja) junto con los espejos previos.

## Verificación observada

- RED del worker antes de implementar: 12 fallos en los 4 comandos (el loader
  respondía «todavía no tiene pantalla» para `urbanismo`, `boletin`, `noticias`,
  `agenda`); GREEN: 13 tests nuevos en `cmd/alicante` en verde, incluido
  `TestScreenLoaderKeepsTheExistingScreens` (las cinco pantallas previas y el
  mensaje de clave no mapeada).
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` ok; `staticcheck
  ./cmd/alicante/...` ok; `go test ./cmd/alicante/... -count=1`,
  `./internal/tui/...`, `./internal/archtest/...` ok.
- Re-judgment ronda 2: JD-A-001, JD-A-002 (residual) y JD-A-003 verificados;
  sin hallazgos nuevos ni resto de mutación.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
