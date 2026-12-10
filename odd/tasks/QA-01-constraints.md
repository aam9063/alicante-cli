# QA-01 · Restricciones duras: arquitectura, PII, comentarios, legal y feature map

Rama `al/qa-01-constraints`, worktree `C:/Users/alber/orca/alicante-cli-wt/qa-01-constraints`, base `dev`.
Dueño de superficie: `internal/archtest/`, `scripts/`, `testdata/pii/`, `Makefile`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| QA-01 | Restricciones duras de AGENTS.md §5.1: test de arquitectura, escáner de DNI en `testdata/`, test de herramientas MCP mutantes, `check_legal.sh`, `check_feature_map.sh`, `lint_comments.sh` | Cada check falla con un caso malo a propósito |»

**S2.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports)» y «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`» y «`cli`, `mcp` y `tui` solo hablan con `internal/app`» y «`internal/deadline` y `internal/model` no importan red, reloj global ni `os`».

**S3.** AGENTS.md §5.1, verbatim: «`testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check`».

**S4.** AGENTS.md §5.1, verbatim: «Comentarios que narran historia, chats o decisiones ("X dijo que nunca") están prohibidos. El contexto va en el PR o en un ADR. Permitidos: doc comments de Go, `// TODO(<ID>)` con ID del backlog, `//nolint` con motivo, avisos de formato de fuente con enlace a `docs/sources.md` | `scripts/lint_comments.sh`».

**S5.** AGENTS.md §5.1, verbatim: «Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh`».

**S6.** AGENTS.md §5.1, verbatim: «Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh`».

**S7.** AGENTS.md §5.1, verbatim: «Sin escapes de tipos: ni `interface{}`/`any` en modelos públicos, ni `//nolint` sin motivo, ni `unsafe` | `staticcheck` + `scripts/lint_comments.sh`».

**S8.** AGENTS.md §5.1, verbatim: «Sin `--allow-tramitar`, ninguna herramienta MCP es mutante (todas `readOnlyHint: true`); con él, solo aparecen las de tramitar; `book`/`cancel` de cita no se registran nunca; `tramitar_click` que presenta exige elicitation y no acepta un `confirm` del agente | `internal/mcp/registry_test.go`».

**S9.** ARRANQUE §10, verbatim: «| Arquitectura | Solo `httpx` importa `net/http`; solo `source/*` importa `httpx`; `cli`, `mcp` y `tui` solo hablan con `app` | Sí |»

**S10.** ARRANQUE §10, verbatim: «- **Capturas anonimizadas.** Edictos y boletines tienen nombres y documentos de terceros: `make fixtures-scrub` los sustituye antes de versionar, y un test falla si encuentra patrones de DNI/NIE en `testdata/`.»

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S1, S2, S9 | `internal/archtest`: un test por regla de imports (solo `httpx` importa `net/http`; solo `source/*` importa `httpx`; `cli`/`mcp`/`tui` solo `app`; `deadline` y `model` sin red, reloj global ni `os`), con un caso malo a propósito por regla que demuestre que el check puede fallar | pendiente |
| T2 | S1, S3, S10 | `scripts/scan_pii.sh`: DNI, NIE, teléfono y correo en `testdata/`, con fixtures sintéticos en `testdata/pii/` que demuestren que detecta y que no da falsos positivos con un DNI inventado válido | pendiente |
| T3 | S1, S4, S7 | `scripts/lint_comments.sh`: comentarios que narran historia, `//nolint` sin motivo, `// TODO` sin ID del backlog; permitidos doc comments, `// TODO(<ID>)`, `//nolint` con motivo y avisos de formato de fuente | pendiente |
| T4 | S1, S5 | `scripts/check_legal.sh`: un paquete en `internal/source/` sin fila firmada en `docs/legal.md` es un fallo; hoy no hay fuentes, así que el check pasa por vacío y el test del propio script demuestra el caso malo | pendiente |
| T5 | S1, S6 | `scripts/check_feature_map.sh`: cada comando visible de `alicante --help` tiene entrada en `docs/feature-map.md`; hoy el árbol de comandos existe (UX-02) y el fichero no, así que el script debe decir exactamente eso y el informe de la tarea fija el criterio | pendiente |
| T6 | S1 | Los cinco checks entran en `scripts/check.sh`, que sigue siendo la única fuente de verdad de «verde», y en la CI sin cambios de matriz | pendiente |

## Log

- **L1** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L2** (petición del humano, verbatim): «Vamos a empezar este proyecto. Dentro tienes los dos md para que los leas. Lo primero de todo crea la rama main y push al repo remoto y como default branch, sacas dev e igual al repo y a partir de ahi empiezas a trabajar»
- **L3** (decisión): QA-01 se ejecuta ahora porque ya existen los paquetes sobre los que escribe reglas (`config`, `errs`, `httpx`, `model`, `output`, `store`, `cli`). Su superficie (`internal/archtest/`, `scripts/`) no la toca ninguna unidad viva.
- **L4** (alcance de S8): el test de herramientas MCP mutantes **no se puede escribir todavía** porque `internal/mcp` no existe (llega en MCP-01). Se deja un `// TODO(MCP-01)` en el sitio donde vivirá y se dice en el informe; no se inventa un paquete MCP para poder cumplirlo.
- **L5** (restricción de esta unidad): `docs/legal.md` y `docs/feature-map.md` no existen todavía. Los checks tienen que fallar con un mensaje que diga qué falta y cómo se arregla, no pasar en silencio; y ninguno de los dos puede inventar filas ni firmas.
- **L6** (decisión del humano sobre dos checks en desacuerdo con el árbol real, tres puntos):
  - (a) `check_feature_map.sh` ya no puede leer `--help`: `internal/cli` sustituyó la ayuda de cobra por el índice agrupado de §5.4 (el golden lo prueba), así que «Available Commands:» nunca aparece y el script no extrae nada. El índice es el contrato: el check parsea los nombres de cada fila — incluidas las multi-comando (`24 bus · tram · parking · aire · playas`, `31 calle · objetos-perdidos · aviso`) y la fila HERRAMIENTAS sin número — y, además de exigir la entrada en `docs/feature-map.md`, exige que el nombre se ejecute: `alicante <nombre>` no puede responder «Comando desconocido» (P-14).
  - (b) La regla «cli/mcp/tui solo hablan con app» era demasiado ancha: `internal/cli` importa `internal/errs` e `internal/output`, que son contrato de salida, no capa de datos. La regla prohíbe la capa de datos (`internal/source/...`, `internal/httpx`, `internal/store`) y permite `internal/app` más los paquetes de contrato (`errs`, `output`, `config`, `model`, `filter`, `deadline`) y la librería estándar.
  - (c) La pureza de `model`/`deadline` marcaba `time.Date`, que construye una fecha a partir de componentes y no lee el reloj. Prohibidos: `time.Now`, `time.Since`, `time.Until`, el paquete `os` y cualquier paquete de red. Permitidos: `time.Date`, `time.Unix`, `time.Parse`, `time.LoadLocation` y el resto de la API pura de `time`.

## Ronda de corrección (review QA-01-R1: 2 majors, 15 minors)

Todas las observaciones citadas se obtuvieron ejecutando el binario o los scripts, no leyendo código. Superficies: `internal/archtest/`, `scripts/` (incluido el nuevo `scripts/cmdtree/`), `docs/feature-map.md` (sin cambio: no hizo falta), `testdata/pii/`, este fichero.

- **MAJOR 1 · agujero del escáner PII.** `scan_pii.sh` ya no excluye `*/pii/*` entero: solo `testdata/pii/bad/` y `testdata/pii/scrubbed/`. `--self-test` falla si aparece un fichero inesperado bajo `testdata/pii/`. Observación: con `testdata/pii/notas.txt` (DNI sintético 87654321X), la pasada por defecto sale rc=1 con `./testdata/pii/notas.txt:1: DNI: 87654321X` y el self-test rc=1 nombrando el fichero; sin él, ambas rc=0. (El fichero era accesorio de la prueba y se retiró; el README de `testdata/pii/` se reescribió sin formas reales porque ahora también se escanea.)
- **MAJOR 2 · P-14 bidireccional.** Nuevo `scripts/cmdtree/main.go`: recorre el árbol cobra y saca una línea por comando visible con su nombre y alias. `check_feature_map.sh` exige que cada comando visible tenga fila en el índice (algún nombre suyo en una fila) o exclusión documentada (`help`/`ayuda`, en la cabecera). Observación: sandbox con `fantasma` en el árbol y sin fila → `FALLO: el comando «fantasma» está en el árbol de alicante pero no tiene fila en el índice` (caso 5 del self-test, rc=1); el gate real pasa con rc=0 porque los 43 comandos visibles del árbol tienen fila.
- **M1.** `scan_dni` tolera un separador `[ .-]` entre grupos y antes de la letra; el checksum se verifica sobre los dígitos. Fixtures: `testdata/pii/bad/dni-separators.txt` detecta `87.654.321-X`, `87-654-321-X` y `87654321 X`.
- **M2.** Grupos de teléfono de 1, 2 o 3 dígitos (patrón aditivo con intervalos; los escaneos estrechos se quedan, porque el greedy del intervalo puede tragarse grupos de más). Fixtures: `testdata/pii/bad/phone-groups.txt` detecta `612 34 56 78`, `+34 612 34 56 78`, `965 12 34 56` y `600 123 123`.
- **M3.** El TLD del correo exige ≥2 letras y no se amplía a 1 (no existe TLD de una letra); límite documentado en la cabecera.
- **M4.** Cabecera: el escaneo es línea a línea; un documento partido en dos líneas no se detecta, y por qué no se implementa el buffer de dos líneas ahora (cambia la semántica de fronteras de todos los patrones y merece su propio cambio con fixtures).
- **M5.** `lint_comments.sh` ya no marca «chat con» («integrar el chat con la sede» es descripción del producto); se quedan «en el chat» y «por chat». La nota está en la lista de frases.
- **M6.** El marcador `//nolint` solo cuenta al encabezar el comentario; una mención en un doc comment ya no dispara. Sandbox: doc comment con «//nolint» mencionado → sin falso positivo; `//nolint` solo → marcado.
- **M7.** Bloques `/* ... */` escaneados con estado de bloque entre líneas (narración y TODO; `nolint` no aplica dentro de bloque porque la directiva de Go solo funciona en `//`). Sandbox: narración dentro de bloque detectada (bad.go:13).
- **M8.** El ID de `TODO(<ID>)` debe casar `[A-Z]+-[0-9]+`; `TODO(arreglar)` se rechaza con mensaje de formato.
- **M9.** `check_legal.sh`: primera celda exacta (`| <src> |`; una fila de «subedictos» no cubre «edictos») y fecha plausible (mes 01-12, día 01-31; `2026-13-45` no firma). La cabecera dice que la firma en sí no la puede verificar un script.
- **M10.** `list_sources` recorre `internal/source/` a cualquier profundidad; un paquete en `internal/source/edictos/extra` necesita su propia fila (sandbox: falla nombrando «extra").
- **M11.** `internal/archtest`: la regla de pureza resuelve el import real (`importsFor`), así que `import clock "time"` + `clock.Now()` se captura; el alias usado solo para aritmética pura no se marca y un selector sobre variable local tampoco. Test nuevo: `TestPurityRuleResolvesAliasedTimeImport`.
- **M12.** El doc comment de la regla decía que los comentarios cuentan; ahora dice que NO se inspeccionan (el AST solo ve expresiones reales).
- **M13.** `check_feature_map.sh`: sin `break`; los dos checks corren para cada fila y la mitad del árbol corre después. Contadores de impresión separados por tipo (10 sin entrada / 10 sin ejecutar). Observación contra `git show HEAD` (copia en /tmp): con 10 filas sin entrada y una undécima que no corre, el script viejo no la comprueba; el nuevo imprime `FALLO: la fila «fantasma2» … no se ejecuta`.
- **M14.** `scan_pii.sh`: tras el `cd`, exige `go.mod` o sale rc=2 con mensaje claro. Observación: copia del script en `/tmp/qa01-scanpii-*/scripts/` → `scan_pii: tras el cambio a /tmp/... no hay go.mod`, rc=2 (el directorio scratch queda en /tmp, a retirar).
- **M15.** `grep -Iq` sustituido por detección portable de byte NUL en los primeros 8 KiB (`dd` + `od -An -tx1` + `grep ' 00'`, ambos POSIX). Observación: `dd if=/dev/zero` → NUL detectado; texto → rc=1. En Git Bash, `grep -I` no estaba probado; el sustituto es más lento en ficheros grandes pero determinista.
- **L7** (petición del humano): las capturas conservan sus bytes originales sea cual sea su codificación — el boletín de edictos de la sede es ISO-8859-1 (declaración XML, cabecera HTTP y bytes lo confirman) — y el escáner lee BYTES: `scan_pii.sh` ejecuta el awk con `LC_ALL=C`, así que trata cada byte como un carácter, no aborta ni avisa («Invalid multibyte data») con bytes Latin-1 y no pierde ninguna forma ASCII-shaped (los cuatro patrones son ASCII puro). La trampa de codificación queda como DATO para el parser (que honra la declaración y decodifica Latin-1), no como algo que se normalice: ninguna captura se transcodifica. `.gitattributes` añade `testdata/** -text` para que Git no reescriba los bytes de una captura (también frena la conversión CRLF→LF que avisó el commit del spike). Fixtures: `testdata/pii/bad/latin1.txt` (acentos Latin-1 + DNI 12345678Z + teléfono 612 34 56 78, detectado), `testdata/pii/bad/utf8.txt` (el mismo documento en UTF-8, detectado) y `testdata/pii/bad/binary-nul.txt` (byte NUL, saltado). Observación RED: con una captura Latin-1 en `testdata/pii/`, el gate anterior sacaba rc=1 contando como hallazgo la línea del warning de awk (`warning: Invalid multibyte data detected…`); con `LC_ALL=C`, el mismo fichero escanea limpio con las mismas detecciones.
