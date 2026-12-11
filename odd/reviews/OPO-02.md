# Review OPO-02

Revisión de `jobs show YEAR/NCONV` (ficha, documentos e historial observado) sobre
`d3e681e..HEAD` en `al/opo-02`.

## Veredicto

**Apto**, con un defecto corregido en este PR y dos notas de seguimiento que no
bloquean. El defecto: el filtro de documentos excluía las listas de personas por
su forma (hoy son páginas `.php`) y no por su nombre, así que un
`lista_admitidos.pdf` habría entrado en `documents[]` contra lo que dice su
propio comentario y contra P-07. Corregido y pinzado con un test que se observó
en rojo y en verde. Las notas: `internal/app/notices.go` recibió cuatro campos
más de `App` (aditivo, fuera de la lista de ficheros del encargo pero dentro de
la ruta que la tarea T2 autoriza), y el almacén del historial abre un segundo
handle de SQLite por proceso que `App.Close()` no cierra — hoy lo cierra el CLI
con `defer a.CloseJobStore()`, y MCP-02 tendrá que hacer lo mismo.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio**, y
se dice tal cual:

- La revisión nativa de RDD no está debida: `assess` devuelve `risk: medium`,
  `reviewDue: false` (`under_budget`), `changedPaths: 13`, `changedLines: 1733`,
  con `reasons: [{executable_change: internal/app/jobs.go}]`.
- El verificador independiente no se admite: solo corre para un cambio que
  declare un ítem de riesgo alto, y este no tiene ninguno (lo peor que puede
  pasar es una ficha mal resuelta o un estado registrado de más, y ambas cosas
  se ven en la propia salida y están cubiertas por tests).

## Alcance

`internal/source/oposiciones/ficha.go` y su test, `App.Job` con el historial
observado y su almacén, el subcomando `jobs show` con sus renders, el esquema
`schemas/job_show.json`, tres goldens y el Feature Map. Fuera de alcance:
descargar o convertir documentos (S6), poblar el historial con la sección
«Historial del proceso selectivo» de la ficha (que se ignora a propósito), y la
herramienta MCP (llega con MCP-02).

## Verificación ejecutada

- `bash scripts/check.sh` → `==> check: OK` (gofmt, build, vet, staticcheck,
  govulncheck, `go test ./...`, `tui-smoke`, `lint_comments`, `scan_pii` con su
  self-test, `check_legal`, `check_feature_map`).
- `go test ./internal/source/oposiciones/ ./internal/app/ ./internal/cli/ -count=1`
  → los tres `ok`, incluidos `jobs list` de OPO-01 y el contrato de `internal/model`.
- Códigos de salida observados contra las capturas: identificador desconocido →
  `4` (`not_found`, con el sitio en el mensaje), mal formado → `2` (`usage`, con
  el formato esperado), `--offline` en `show` → `2`, como en `list`. El código
  4 es el de §6.3 para «convocatoria inexistente».
- Golden de texto leído entero: la ficha, los documentos y el historial con la
  frase que lo declara observado por este programa («El historial es lo que este
  programa ha visto en sus lecturas, con la fecha de cada observación; no es un
  dato publicado por el Ayuntamiento»). Es exactamente lo que S5 pide.
- Lectura del código con hipótesis hostiles, en las tres piezas que llevan la
  semántica: `recordJobObservation` (S5), `isDocumentLink` (S6/P-07) y
  `parseJobIdentifier` (S9), más el `ORDER BY observed_at ASC, id ASC` del
  almacén, del que depende que «la última observación» sea la última.
- `git status --short` acotado a las superficies declaradas.

## Hallazgos

**Sin bloqueos.** Uno confirmado y corregido en este PR.

1. **Las páginas con nombres de personas se excluían por forma, no por nombre.**
   *Causa confirmada.* `isDocumentLink` aceptaba `bases.php`, cualquier `.pdf` y
   las publicaciones del BOE; las listas de admitidos y excluidos de las capturas
   son `lista_*.php` y quedaban fuera *de casualidad*. Un `lista_admitidos.pdf`
   o un `notas_p1.pdf` habría entrado en `documents[]`, que es justo lo que la
   fila legal de SRC-OPO y P-07 mantienen fuera de este paquete. **Corregido**:
   la exclusión es ahora por nombre (`lista_`, `listado`, `notas_`, `tribunal`,
   `instancia`) antes de la lista blanca. *Evidencia*:
   `TestPagesOfPeopleAreNeverDocuments` falla sin la exclusión (3 casos
   aceptados que no debían) y pasa con ella; los casos positivos (bases, BOP,
   BOE) siguen entrando.

2. **`internal/app/notices.go` cambió.** *Hecho observado.* Cuatro campos
   aditivos de `App` (`jobStore`, `jobStoreOnce`, `jobStoreErr`, `jobStoreDB`)
   con su comentario, 11 líneas, porque la estructura `App` vive en ese fichero.
   Está dentro de la ruta que T2 autoriza (`internal/app/`) y no toca ninguna
   línea existente; se acepta y se deja anotado porque el encargo hablaba de
   `internal/app/jobs.go`.

3. **Dos handles de SQLite por proceso, y `Close()` no cierra el del historial.**
   *Hecho observado.* El índice de normativa y el almacén del historial abren
   cada uno su `store.DB`; el CLI cierra el segundo con
   `defer func() { _ = a.CloseJobStore() }()`. Es seguro hoy (WAL, `busy_timeout`,
   migración idempotente), pero `App.Close()` debería cerrar los dos: un proceso
   largo —el servidor MCP de MCP-01— no puede depender de que cada comando
   recuerde cerrarlo. **Seguimiento**, no bloqueo: se anota para MCP-02.

4. **El historial no deduce estados.** *Hecho observado.* La ficha trae su propia
   sección «Historial del proceso selectivo» y el paquete no la lee (el
   comentario del fichero lo dice y no hay ninguna extracción de esa sección);
   las entradas salen solo de las lecturas, con `observed_at` = el momento de la
   lectura de la ficha, truncado a segundos, y se añade una fila solo cuando el
   estado cambió respecto de la última observación guardada.

5. **`jobs show` es un subcomando oculto.** *Hecho observado y consistente*: los
   hermanos del árbol hacen lo mismo (`holidays check`, `regs show`, `regs
   search`), porque el índice agrupa comandos de primer nivel; el Feature Map sí
   documenta el subcomando y su reproducción. `check_feature_map` en verde.

## Lo que no se pudo verificar

- **La ficha real del sitio en vivo.** No se añadió test `live` ni se hizo una
  captura nueva: las ocho fichas ya capturadas en `testdata/oposiciones/ficha/`
  cubren los ocho estados del vocabulario, y los tests recorren las ocho. Una
  lectura real (una sola, sin escribir) queda como comprobación del job nocturno
  cuando toque esa fuente.
- **Una ficha con documentos en PDF de listas de personas.** No existe en las
  capturas: el caso se cubre con el test sintético del hallazgo 1, no con un
  byte real del sitio.
