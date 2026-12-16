# DEP-04 · review

Los precios públicos y las devoluciones de las instalaciones deportivas:
`sports prices [--activity TEXTO] [--resident]` (alias `deportes precios`) y
`sports refund` (alias `deportes devoluciones`), citados artículo por artículo de
la ordenanza del precio público y del reglamento de uso. Rama `al/dep-04`,
worktree `alicante-cli-wt/dep-04`, ola 5C (deportes).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra las capturas servidas en `127.0.0.1` y los
dos motores de `pdftext` (con `pdftotext` y sin él). Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez verificó ejecutando: los tests de los paquetes
pasan con `pdftotext` y sin él (`check_pdf_engine.sh` OK, sin skips);
`scan_pii`, `check_legal`, `check_feature_map`, `lint_comments`, `archtest` y
`gofmt` en verde; la fila SRC-DEP-NORMA conserva su número de columnas y su firma
byte a byte igual a `dev`; la salida real valida contra los dos esquemas nuevos;
los alias `deportes precios`/`devoluciones` imprimen lo mismo; `--activity "PÁDEL"`
pliega acentos; flag desconocido → código 2; `--offline` → código 6; los goldens
de índice/ayuda respetan los atajos congelados; las tools MCP llaman al handler;
la identidad de las dos normas (BOP nº 243 de 21-12-2015 y BOP nº 244 de
24-12-2021), los porcentajes y los bloques romanos I–X son los de los PDF
capturados.

## Hallazgos

- **JD-A-001 · alto · el bloque de tarifa X se comía la sección C) DEVOLUCIÓN DE
  PRECIOS PÚBLICOS.** `tariffEnd` cortaba en `ARTÍCULO 6º`, que va después de C).
  *Corregido:* la tabla acaba en `C) DEVOLUCIÓN DE PRECIOS PÚBLICOS`; test de
  regresión que exige que ningún bloque de tarifa contenga «DEVOLUCIÓN».

- **JD-A-002 · alto · las referencias en línea re-partían los artículos.** El
  regex de encabezado casaba «el artículo 46.3 del R.D.L.» dentro de una frase y
  atribuía la regla 28.5 al artículo 46. *Corregido:* solo son encabezados los
  «Artículo N» al principio de frase (o tras dos puntos) seguidos de título con
  mayúscula; tests que fijan 28.5→28 y la de prescripción médica→19.

- **JD-A-003 · medio · «baja» en su sentido equivocado.** Salían como reglas de
  baja «baja velocidad» (artículo 46) y «baja afluencia» (48 y 52).
  *Corregido:* `refundTopic` exige el sentido operativo («dados de baja», «baja
  voluntaria», «solicitud de baja»…); test que rechaza las dos frases.

- **JD-A-004 · medio · frases «literales» corruptas.** `splitSentences` cortaba en
  abreviaturas («Excmo. ») y los sellos de margen se pegaban a la frase
  («Concejalía de Haciendaprecios públicos»). *Corregido:* `normaFlow` quita los
  sellos de margen («Concejalía de Hacienda», «APROBACIÓN:», «PUBLICACIÓN:») y
  `splitSentences` protege las abreviaturas conocidas.

- **JD-A-005 · medio · `requires_empadronamiento` por frase contradecía el
  preámbulo.** A.1.1 da el bloque a quien, «estando empadronados en la ciudad de
  Alicante», acredite alguna circunstancia, pero la bandera era por frase y
  `--resident` tiraba familias numerosas. *Corregido:* todo el bloque A.1.1 lleva
  `requires_empadronamiento: true` (texto verbatim).

- **JD-A-006 · medio · el camino de degrado no se probaba.** *Corregido:* tests
  unitarios de los dos parsers con texto sin anclas y test de app que sirve otro
  PDF en la URL de la ordenanza y exige el aviso de degrado, el enlace y las
  listas vacías; se quitó la asignación muerta del degrado.

- **JD-A-007 · bajo · redacción sintetizada de elegibilidad.** El aviso decía «(o
  licencia federativa por club de la ciudad, donde el texto lo dice)», que no es
  del A.1.1. *Corregido:* el aviso dice solo lo que el texto dice (empadronamiento
  en la ciudad de Alicante).

- **JD-A-008 · bajo · código muerto.** `NormaIdentity.UpdatedAt` nunca se leía y
  había una asignación inmediatamente sobrescrita. *Corregido:* campo y asignación
  fuera.

- **JD-A-009 · bajo · fecha de aprobación sin etiqueta y mezclada.** Los sellos
  de margen partían la frase del Pleno de 29-10-2015 y salía la definitiva sin
  etiqueta. *Corregido:* al quitar los sellos en `normaFlow` la fecha servida es
  la inicial que el documento escribe primero (29 de octubre de 2015).

- **JD-A-010 · bajo · Feature Map y fila legal hablaban de «textos extraídos» en
  `testdata/dep-norma/`** que no existen (los tests extraen del PDF). *Corregido:*
  la redacción dice lo que hay (HTML anonimizados + PDF).

- **JD-A-011 · bajo · comentarios.** El comentario suelto «textOf is in sports.go
  already…» y las cabeceras de `internal/cli/sports.go` y
  `internal/mcp/tools_deportes.go` al día (todas las filas de deportes).

- **JD-A-012 · bajo · evidencia.** Este informe; el `check.log` queda sin
  versionar como en los PR anteriores.
