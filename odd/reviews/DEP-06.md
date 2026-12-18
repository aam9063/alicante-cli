# DEP-06 · review

La burocracia de las entidades deportivas: `sports entities
[reservations|events|campus|grants]` (alias `deportes entidades`), con las filas
del listado de trámites clasificadas por sección, la portada de las bases de
reservas 2026/2027 y el hub de subvenciones. Rama `al/dep-06`, worktree
`alicante-cli-wt/dep-06`, ola 5C (deportes).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra las capturas servidas en `127.0.0.1` y los
dos motores de `pdftext` (con `pdftotext` y sin él). Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez verificó ejecutando: tests en verde con los dos
motores, `scan_pii`/`check_legal`/`check_feature_map`/`lint_comments`/`archtest`/
`gofmt`/`staticcheck` en verde, las firmas de las filas `SRC-DEP-ENT` y
`SRC-DEP-SUBV` byte a byte iguales a `dev` con sus columnas, `--offline` sin caché
→ código 6 y sección desconocida → código 2 nombrando las cuatro, el refactor de
`parseTramitesCalendar` es equivalente para DEP-01 (tests del calendario en verde) y
la fila retirada de `TestFamilyRoutesRunTheRow` era la del puntero a no
implementado (el alias queda cubierto por su test de igualdad).

## Hallazgos

- **JD-A-001 · alto · el título de las bases se servía truncado.** El índice
  `strings.Index(flow, "TEMPORADA")` encontraba el primer «TEMPORADA» (dentro de
  «RESERVAS DE TEMPORADA») y el título perdía «, PARA DE ENTIDADES EN
  INSTALACIONES DEPORTIVAS MUNICIPALES DE ALICANTE». *Corregido:* el título es
  todo lo que la portada imprime hasta el final de la temporada que lo cierra
  (`TEMPORADA 2026/2027`), tomada de las posiciones de `basesSeason`; test que
  exige las cuatro partes del título.

- **JD-A-002 · alto · índice de la portada corrupto (6 de 12 secciones perdidas).**
  La clase de la regex se comía el número siguiente. *Corregido:* las secciones se
  parten por el patrón de numeración (`N. ` / `N.M. `) y el texto de cada una va
  hasta el número siguiente, con normalización de «9. 1» y «1 0.»; test que exige
  las doce por su nombre.

- **JD-A-003 · medio · el camino de degrado no tenía test de uso.** *Corregido:*
  test de app que sirve un PDF que no son las bases y un hub vacío: `bases` y `hub`
  a `null`, aviso con los dos enlaces y las filas del listado intactas.

- **JD-A-004 · medio · temporada inventada de reserva y posible panic.** El
  literal `" 2026/2027"` se añadía si la portada no nombraba temporada y el corte
  podía salirse del texto. *Corregido:* sin temporada en la portada → `errEntities
  Layout` (degrada); el título sale de las posiciones de la temporada.

- **JD-A-005 · bajo · `ReservasFichaURL` declarada sin uso.** *Corregido:* fuera el
  const.

- **JD-A-006 · bajo · campos sin leer en las dos estructuras.** *Corregido:*
  `BasesReservas` queda en `Title/Season/Sections/PDFURL/Degraded` y
  `SubvencionesHub` en `Title/Grants/PageURL/Degraded`.

- **JD-A-007 · bajo · seis filas del listado desaparecían en silencio.** 21 filas,
  15 servidas. *Corregido:* el aviso dice cuántas filas quedan fuera de las cuatro
  secciones y cuáles son, con test.

- **JD-A-008 · bajo · aserción débil de la tool MCP.** *Corregido:* el test decodifica
  el sobre y exige las nueve líneas del hub.

- **JD-A-009 · bajo · un documento que falla tumbaba todo el comando.** *Corregido:*
  un fallo de las bases o del hub se sirve como degrado con su enlace; las filas ya
  leídas siguen saliendo.

- **Nota · comentarios:** cabeceras de `internal/mcp/tools_deportes.go` y
  `tools_deportes_test.go` puestas al día con `sports_entities`.
