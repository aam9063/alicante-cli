# TRAMITA-01 · review

La política y las fases del modo tramitar como código puro: `internal/tramitar/`
(`policy.go` + `policy_test.go`, sin navegador ni red) y la regla de pureza
`tramitar-is-pure` en `internal/archtest/`. Rama `al/tramita-01`, worktree
`alicante-cli-wt/tramita-01`, ola 2B. Commits `fc0515f` (tarea) y `d0cffa7`
(ronda de correcciones).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con sondas propias en una copia scratch fuera del repositorio
(`C:/Users/alber/jd-a-probe-7721`) y `go test ./internal/tramitar/...
./internal/archtest/...`. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez probó que las garantías fijadas aguantan
sondas adversariales: el veredicto de identificación gana siempre a la sede
(`w2.alicante.es/ciudadano/` con sede `alicante.es` → `identification`);
`//ciudadano`, `\ciudadano`, el truco de userinfo (`w2.alicante.es@evil.com`),
el puerto `:443`, el host con punto final, la lista de sede vacía o nil y las
URLs `javascript:`/`ftp:`/relativas/solo-esquema fallan **cerrado** → `outside`;
los códigos contra la tabla real de `internal/errs` (2 para
`confirmation_required`/`forbidden_field`/`signature_button`/`outside_sede`, 3
para `person_action_required`, 6 para `browser_unavailable`) están fijados con
literales; `RedactConnectionURL` no deja pasar userinfo, query, fragmento,
camino ni caracteres de control; las fases `identification` y `outside` no
permiten nada, `signature`/`receipt`/`page` no permiten escrituras y una fase
desconocida degrada a `outside`; las listas exportadas devuelven copias; no hay
flag ni argumento que relaje una guarda; la regla de archtest caza
`internal/browser`, chromedp, `internal/source`, `net/http`, `os/exec` y los
subpaquetes de `internal/tramitar`; las specs S1–S10 de la tarea citan el
ARRANQUE y AGENTS.md verbatim y las cifras de su Log se reproducen. Sin defectos
bloqueantes; los hallazgos medios se corrigieron en la ronda.

Verificación tras la ronda: `gofmt`/`vet` limpios, `go test
./internal/tramitar/... ./internal/archtest/... -count=1` en verde (14 tests
top-level y 179 entradas PASS con sub-tests en `internal/tramitar`),
`bash scripts/lint_comments.sh` OK y `bash scripts/check.sh > check.log 2>&1;
echo EXIT=$?` → **EXIT=0** (7m 36s; la primera pasada, antes de la ronda, también
había salido EXIT=0 en 10m 45s). La verificación con el binario llega en
TRAMITA-03/04: esta tarea no añade comando.

## Hallazgos

- **JD-A-001 · medio · `internal/tramitar/policy.go` (`tokenize`).** Las
  etiquetas con Unicode NFD (letras descompuestas, p. ej. `ñ` como `n` +
  U+0303) escapaban de la regla 2: `tokenize` solo plegaba acentos
  precompuestos y las marcas combinantes partían el token. *Corregido:* se
  descartan las marcas `unicode.Mn` dentro de `tokenize`, con test de etiqueta
  descompuesta que se rechaza como `forbidden_field`.

- **JD-A-002 · medio · `internal/tramitar/policy.go` (`presentingButtonTerms`).**
  Etiquetas realistas de presentar escapaban del `--confirm`: «Realizar el
  pago», «Efectuar pago», «Pago», «Enviando» clasificaban como `navigation`.
  *Corregido:* se añaden las formas nominales y de gerundio de los verbos de la
  regla 4 en castellano y valenciano (`pago`, `pagament`, `envío`/`envio`,
  `enviando`, `enviament`, `presentación`/`presentacio`, `solicitud`/
  `sollicitud`, `confirmación`/`confirmacio`, `finalización`/`finalitzacio`,
  `tramitación`/`tramitacio`, `aceptación`/`acceptacio`), con filas de tabla
  para el código 2 sin `--confirm` y nil con él.

- **JD-A-003 · medio · `internal/tramitar/policy.go` (`signatureButtonTerms`).**
  Variantes de firma se colaban: «Clave Firma» (sin `@`) y la forma
  descompuesta de «Firma electrònica» daban `navigation`. *Corregido:* las
  variantes `Firma`, `Signatura` y `Signature` entran en la lista (la marca
  `Firma` cubre «Cl@ve Firma» y «Clave Firma»), más el arreglo NFD de
  JD-A-001; test de botón de firma con `confirm=true` que sigue saliendo con
  `signature_button` y código 2.

- **JD-A-004 · bajo · `internal/tramitar/policy.go` (`forbiddenFieldTerms`).**
  Huecos reales en la regla 2: «Código SMS» (OTP), «Clau d'accés» (contraseña
  en valenciano) y «Cuenta bancaria»/«Compte bancari» (número de cuenta sin la
  palabra IBAN) quedaban permitidos. *Corregido:* se añaden `código SMS`,
  `codi SMS`, `clau d'accés`, `cuenta bancaria` y `compte bancari` con sus
  filas de test.

- **JD-A-005 · bajo (falso positivo, dirección segura) ·
  `internal/tramitar/policy.go` (`forbiddenFieldTerms`).** El término genérico
  `tarjeta` también bloquea un campo legítimo como «Número de tarjeta vecinal».
  *Aceptado por diseño:* ARRANQUE §5.5 regla 2 lista «tarjeta» sin condición y
  bloquear es la dirección segura; si algún día muerde en un formulario real,
  es decisión del dueño acotarlo a «tarjeta de crédito/débito». Anotado en el
  Log (L5) de la tarea.

- **JD-A-006 · bajo · `internal/tramitar/policy.go` (`isIdentification`).** El
  host se normalizaba pero el camino no: `HTTPS://W2.ALICANTE.ES/CIUDADANO/`
  daba `outside` con sede `alicante.es`. *Corregido:* el camino se pasa a
  minúsculas antes de comparar el prefijo `/ciudadano`, con su fila en
  `TestClassifyURLCases`.

- **JD-A-007 · bajo · `internal/archtest/rules.go` (`tramitar-is-pure`).** La
  regla prometía «sin red» pero no prohibía `net`, `crypto/tls` ni `syscall`:
  un subpaquete futuro podría abrir un socket TCP sin que el test lo viera.
  *Corregido:* se prohíben `net` (salvo `net/url`, que es análisis puro y lo usa
  `policy.go`), `crypto/tls` y `syscall`, con el comentario ajustado a lo que el
  código impone y el caso scratch ampliado a 5 violaciones con `net/url`
  permitido.

- **JD-A-008 · bajo (honestidad spec-vs-docs) · `docs/ARRANQUE.md:458` frente a
  la tarea.** El ARRANQUE pide «todas las salvaguardas con test», pero la regla
  9 (una acción por comando, sin bucles ni reintentos de clic) no tiene guarda
  en esta tarea porque es del comando que aún no existe. *Corregido:* la
  deferencia a TRAMITA-03/04 queda anotada en el Log (L5) de la tarea; la regla
  se probará con el bucle de comandos cuando aterrice `procedures do`.

- **JD-A-009 · nit · `internal/tramitar/policy.go` (`safeguards`).** Las reglas
  7 y 8 estaban parafraseadas aunque `Safeguards()` se presente como las diez
  frases del ARRANQUE §5.5. *Corregido:* las reglas 7, 8 y 9 pasan a ser
  verbatim del ARRANQUE (sin backticks de Markdown), y el test lo fija
  («(en Browserbase lleva una clave)», «detrás de Cl@ve», numeración 1–10).

- **JD-A-010 · nit · `internal/tramitar/policy.go` (`PhaseForm.Next`).**
  Mezclaba personas gramaticales («Rellena… hacen una captura y revisan…»).
  *Corregido:* redactado en una sola persona («Rellena los campos del
  formulario y revisa, con una captura, el botón que presenta antes de pulsarlo
  con `--confirm`»).
