# REL-01 · review

La publicación de alicante-cli lista para disparar: `.goreleaser.yaml` (GoReleaser
v2, seis combinaciones OS/arch con `-X main.version`), `.github/workflows/release.yml`
(por tags `v*`; el job opcional de Homebrew/Scoop se salta si no hay tap/bucket o
secreto), `scripts/install.sh` (POSIX sh, detecta OS/arch, verifica `checksums.txt`
y su `sha256`, instala en `~/.local/bin`), las plantillas de Homebrew tap y Scoop
con sus scripts de render/publicación, `LICENSE` MIT («alicante-cli contributors»),
`CLAUDE.md`, `CHANGELOG.md` y el `README.md` con aviso de no oficial, atribución,
instalación y capturas reales. Rama `al/rel-01`, worktree `alicante-cli-wt/rel-01`,
ola 8. Commits `94f2d37` (tarea, ya rebasada sobre el fix del flake), `ab3f088`
(ronda de correcciones) y el del informe. Nada se ha etiquetado ni publicado.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con sondas offline (servidor de bucle 302, shims de `curl`/`uname`,
`sha256sum` real) en `%TEMP%`. Dos rondas.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda encontró tres defectos **bloqueantes** que habrían roto la primera
release y la instalación primaria: la clave `checksums` (lista) no existe en
GoReleaser v2 —es `checksum:` un mapa— y el arranque estricto de GoReleaser
habría fallado al parsear; `install.sh` escribía la línea esperada del `sha256`
con el nombre del asset de la release mientras el fichero en disco se llamaba
`archive.tar.gz`, así que `sha256sum -c` **siempre** fallaba (nunca instalaba
nada); y la resolución del último tag con `curl` no llevaba `-L`, con lo que
`%{url_effective}` devolvía la URL pedida y la instalación sin argumentos moría
siempre. Además el ramal, cortado de `dev` antes del fix del flake, **revertía**
el arreglo de limpieza del e2e de `internal/browser` (JD-A-004); se resolvió con
rebase sobre `dev` (`174e469`) y el diff ya no toca ningún `.go`. La ronda cerró
también los medios y avisos: el job de empaquetado descarga los checksums con
`GITHUB_TOKEN` y publica en el tap con el token del tap; el job de GoReleaser
pasa `HOMEBREW_TAP_GITHUB_TOKEN` para que el camino comentado de `brews`/`scoops`
sea verdad; la fila `council` del README pide asunto de texto plano como
`kind.go`; y el `sed` del tag conserva los sufijos de pre-release y los fallos de
transporte mueren con código 2. La re-judgment verificó los ocho hallazgos como
cerrados con sondas propias y sin hallazgos nuevos. Residuo declarado: GoReleaser
no está instalado en esta máquina, así que la config se validó por parseo YAML y
conjunto de claves v2, no con `goreleaser check`; el dueño debería ejecutarlo
antes de la primera release.

Verificación tras la ronda: `gofmt -l internal cmd` limpio; `git diff dev..HEAD
--stat -- '*.go'` vacío; `sh -n scripts/install.sh` y `bash -n packaging/*.sh`
OK; `sh scripts/install.sh --help` → 0 y la matriz de argumentos/OS/arch → 2;
`scripts/scan_pii.sh` y `scripts/lint_comments.sh` OK; `bash scripts/check.sh >
check.log 2>&1; echo EXIT=$?` → **EXIT=0** (8m 0s; el gate previo a la ronda
también verde). Nada etiquetado, publicado ni empujado a `main`.

## Hallazgos

### Ronda 1

- **JD-A-001 · crítico · `.goreleaser.yaml`.** `checksums:` como lista no existe
  en GoReleaser v2 y el parseo estricto habría hecho fallar la primera release.
  *Corregido:* `checksum:` como mapa (`name_template: checksums.txt`, `algorithm:
  sha256`); el conjunto de claves de nivel superior es exactamente el válido de v2.

- **JD-A-002 · crítico · `scripts/install.sh` (`verify`).** La línea esperada del
  `sha256` llevaba el nombre del asset de la release y el archivo en disco era
  `archive.tar.gz`: `sha256sum -c` buscaba un fichero inexistente y **toda**
  instalación fallaba con código 2. *Corregido:* la línea esperada usa el
  `basename` del archivo en disco; probado offline: checksum bueno instala y el
  binario corre, checksum corrupto se rechaza con código 2 sin instalar nada,
  asset ausente de `checksums.txt` → código 2.

- **JD-A-003 · alto · `scripts/install.sh` (`resolve_latest_tag`).** El `curl`
  no llevaba `-L`: `%{url_effective}` devolvía la URL pedida, el `sed` no casaba
  y la instalación por defecto moría siempre. *Corregido:* `-L` añadido,
  comprobado con un 302 en bucle y su control negativo sin `-L`.

- **JD-A-004 · alto · `internal/browser/e2e_test.go`.** El ramal, cortado antes
  del merge del PR 105, revertía el arreglo del flake (`t.Cleanup` con reintento
  de borrado del perfil temporal). *Corregido:* rebase sobre `dev` (`174e469`);
  el diff de `dev..HEAD` no contiene ningún `.go`.

- **JD-A-005 · medio · `.github/workflows/release.yml`.** El job de empaquetado
  descargaba los checksums de la release con el token del tap (una credencial
  acotada al repo del tap, que no puede leer las releases de `alicante-cli`).
  *Corregido:* la descarga usa `GITHUB_TOKEN`; la publicación en el tap/bucket
  usa el token del tap.

- **JD-A-006 · medio · `.goreleaser.yaml` / `release.yml`.** El comentario de
  `brews`/`scoops` decía que `release.yml` pasaba `HOMEBREW_TAP_GITHUB_TOKEN` y
  el job solo tenía `GITHUB_TOKEN`. *Corregido:* el job de GoReleaser pasa
  también `HOMEBREW_TAP_GITHUB_TOKEN`; el camino comentado ahora es verdad.

- **JD-A-007 · aviso · `README.md` (fila `council` de vigilancias).** Decía «sin
  asunto propio» y `internal/watch/kind.go` le da `SubjectGrep` (el binario
  rechaza añadirla sin asunto). *Corregido:* texto plano como asunto (término de
  búsqueda en la orden del día del pleno); el resto de la tabla revisado fila a
  fila contra `kind.go`.

- **JD-A-008 · aviso · `scripts/install.sh`.** El `sed` del tag truncaba los
  sufijos de pre-release (`v1.0.0-rc1` → `v1.0.0`) y los fallos crudos de
  `curl`/`wget` salían con 22/6/7 en vez del código 2 documentado. *Corregido:*
  clase ampliada a `[0-9][0-9A-Za-z.-]*` (el `-` solo seguía truncando a
  `v1.2.3-`, observado en la sonda; ampliado más, anotado en el Log) y todo
  `fetch` termina en `|| die` (código 2).

### Ronda 2 (re-judgment)

- **JD-A-001 a JD-A-008:** los ocho verificados como cerrados con sondas
  propias; la instalación offline completa (buena, corrupta, 404, `--help`,
  matriz de argumentos, OS/arch no soportados), los nombres de asset en
  `.goreleaser.yaml`/`install.sh`/plantillas y la tabla de vigilancias del README
  coinciden con el código. Sin hallazgos nuevos.
