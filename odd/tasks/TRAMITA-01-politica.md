# TRAMITA-01 · La política de tramitar: salvaguardas y fases, puras

Rama `al/tramita-01` (worktree `alicante-cli-wt/tramita-01`) desde `dev` · ola 2B
(tramitar) · paquete nuevo `internal/tramitar/` (puro, sin navegador ni red) y la
regla de pureza en `internal/archtest`. Primera tarea de la ola: la lista de campos
prohibidos, botones, dominios y fases (P-13) antes de que exista ningún navegador.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 2B: tramitar»), verbatim:
  > | TRAMITA-01 | `internal/tramitar`: política y fases, puras, con su tabla de tests (P-13) |

- **S2** — Fases de `status` (docs/ARRANQUE.md §5.5), verbatim:
  > Fases de `status`: `identification` (Cl@ve, eIDAS, FNMT, AutoFirma: el CLI no lee, no escribe, no captura), `form`, `signature`, `receipt`, `page` (sede sin formulario) y `outside` (otra web: parar y preguntar). Cada estado trae `next`, una frase con lo que toca, y `message_for_person`.

- **S3** — Salvaguardas (docs/ARRANQUE.md §5.5, P-13), verbatim:
  > 1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.
  > 2. Nunca se escribe en campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN, aunque el agente lo pida (se detectan por tipo, nombre, etiqueta y `autocomplete`).
  > 3. Nunca se pulsan botones de firma ("Firmar", "AutoFirma", "Cl@ve Firma", "Sign").
  > 4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen `--confirm`. Sin él: código 2 `confirmation_required` y una captura de lo que se va a presentar para enseñarla.
  > 5. Adjuntar archivos lo hace la persona en la ventana.
  > 6. Fuera de los dominios de la sede del trámite, la sesión pasa a `outside` y no hace nada más.
  > 7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero `0600` que `close` borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.
  > 8. Los campos del formulario no están escritos a mano: se leen en vivo (etiqueta, tipo, opciones, obligatorio), porque detrás de Cl@ve no se puede mirar sin identificarse y las sedes cambian.
  > 9. Una acción por comando, sin bucles ni reintentos de clic. Si un clic no cambia la página, se dice y se para.
  > 10. Sin navegador disponible: código 6 `browser_unavailable` y el `handoff`, que siempre funciona.

- **S4** — Principio P-13 (docs/ARRANQUE.md §3), verbatim:
  > | P-13 | **Las salvaguardas de tramitar son código, no consejos.** Lista de campos prohibidos, botones de firma, botones que presentan, dominios de identificación y dominios de la sede viven en `internal/tramitar/policy.go` y cada regla tiene su test. Ningún agente puede desactivarlas por flag ni por prompt. |

- **S5** — Principio P-10 (docs/ARRANQUE.md §3), verbatim:
  > | P-10 | **La identidad y la firma son de la persona.** Sin navegador, `handoff` (6.4) y código 3. Con navegador, la persona se identifica y firma en la ventana; en las páginas de identificación el programa no lee, no escribe y no hace capturas. |

- **S6** — Códigos de salida que tocan a la política (docs/ARRANQUE.md §6.3), verbatim:
  > | 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |
  > | 3 | `auth_required`, `person_action_required` | Hace falta Cl@ve o certificado (trae `handoff`), o la sesión de tramitar espera a la persona (identificarse, firmar, adjuntar) |
  > | 6 | `network`, `source_unavailable`, `browser_unavailable` | Sin red y sin caché; o no hay navegador, proveedor o sesión para tramitar (vuelve al `handoff`) |

- **S7** — Fila de verificación de la política (docs/ARRANQUE.md §8), verbatim:
  > | Política de tramitar | `internal/tramitar`: tabla de casos por salvaguarda (campos prohibidos por tipo, nombre, etiqueta y `autocomplete`; botones de firma y de presentar en castellano y valenciano; dominios de identificación; fase `outside`) | Sí |

- **S8** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Solo `internal/browser` importa chromedp; `internal/tramitar` es puro (sin navegador ni red) | `internal/archtest` |
  > | Salvaguardas de tramitar (ARRANQUE 5.5): en dominios de identificación no se lee, no se escribe y no se captura; nunca se escribe en campos de contraseña, PIN, PUK, OTP, código, tarjeta, CVV o IBAN; nunca se pulsa un botón de firma; presentar sin `--confirm` sale con código 2; fuera de la sede, fase `outside` y nada más; la URL de conexión no sale nunca en la salida | `internal/tramitar/policy_test.go` (tabla de casos en castellano y valenciano) + `make browser-e2e` |
  > | La pantalla de entrada de `w2.alicante.es/ciudadano/` es dominio de identificación en `internal/tramitar`; ninguna vigilancia de deportes preinscribe, matricula ni reserva; el Deporte Escolar nunca guarda ni muestra nombres de deportistas | `internal/tramitar/policy_test.go`, `internal/watch/sports_test.go`, `scripts/scan_pii.sh` |

- **S9** — Alcance de la tarea fijado por el dueño (2026-12-16), verbatim:
  > Arrancá por TRAMITA-01: la política en internal/tramitar (pura, sin navegador ni red), con su tabla de tests en castellano y valenciano — dominios de identificación, campos prohibidos (contraseña, PIN, OTP, tarjeta, IBAN…), botones de firma, fases outside/inside/identificado, que presentar sin --confirm salga con código 2 y que la URL de conexión nunca salga en la salida. Después el navegador (internal/browser con chromedp), el modo `tramitar` del CLI con --confirm, y `make browser-e2e` contra la sede falsa de testdata/tramitar/. El catálogo (DEP-08) NO se toca hasta que yo recorra un trámite real.

- **S10** — Límites del dueño (2026-12-16), verbatim:
  > LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anotá las lecturas en origen con fecha, P-12); no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona; los nombres oficiales de instalaciones se dejan (decisión mía); ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

## Tasks

- T1 · S1–S10 · inline (parent) · paquete `internal/tramitar/`: `doc.go`, `policy.go` (listas P-13: campos prohibidos por tipo/nombre/etiqueta/autocomplete, botones de firma y de presentar en castellano y valenciano, dominios de identificación y sede, guardas de lectura/escritura/captura/clic con los tipos de `internal/errs`, fases con `next` y `message_for_person`, TTL de sesión 20 min en 5–60, redacción de la URL de conexión) y `policy_test.go` (tabla de casos es/va; RED observado antes de la política) · commit: (pendiente)
- T2 · S8 · inline (parent) · regla nueva en `internal/archtest`: `internal/tramitar` es puro (sin `internal/browser`, `internal/source`, `internal/httpx`, `internal/store`, `internal/app`, `net/http`, `os/exec` ni chromedp) · commit: (pendiente)
- T3 · S1, S7, S8 · inline (parent) · verificación: `go test ./internal/tramitar/... ./internal/archtest/... -v`, `gofmt -l`, y `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` (la verificación con el binario llega en TRAMITA-03/04: esta tarea no añade comando) · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-16, verbatim):
> Continúa alicante-cli en C:/Users/alber/orca/alicante-cli (rama dev, 5399953; si hay
>    commits posteriores, `git pull` y usá el último).
>
>    Lee primero: mem_search topic_key "alicante-cli/roadmap-state" + mem_get_observation 1069
>    (y el resumen de sesión 1082), luego odd/errores-y-autocorrecciones.md, y solo después
>    AGENTS.md (§5.1, §5.2, §7) y docs/ARRANQUE.md §15 y §5.3 (sección de tramitar).
>
>    ESTADO: ola 5C (deportes) CERRADA salvo lo bloqueado. En dev desde los PRs 90-98:
>    SPIKE-15, MOV-01 T7 (captura real del GTFS del bus), DEP-03, DEP-09, DEP-01, DEP-02,
>    DEP-04, DEP-06 y DEP-07 (vigilancias sports-window/course/grant activas; sports-school
>    sigue Pending). DEP-05 bloqueada (429 en deporte-escolar.alicante.es/es/tournaments);
>    DEP-08 bloqueada esperando mi recorrido real en w2.alicante.es/ciudadano/.
>
>    ORDEN que quiero ahora: Ola 2B tramitar (TRAMITA-01..07) + MCP-04. Arrancá por
>    TRAMITA-01: la política en internal/tramitar (pura, sin navegador ni red), con su tabla
>    de tests en castellano y valenciano — dominios de identificación, campos prohibidos
>    (contraseña, PIN, OTP, tarjeta, IBAN…), botones de firma, fases outside/inside/identificado,
>    que presentar sin --confirm salga con código 2 y que la URL de conexión nunca salga en la
>    salida. Después el navegador (internal/browser con chromedp), el modo `tramitar` del CLI
>    con --confirm, y `make browser-e2e` contra la sede falsa de testdata/tramitar/. El catálogo
>    (DEP-08) NO se toca hasta que yo recorra un trámite real.
>    Después de la ola 2B: TUI-03, REL-01 y las docs públicas (docs/sources.md no existe;
>    faltan cli-spec.md, mcp.md, adr/ y glossary.md).
>
>    FLUJO OBLIGATORIO por tarea: odd/tasks/<ID>-*.md con specs verbatim del ARRANQUE y mis
>    decisiones en el Log → worktree al/<id> desde dev → captura en origen si toca (una
>    petición por recurso, Crawl-delay 10) → implementación TEST-FIRST con RED observado →
>    verificación CON EL BINARIO → `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?`
>    (nunca `| tail`) → revisión adversarial con subagente limpio (jd-judge-a) → odd/reviews/<ID>.md
>    con `## Veredicto` y `## Hallazgos` (uno por ID del título del PR) → PR con el ID en el
>    título → CI verde → merge `--rebase` y borrar rama y worktree.
>
>    GOTCHAS que ya nos costaron caro:
>    - Los escritores gentle-ai-worker se cuelgan en llamadas bash largas (servidores en primer
>      plano, heredocs a python esperando stdin, capturas con sleeps). Hacé captura y código
>      inline o deciles: nada de procesos en segundo plano ni heredocs.
>    - El motor Go de pdftext (el de ubuntu, sin pdftotext) sirve el texto con un token por
>      línea y espacio antes de los dos puntos: colapsá espacios antes de parsear y hacé que
>      todo parser PDF exija la maqueta de la captura y degrade con aviso y enlace si no la
>      reconoce. Un test con PDF tiene que pasar con PATH="/usr/bin:/bin" (sin pdftotext).
>    - El motor de vigilancias compara SOLO entries[0] (el ancla): toda sonda de listado
>      antepone una entrada `resumen` (tamaño + hash del conjunto). Patrón obligatorio.
>    - TestTaxesCalendarEndToEnd y TestHousingPromotionsServesOnBothPaths son flaky por
>      frescura: si el CI cae en uno, relanzá el job.
>    - scripts/scan_pii.sh no caza usuarios de Windows ni rutas file:///: anonimizá con
>      [[USUARIO_OCULTO]] además de [[TELEFONO_OCULTO]]/[[CORREO_OCULTO]].
>    - Un índice o total que afirmás en un doc/título se comprueba contra la captura: los
>      revisores nos hicieron corregir «27 fichas», «las doce secciones», «1.6 MB», etc.
>    - No borres el TMPDIR del harness (sí sus subdirectorios por nombre); un solo gate a la
>      vez; matá el hijo de un check.sh cancelado; no reescribas un esquema que ya existe
>      (el ítem nuevo lleva su fichero); aritmética de fechas por aniversario real.
>
>    BLOQUEADO y espera por mí: DEP-08 (mi recorrido real en w2 con las etiquetas y pantallas
>    redactadas y la fecha), DEP-05 (429 en deporte-escolar), MOV-03 (go de H-01), SRC-01
>    (datos abiertos caído). ALICANTE_NAP_TOKEN está en mi variable de usuario de Windows pero
>    tu proceso no la hereda: si la necesitás, leela por comando del registro o pedime reabrir.
>    Nada de DEP-05/DEP-08 sin datos: lo que la fuente no publica va en meta.notice.
>
>    LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni
>    reescribas la firma de docs/legal.md (anotá las lecturas en origen con fecha, P-12);
>    no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests;
>    ningún nombre de persona; los nombres oficiales de instalaciones se dejan (decisión mía);
>    ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

L2 (corrección de referencia, 2026-12-16): la sección de tramitar del ARRANQUE es **§5.5**
(no §5.3, que es «Vigilancias»). Las specs S2–S3 se citan de §5.5.

L3 (decisión técnica del agente, 2026-12-16): la política no importa nada de red,
navegador ni `os/exec`; usa los tipos de error de `internal/errs` para que las guardas
devuelvan `*errs.Error` con el tipo estable (§6.3) y el mapeo a códigos de salida sea el
del contrato ya existente (`confirmation_required`/`forbidden_field`/`signature_button`/
`outside_sede` → 2; `person_action_required` → 3; `browser_unavailable` → 6). Los
dominios de la sede los aporta el catálogo/trámite; los de identificación son fijos en
`policy.go` y se evalúan primero, de modo que una sede que incluya `alicante.es` sigue
tratando `w2.alicante.es/ciudadano/` como identificación. Nothing in this package adds
tramites to the catalog (DEP-08 awaits the owner's real walkthrough).

L4 (verificación, 2026-12-16): RED observado antes de la política — `go test ./internal/tramitar/...` fallaba con `undefined: URLVerdict`, `undefined: URLIdentification`, etc. sobre `policy_test.go` (build failed). Después de `policy.go`: `go test ./internal/tramitar/...` → ok (150 entradas PASS contando sub-tests). `go vet` limpio; `gofmt -l` sin salida. Archtest: `TestGoodTreeHasNoArchitectureViolations` y `TestTramitarIsPure` (3 violaciones deliberadas en el módulo scratch — internal/browser, internal/source, os/exec — y 1 con chromedp por `replace` local; el paquete limpio de internal/tramitar y un internal/app que importa internal/browser no se marcan) en verde. `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` → **EXIT=0** (10m 45s, todas las puertas: gofmt, build, vet, staticcheck, govulncheck, tests, tui-smoke, lint_comments, scan_pii, check_legal, check_feature_map, check_pdf_engine). Esta tarea no añade comando: la verificación con el binario llega en TRAMITA-03/04.

L5 (corrección de la ronda de review, 2026-12-16, review jd-judge-a): JD-A-001 marcas NFD — `tokenize` descarta las marcas combinables (`unicode.Mn`), con test de etiqueta y botón en forma descompuesta; JD-A-002 formas de sustantivo y gerundio de presentar (pago/pagament, envío/envio/enviando/enviament, presentación/presentacio, solicitud/sol·licitud, confirmación/confirmacio, finalización/finalitzacio, tramitación/tramitacio, aceptación/acceptacio) en la lista y en la tabla; JD-A-003 variantes de firma (Firma, Signatura, Signature, Clave Firma) bloqueadas también con `--confirm`; JD-A-004 términos de campos prohibidos (código SMS/codi SMS, clau d'accés, cuenta bancaria/compte bancari); JD-A-006 ruta en minúsculas en `isIdentification` (`HTTPS://W2.ALICANTE.ES/CIUDADANO/` es identificación, test añadido); JD-A-007 la regla `tramitar-is-pure` de archtest prohíbe además `net` (salvo `net/url`, parseo puro), `crypto/tls` y `syscall`, con 5 violaciones deliberadas en el módulo scratch; JD-A-008 la regla 9 (una acción por comando, sin reintentos de clic) se implanta en TRAMITA-04, cuando exista el clic; JD-A-009 salvaguardas 7, 8 y 9 verbatim de ARRANQUE §5.5 sin backticks, pinneadas por `TestSafeguardsPinned` (numeración 1.–10. y claves de Browserbase y Cl@ve); JD-A-010 `PhaseForm.Next` reescrito. JD-A-005 (el «tarjeta» genérico bloquea también «Número de tarjeta vecinal»): **ACEPTADO POR DISEÑO** — ARRANQUE §5.5 regla 2 lista «tarjeta» sin condiciones y bloquear es la dirección segura.
