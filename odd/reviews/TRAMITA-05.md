# TRAMITA-05 · review

Primer trámite real del BPM en el catálogo de `tramitar`: **certificado de
empadronamiento** (`bpm.alicante.es/OAC/TramitadorExt.jsp`, trámite `ES02`),
tras el recorrido real del dueño con certificado digital el 2026-12-21.
Entrada nueva `internal/tramitar/catalog/empadronamiento.go` (StartURL limpia
`…?idioma=es&texpcod=ES02&useClave=true`, `SedeDomains` `bpm.alicante.es`,
`NeedsSignature: true`, botones observados `Retroceder`, `Cerrar`,
`Guardar`, `Siguiente`, `Methods` clave+certificado con el comentario de que
el recorrido fue con certificado y Cl@ve no se recorrió; lo no observado se
dice), registro y tests/goldens (`do-list` regenerados con una muestra atada
al catálogo real), ayuda de `do` y comentarios al día.

Docs: `docs/legal.md` fila SRC-BPM anotada con la lectura del 2026-12-21
(aviso legal del portal leído, que declara `www.alicante.es`,
`www.alacant.es` y `sedeelectronica.alicante.es` y **no** lista
`bpm.alicante.es`; `robots.txt` de `bpm` → 404; instrucción expresa del dueño
en chat «Anotar aviso del portal + robots 404 en la fila»), sin tocar firmante
ni fecha de la firma del 2026-12-11 y sin inventar cita de la Ley 37/2007 para
esta fila; `docs/sources.md#tramitar` con el recorrido observado (URLs sin
token, GWT, pantallas, campos, botones, firma con sello de órgano «Firmado 0
de 1», PDF y vuelta al paso 1; sin datos personales ni token `h`); y
`docs/feature-map.md` al día.

Salvaguardas nuevas (T3): en `internal/tramitar/policy.go` toda URL de
`bpm.alicante.es` es identificación salvo path exacto
`/OAC/TramitadorExt.jsp` con parámetro `h` no vacío (que cae a la regla de
sede solo si el trámite declara el host), conservando la regla de `w2`,
Cl@ve/FNMT/eIDAS/AutoFirma y loopback. En `internal/browser`: la fase de firma
se detecta por los marcadores observados («Firma con sello de órgano» /
«Firmado N de M», solo booleanos) y `Click` y `Fill` rechazan la página de
firma con error tipado antes de evaluar ningún script; los marcadores solo se
sondean en sesiones cuyo trámite tiene `NeedsSignature`, hilado catálogo →
`TramitarDriverOptions` → `browser.Options` → `Session` en `start` y
reconexión. Rama `al/tramita-05` desde `dev` (`482dd3a`).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), dos rondas (la segunda de re-judgment tras las correcciones).
Gate del padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (12m 27s
antes de las correcciones; 9m 11s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH. La revisión
verificó la salvaguarda de la entrada `bpm` (conservadora en paths, barras
extra, `%2f/%5c`, dot-segments, query malformada o `h` vacío/fragmento), la
simetría `Click`/`Fill` en fase de firma, el hilado de `NeedsSignature` en
arranque y reconexión, la honestidad legal y del recorrido (sin token ni datos
personales) y la ausencia de regresiones; los cinco LOW y el NIT de la primera
ronda quedaron corregidos y verificados en la ronda 2.

## Hallazgos

- **JD-A-001 (LOW, corregido)** — `Fill` no tenía la guardia de fase de firma
  que sí tenía `Click`. Ahora ambos llaman a `refuseSignaturePage` antes de
  tocar campos/pulsar (mismo error tipado de botón de firma, mensaje ampliado
  también a escritura); tests `TestFillRefusesWriteOnSignaturePage`,
  `TestFillWritesOnNormalFormPage` y e2e.
- **JD-A-002 (LOW, corregido)** — `path.Clean` hacía que
  `/OAC/TramitadorExt.jsp/?h=1` y `/OAC//TramitadorExt.jsp?h=1` clasificaran
  como sede. La regla exige ahora `rawPath == escapedPath ==
  /OAC/TramitadorExt.jsp` y `h` no vacío; casos de frontera añadidos (barra
  final/doble, mayúsculas, `%4F`, barra invertida).
- **JD-A-003 (LOW, corregido)** — La rama de URL malformada en `bpm` no tenía
  test y la asimetría con `w2` (malformada `w2` sigue `outside`, ambas seguras
  porque `outside` rechaza todo) no estaba dicha; añadidos
  `TestClassifyURLMalformedBPMURLStaysIdentification` y el comentario.
- **JD-A-004 (LOW, corregido)** — Los marcadores de firma se sondeaban en toda
  sesión (falso positivo posible solo-availability). Ahora se acotan a
  trámites con `NeedsSignature: true`, hilado en start y reconexión;
  `TestTramitarSessionThreadsNeedsSignatureToTheBrowser` y
  `TestSignatureMarkersAreNotProbedOnANonSignatureSession`.
- **JD-A-005 (LOW, corregido)** — La fila SRC-BPM de `docs/legal.md` decía a la
  vez «leído el 2026-12-21» y «sin lectura en origen»; reescrito a «sin
  lectura en origen hasta el 2026-12-21», conservando firmante/fecha del
  2026-12-11 y la instrucción del dueño.
- **JD-A-006 (NIT, corregido)** — `docs/feature-map.md` (Trampas de `do`)
  tenía una contradicción momentánea «dos trámites» + tercero; reescrito a una
  frase coherente de tres trámites.

## Residuales anotados (no bloqueantes)

- Los marcadores de firma se detectan por texto/título visible observado; si
  el BPM cambia el rótulo, las protecciones de path y de etiquetas de firma
  siguen aplicando pero el `Siguiente` de sello requeriría revisar el marcador.
- En reconexión, si un trámite se quitara del catálogo, la sesión se trata
  como no-firma (los marcadores no se sondean); path y botones de firma siguen
  protegidos.
- Espejos de helpers y deudas previas de `tramitar` ya anotadas en reviews
  anteriores.

## Verificación observada

- RED del worker: `TestClassifyURLBPMEntryRule` fallaba al clasificar como
  sede la entrada sin `h` y los paths con barras extra/`%4F`;
  `TestFillRefusesWriteOnSignaturePage` fallaba con error nil en los tres
  casos de firma; `TestSignatureMarkersAreNotProbedOnANonSignatureSession`
  devolvía `signature` en una sesión sin firma; `TestDoListEndToEndRealCatalog`
  quedó rojo antes de la muestra/goldens de 3 trámites. GREEN tras las
  correcciones en los paquetes `tramitar`, `tramitar/catalog`, `browser`
  (unidad y `-tags browser`), `app`, `cli`, `mcp`, `tui` y `archtest`.
- `gofmt -l` vacío; `go vet` y `staticcheck` de `internal/tramitar`,
  `internal/browser` e `internal/app` ok; `make golden` sin deltas fuera de los
  tres `do-list`; `make browser-e2e` ok.
- Re-judgment ronda 2: JD-A-001..006 verificados; sin tests debilitados ni
  datos personales/tokens en docs, goldens o `testdata/`.
- `check.log` restaurado con `git checkout dev -- check.log`.
