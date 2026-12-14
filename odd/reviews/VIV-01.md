# VIV-01 · review

`housing programs` y `housing requirements PROGRAMA`: los programas publicados
y sus requisitos citados. Rama `al/viv-01-programs`. Ola 5B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra las tres capturas servidas en
`127.0.0.1` —con y sin `pdftotext` en el PATH— y tiendas aisladas. Una ronda de
correcciones.

## Veredicto

**Aprobado tras corregir.** Sin bloqueantes. Lo que el dueño marcó como duro se
comprobó **con el binario** y aguanta:

- **Nunca se concluye elegibilidad**: ni en la ruta con PDF ni en la degradada.
  Los tests que lo pinnean (`internal/app/housing_test.go` — el fichero que
  AGENTS.md §5.1 nombra—, el golden y el test de stdout del CLI) son reales y no
  vacíos; el `grep` de las salidas y esquemas no encuentra «cumples», «tienes
  derecho», «puedes optar» ni equivalentes.
- **Ni ingresos, ni unidad de convivencia, ni situación de la persona**: no hay
  campo, ni flag, ni camino que los pida o guarde (test por reflexión).
- **Los requisitos llegan verbatim y con su cita correcta**: el revisor
  contrastó los textos servidos contra la extracción real del PDF; cada cláusula
  citada (8ª, 9ª común y su apartado C, 12ª, 13ª, 19ª, 20ª) coincide con lo
  publicado, sin duplicados ni invención, y el sello PortaFirmas se limpia sin
  perder prosa ni atribuir mal.
- **El handoff es honesto**: canales de la página, y la URL del tramitador con
  Cl@ve no existe en ninguna salida ni la parsea campo alguno.
- **La degradación sin `pdftotext` es la acordada**: exit 0 con los requisitos
  de la página, aviso que dice qué no se pudo leer, por qué, con el enlace al
  PDF y que `pdftotext` lo devuelve; **un fallo ajeno** (HTTP 500 en las bases)
  **no** degrada: sale con el error tipado (5). Página perdida → código 7.
- **Contratos**: `schemas/housing_program.json` es **byte a byte** el de `dev` y
  `alicante schema housing_program` lo sigue sirviendo; los ítems validan
  contra los dos ficheros nuevos; códigos 2/4/6/7 y `--json`/`--jsonl` como se
  especifica; la fila legal respeta la firma byte a byte.

Lo que había era **un camino de silencio** frente al propio compromiso de no
servir respuesta incompleta, y cuatro avisos. Todos cerrados.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/app/housing.go` (`sectionOf` y su llamada) | **El apartado específico de la cláusula 9ª se podía callar sin aviso**: si el encabezado del apartado en el PDF deja de plegarse al nombre publicado, `sectionOf` devolvía `found=false` y el código lo saltaba — la respuesta salía con los requisitos comunes y las demás cláusulas, **sin** el apartado del programa pedido, sin `source_changed`, sin aviso y sin contador. El comentario decía «el aviso lleva el resto» y ningún aviso llevaba nada. Es el «shorter answer» que el P-04 prohíbe. | **Corregido**: si las bases publican apartados y ninguno encaja con el programa pedido, el caso de uso corta con `source_changed` nombrando en el detalle los apartados que sí publica. Test `TestHousingRequirementsMissingSpecificSectionIsSourceChanged`. |
| JD-A-002 | aviso | `internal/source/pmva/parse_bases.go` (`clausesOf`) | (a) si en otra captura las últimas ocurrencias de dos cláusulas se cruzan, el corte `cleaned[c.headingEnd:end]` iba al revés y **hacía pánico** en vez de dar el fallo tipado; (b) el encabezado buscaba el primer punto en todo el cuerpo, y hay cláusulas sin punto final (la 27ª de la captura), así que se tragaba prosa. | **Corregido**: guarda de orden (corte antes que pánico) y el encabezado cierra en su primera línea cuando no hay punto. Tests del paquete en verde. |
| JD-A-003 | aviso | `docs/feature-map.md` | La celda Fuente decía «(ficha del censo, se lee para el handoff)» y el comando **no la lee**: `HousingSource` solo declara programas y bases, y el handoff sale de la página de programas. Contradecía la propia celda de trampas. | **Corregido**: dice que el parser del censo existe y está probado contra la captura, que **ningún caso de uso lo lee todavía** y que llega con VIV-02. |
| JD-A-004 | sugerencia | `internal/cli/housing.go` (`housingLong`) | La ayuda imprimía backticks literales (`\`programs\``). | **Corregido**: texto limpio. |
| JD-A-005 | sugerencia | aviso de `housing requirements` | S1 habla de programas «del Patronato y de la Generalitat» y esta ola sirve solo los tres del Patronato (correcto: SPIKE-14 probó que los de la Generalitat no están en esa página), pero ninguna salida lo decía, y el aviso mencionaba a la Generalitat solo como quien decide la elegibilidad. | **Corregido**: el aviso dice que los programas de la Generalitat no salen de esta página y que este comando no los sirve; llegarán con VIV-04. Goldens regenerados. |

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde; `go test ./internal/model/` verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0**, incluido
  `check_pdf_engine.sh`, que ahora lista `./internal/source/pmva/` y corre **sin
  ninguna herramienta de PDF en el PATH**.
- Con el binario y tiendas aisladas, contra las tres capturas en 127.0.0.1:
  - con `pdftotext`: `housing programs` (3 programas y el handoff) y
    `housing requirements emancipacion` citando página + cláusulas 9ª común, 9ª
    apartado C, 8ª, 12ª, 13ª, 19ª y 20ª;
  - con el PATH sin `/mingw64/bin` (**verificado que `pdftotext` no está**):
    exit 0 con los requisitos de la página y el aviso de lo que no se pudo leer
    (también dentro del sobre `--json`);
  - página perdida → código 7; bases con HTTP 500 → código 5 sin degradar;
    `--offline` en frío → código 6; programa desconocido → código 4 con los
    nombres publicados; nueve negativas de flags → código 2.
- `git diff docs/legal.md`: la celda de Firma de **todas** las filas SRC es byte
  a byte la de `dev`; la fila SRC-PMVA anota las lecturas del 2026-12-14 (los
  tres documentos con sus bytes y tipos, el PDF de 70 páginas con capa de texto)
  y su Paquete `internal/source/pmva/`; «por decidir» en 17 con la lista
  cuadrada.

## Lo que se dejó anotado a propósito

- **Los programas de la Generalitat** no se sirven aquí (no están en esa
  página); entran con VIV-04 y el aviso ya lo dice.
- **La ficha del censo** se parsea y se prueba, pero ningún caso de uso la lee
  todavía: es VIV-02.
- **El motor propio de `pdftext`** no decodifica el texto de estas bases (solo
  el sello): la degradación honesta es la respuesta y está probada; si algún día
  el motor Go aprende a leerlas, la respuesta gana las cláusulas sin cambiar
  nada.
