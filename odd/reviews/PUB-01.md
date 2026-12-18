# Review PUB-01

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor, solo lectura) sobre `origin/dev...al/ola2-pub-01`, más la ronda de
correcciones que el escritor aplicó después y la verificación del parche.

## Alcance

`internal/source/web/` (cliente de `httpx` con allowlist, parser del listado de
noticias y parser de la agenda), `internal/app/news.go` (`News` y `Events`),
`internal/cli/news.go` (filas `news`/`noticias` y `events`/`agenda`),
`internal/model/news.go`, `schemas/news_item.json` y `schemas/event.json`,
goldens, Feature Map, fila legal `SRC-NEWS` y el `fix(cli)` del reloj de los
tests de horizonte (`ba7fe88`, ajeno a la tarea y separado por eso).

Specs revisadas: S1–S7 y las tareas T1–T3 y T5 de
`odd/tasks/PUB-01-news-events.md`. Todo se verifica contra las capturas de
`testdata/sede/` servidas en loopback: ningún test del PR toca la red real.

## Verificación ejecutada

- `go test ./...` → exit 0 (incluido `internal/archtest`).
- `bash scripts/check.sh` → `check: OK` (gofmt, build, vet, staticcheck,
  govulncheck, tests, arquitectura, `lint_comments`, `scan_pii` con su
  self-test, `check_legal`, `check_feature_map`, goldens).
- `go test ./internal/source/web/ -v` → 13 tests PASS; `go test ./internal/app/`
  y `go test ./internal/cli/` → ok.
- Binario real contra las capturas servidas en loopback: `noticias --limit 3`,
  `noticias -n 2 --json`, `agenda --limit 2`, `agenda --from 2026-12-01 --to
  2026-12-31 --json`, `noticias --offline` (exit 2), `agenda --json --jsonl`
  (exit 2). La ejecución del binario es lo que destapó el defecto de los eventos
  de fecha única, que los tests no cubrían todavía.
- Lectura completa de `client.go`, `parse_news.go`, `parse_agenda.go`,
  `internal/app/news.go`, `internal/cli/news.go`, sus tests, los dos esquemas,
  los goldens, el Feature Map y la fila legal.

## Hallazgos

**Bloqueador (resuelto).**

1. **S2 incumplida en su parte literal.** §5.1 promete `news [-n]` y
   `events [--from] [--to]`; la primera entrega solo aceptaba los comunes de
   §5.2 (`--limit`, `--since`, `--until`), observado con el binario
   (`unknown shorthand flag: 'n'`, `unknown flag: --from`).
   **Corregido** en `fix(news)`: `-n` es el recuento y `--from`/`--to` son la
   misma ventana que `--since`/`--until`; pedir las dos formas a la vez es error
   de uso, nunca una elección silenciosa. `TestNewsAndEventsAcceptTheSpecFlags`
   lo fija.

**Advertencias.**

2. **Consejo equivocado tras truncar el recorrido.** Una página posterior que no
   se podía leer se tragaba en silencio y el `meta.notice` seguía aconsejando
   «sube --limit», que no es la cura de un 403/429. **Corregido**: `NewsFeed`
   marca `Truncated`, se conserva lo ya leído y el aviso dice que la lectura se
   detuvo y que se reintente más tarde (`TestFetchNewsReportsATruncatedWalk`,
   `TestNewsNoticeSaysWhenTheWalkStoppedEarly`).
3. **`Crawl-delay: 10` firmado y no implementado.** La fila legal de `SRC-NEWS`
   nombra el `Crawl-delay: 10` del portal como condición. **Corregido**: el
   recorrido paginado espera `PageDelay = 10 s` entre peticiones
   (`TestFetchNewsWaitsTheCrawlDelayBetweenPages`), y las pruebas que no son
   sobre la espera la silencian para no dormir diez segundos.
4. **Ordenación de eventos sin fecha.** El comparador no llevaba al final los
   eventos sin `starts_at` y dejaba sin ordenar los fechados intercalados.
   **Corregido** (`TestEventsWithoutDatesKeepTheDatedOnesSorted`).
5. **Asierto tautológico de zona.** El test comparaba
   `PublishedAt.Location()` con `model.Madrid()`; nunca podía fallar.
   **Corregido**: el test fija el desfase (`2026-12-10T00:00:00+01:00`), que es
   lo observable.

**Aceptadas como decisión documentada (sin cambio de código).**

6. **`raw_*` en noticias y agenda.** P-04 pide conservar el texto original en
   `raw_*`, y §4 de ARRANQUE no define fila de modelo para estas dos entidades,
   así que no hay campo raw que copiar; el parser des-escapa entidades HTML y no
   guarda el texto con entidades. Se documenta como **hueco de charter**: dar
   fila a `NewsItem`/`Event` en §4 (con o sin `raw_*`) es un cambio de ARRANQUE y
   le toca al responsable.
7. **`pagesFor` fija 32 filas por página.** Depende del tamaño de página que la
   captura muestra; si el portal lo cambia, el mapeo de `--limit` a páginas se
   desvía, pero el `meta.notice` sigue diciendo la profundidad real leída.
   Aceptado como coste conocido y anotado en el Feature Map.
8. **Firma de `SRC-NEWS` delegada.** La celda la firma el agente por instrucción
   expresa del responsable en el chat («no puedo firmar ahora, hazlo tu»), queda
   citada en la propia celda y marcada como revocable. AGENTS.md prohíbe al
   agente firmar por su cuenta; aquí hay delegación explícita, y el responsable
   puede revocarla editando la fila.

## Veredicto

**Aprobada.** El bloqueador y las cuatro advertencias accionables están
corregidos en la rama y cubiertos por tests que fallaban antes del parche; la
suite completa y el gate del repositorio quedan en verde. Las tres cuestiones
restantes son decisiones de charter o costes aceptados y documentados, no
defectos del cambio.

Riesgo del cambio: **item 3** de la rúbrica (añade dos comandos públicos, sus
flags y dos esquemas JSON que otros consumidores leen). Verificado por el gate
del repositorio y por esta revisión independiente; la revisión nativa del
proveedor no llegó a ejecutarse (`assess` no supo construir el candidato sobre
un rango ya commiteado), así que no sustituye a esta.
