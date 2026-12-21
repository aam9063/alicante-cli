# TRAMITA-05 · Certificado de empadronamiento en el catálogo de tramitar

Rama `al/tramita-05` desde `dev` (`482dd3a`) · primer trámite real del BPM
(`bpm.alicante.es/OAC/TramitadorExt.jsp`, trámite `ES02`) en el catálogo de
`tramitar`, tras el recorrido real del dueño con certificado digital el
2026-12-21. Se anota el aviso legal y el `robots.txt` en la fila legal
SRC-BPM, se documenta el recorrido en `docs/sources.md#tramitar` y se cierra
la salvaguarda de la fase de firma (el botón `Siguiente` de «Firma con sello
de órgano» no lo puede pulsar la CLI).

## Specs

- **S1** — Orden del dueño (2026-12-18/21), verbatim:
  > vale vamos a continuar. Por donde nos quedamos
  > TRAMITA-05 con tu recorrido real — Te paso los pasos para identificarte con Cl@ve/certificado y yo manejo la sesión autenticada por CDP para documentar el catálogo (empadronamiento y más).
  > ya estoy dentro
  > si si aparecio el pdf y al darle a siguiente volvió a esa pagina que dices de seleccionar tipo de certificado

  Respuestas del dueño en el recorrido, verbatim:
  > INDIVIDUAL
  > Anotar aviso del portal + robots 404 en la fila
  > Certificado digital
  > Redirigió a Cl@ve / AutoFirma

- **S2** — Backlog y SPIKE-09 (docs/ARRANQUE.md §15), verbatim:
  > | TRAMITA-05 | Catálogo: certificado de empadronamiento (piloto, tras SPIKE-09) |
  > | SPIKE-09 | Tramitador BPM: el propietario hace él mismo el certificado de empadronamiento con Cl@ve mientras un agente observa **solo** las páginas fuera de identificación (URL, dominios, estructura de campos y botones, firma, justificante). Repetir con certificado digital. Lista de candidatos para el catálogo | H-01 fila tramitar | `docs/sources.md#tramitar` con dominios, fases y textos de botones; formularios vacíos en `testdata/tramitar/` |

- **S3** — Salvaguardas (docs/ARRANQUE.md §5.5), verbatim:
  > 1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.
  > 3. Nunca se pulsan botones de firma (Firmar, AutoFirma, Cl@ve Firma, Sign).
  > 4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen `--confirm`. Sin él: código 2 `confirmation_required` y una captura de lo que se va a presentar para enseñarla.
  > 8. Los campos y botones se leen en vivo de la página; nunca se rellenan a ciegas.

- **S4** — Fila legal SRC-BPM y decisión del dueño (docs/legal.md), verbatim:
  > pendiente de leer en origen (SPIKE-09, recorrido con el propietario identificado)
  > **sin lectura en origen**: la firma autoriza a trabajar la fuente, no acredita aviso legal, `robots.txt` ni contenido; ambos se leen y se anotan en esta fila antes de escribir el paquete (P-12); revocable
  > La persona se identifica con Cl@ve o certificado y firma ella misma (P-10); en dominios de identificación no se lee, no se escribe ni se captura; nunca contraseñas, PIN, OTP ni códigos (P-13)

  Decisión del dueño en chat (2026-12-21): anotar en la fila el aviso legal del
  portal y el `robots.txt` 404 de `bpm.alicante.es`, dejando dicho que el aviso
  legal del portal **no lista `bpm.alicante.es`** y que el tramitador no publica
  enlace propio. La firma de la fila es del dueño; el agente solo anota lecturas
  y la instrucción expresa.

- **S5** — Regla de trámites nuevos (AGENTS.md §5.2 y §6), verbatim:
  > Para un **trámite nuevo en tramitar**, copia `internal/tramitar/catalog/empadronamiento.go` y solo después de que el propietario lo haya recorrido de verdad (fecha en el fichero). Nunca añadas excepciones a la política para que un trámite "pase": si choca con una salvaguarda, para y pregunta.
  > **Nunca** push ni merge a `main`. **Nunca** `--force` sobre `dev`.

## Tasks

- T1 · S1–S5 · escritor `gentle-ai-worker` · docs: `docs/legal.md` fila SRC-BPM con la lectura anotada (2026-12-21: aviso legal del portal leído, no lista `bpm.alicante.es`; `bpm.alicante.es/robots.txt` 404; instrucción del dueño en chat), `docs/sources.md#tramitar` con el recorrido observado (URLs, dominios, fases, campos, botones, firma y justificante, lo no observado; sin datos personales ni tokens), `docs/feature-map.md` (catálogo de 3 trámites, reglas de `bpm` y firma) y AGENTS §4/§5.2 si la referencia a `empadronamiento.go` ya es correcta · commit: (pendiente)
- T2 · S1–S5 · escritor `gentle-ai-worker` · catálogo: `internal/tramitar/catalog/empadronamiento.go` (id `empadronamiento`, StartURL `https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true`, `SedeDomains` `bpm.alicante.es`, `NeedsSignature: true`, `ExpectedButtons` con los observados, `DataToPrepare`, `Methods` con `clave` y `certificate` anotando que el recorrido observado fue con certificado digital), registro en `catalog.go`, tests del catálogo, `internal/app/tramitar_test.go`, goldens de `do` (`make golden`), tests MCP/TUI afectados; comentario con fecha 2026-12-21 y lo NO observado (sin pago; Cl@ve no recorrido en esta pasada) · commit: (pendiente)
- T3 · S3 · escritor `gentle-ai-worker` · salvaguarda de la firma y de la entrada de `bpm`: test-first; (a) la URL de entrada de `bpm.alicante.es/OAC/TramitadorExt.jsp` sin token `h` se clasifica como identificación (como la entrada de `w2`; con `h` es sede si el trámite declara el host; conservador con segmentos de punto/escape como `isW2SportsPath`); (b) la página «Firma con sello de órgano» (marcadores observados «Firma con sello de órgano» y «Firmado 0 de 1») se detecta como fase de firma y la CLI **nunca** pulsa sus botones (el `Siguiente` que sella/firma lo pulsa la persona; error tipado de botón de firma, sin clic), sin romper los tests existentes de `internal/tramitar` y `internal/browser` (`make browser-e2e` incluido); documentar la regla en el comentario de política y en el feature map · commit: (pendiente)
- T4 · S1–S5 · escritor `gentle-ai-worker` + padre · tests de cada cosa, `gofmt`/`go vet`/`staticcheck`, gate completo `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` y `check.log` restaurado con `git checkout dev -- check.log`, review adversarial (`odd/reviews/TRAMITA-05.md`), PR a `dev` · commit: (pendiente)

## Log

L1 (orden del dueño, 2026-12-18/21, verbatim):
> vale vamos a continuar. Por donde nos quedamos

Eligió la opción «TRAMITA-05 con tu recorrido real». Antes había ofrecido:
> cuando llegue el momento de lo de tramitar me vuelves a indicar los pasos y te recorro yo todo o tienes la opcion de que yo entre con Cl@ve y tu con el mcp de playwright manejes el navegador o con lo que tengas a mano y asi tienes todo el contexto. Puedes hacer eso?

L2 (recorrido real observado, 2026-12-21, sin datos personales): el dueño
abrió `https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true`
en Chrome con CDP; el enlace redirigió directo a identificación (Cl@ve/AutoFirma, sin pantalla intermedia en `bpm`) y se identificó con **certificado digital**. Ya autenticado, la URL quedó en `bpm.alicante.es/OAC/TramitadorExt.jsp` con token de sesión `h` (no se guarda). Pantallas y estructura observadas en el tramitador (dominio `bpm.alicante.es`, aplicación GWT):
- «Certificado de empadronamiento (Principal) - Generar documento : Seleccionar tipo de Certificado»: select `ES02TIPO` con `INDIVIDUAL`, `INDIVIDUAL HISTÓRICO`, `COLECTIVO NOMBRE`, `COLECTIVO NÚMERO`; campos del trámite `ES02TIDO`, `ES02PROC`, `ES02CHKV`, `ES02CORR`, `ES02DERT`, `ES02IDI`, `ES02DERV` (e internos `AUD_ACCIO`, `CLAU`, `ROL`, `USER`, `VALORSINICIALS`); botones GWT `Retroceder`, `Cerrar`, `Guardar`, `Siguiente` (`PanellJVariable_botoRetrocedir/Cancelar/Guardar/Aceptar`). El dueño eligió `INDIVIDUAL`.
- «… : Confeccionar Documento»: mensaje «Se está generando el documento. Espere por favor.».
- «… : Firma con sello de órgano»: «Firmado 0 de 1» y botón `Siguiente`.
- Al pulsar `Siguiente` la persona: apareció el PDF (justificante) y al pulsar `Siguiente` el tramitador volvió a «Seleccionar tipo de Certificado».
- No se observó pago; no se recorrió Cl@ve en esta pasada (sí certificado); la pantalla de identificación no se leyó.

L3 (decisiones en chat, 2026-12-21): legal →
> Anotar aviso del portal + robots 404 en la fila
método → `Certificado digital`; pantalla previa al login → `Redirigió a Cl@ve / AutoFirma`. Hallazgos de la comprobación legal: `https://bpm.alicante.es/robots.txt` responde **404**; el aviso legal del portal (`https://www.alicante.es/es/contenidos/aviso-legal`) declara dominios `www.alicante.es`, `www.alacant.es` y `sedeelectronica.alicante.es` y **no menciona `bpm.alicante.es`**; el tramitador no muestra enlace ni texto de aviso legal.

L4 (decisiones técnicas del agente, 2026-12-21): (a) la entrada del catálogo usa la StartURL limpia sin token `h`; `bpm.alicante.es` va en `SedeDomains` y la política protege la entrada sin `h` como identificación (regla análoga a la de `w2`, sin excepciones ad hoc en el código de catálogo); (b) la fase de firma se detecta por los marcadores observados de la página («Firma con sello de órgano», «Firmado N de M») porque el botón que sella se llama `Siguiente` y no coincide con las etiquetas de firma ni de presentación: en fase de firma la CLI no pulsa ningún botón, lo pulsa la persona; (c) `Methods` declara `clave` y `certificate` (documentado en la fila legal y en el arranque del trámite) con el comentario de que el recorrido real observado fue con certificado digital y Cl@ve no se recorrió.

L5 (evidencia observada al cierre de TRAMITA-05, 2026-12-21): T1–T3 implementados y revisados. Docs: `docs/legal.md` fila SRC-BPM anotada (aviso legal del portal leído el 2026-12-21, no lista `bpm.alicante.es`; `robots.txt` 404; instrucción del dueño en chat; firmante/fecha 2026-12-11 intactos), `docs/sources.md#tramitar` con el recorrido (sin token `h` ni datos personales) y `docs/feature-map.md` al día. Catálogo: `internal/tramitar/catalog/empadronamiento.go` (ES02, StartURL limpia, `SedeDomains` bpm, `NeedsSignature: true`, botones observados, `Methods` clave+certificado con comentario de recorrido con certificado) registrado; `do-list` goldens regenerados; ayuda de `do` y comentarios al día; `TestSampleRealDoEntriesMatchTheRealCatalog` ata la muestra al catálogo real. Salvaguardas: `internal/tramitar/policy.go` clasifica `bpm.alicante.es` como identificación salvo path exacto `/OAC/TramitadorExt.jsp` con `h` no vacío (malformadas y trucos → identificación); `internal/browser` detecta la fase de firma por marcadores observados solo en sesiones con `NeedsSignature` (hilado en start y reconexión) y `Click`/`Fill` rechazan la fase de firma con error tipado antes de pulsar/escribir. Review adversarial `jd-judge-a` en dos rondas (`odd/reviews/TRAMITA-05.md`): JD-A-001..005 (LOW) y JD-A-006 (NIT) corregidos y verificados (simetría `Fill`, path `bpm` estricto, test de malformadas, marcadores acotados, docs coherentes). Gate del padre `bash scripts/check.sh > check.log 2>&1` → EXIT=0 (12m27s antes de correcciones; 9m11s final); `check.log` restaurado con `git checkout dev -- check.log`. `make browser-e2e` verde. `docs/ARRANQUE.md` sin tocar.
