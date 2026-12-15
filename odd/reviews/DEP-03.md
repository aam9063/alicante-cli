# DEP-03 · review

Instalaciones deportivas y cuenta de persona usuaria: `sports facilities [--kind]
[--open-now]` (alias `deportes instalaciones`) y `sports account` (alias
`deportes cuenta`), con el paquete `internal/source/dep-web/` y sus capturas en
`testdata/dep-web/`. Rama `al/dep-03`, worktree `alicante-cli-wt/dep-03`, ola 5C
(deportes), sobre `dev` rebasado (`692a0c7`).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), sobre el commit de la tarea y con el binario contra las capturas
servidas en `127.0.0.1`. Una ronda de correcciones. La decisión de los nombres
oficiales de instalaciones la ratificó el dueño en chat el 2026-12-15.

## Veredicto

**Aprobado tras corregir.** Lo que el juez comprobó ejecutando (no leyendo):
`scan_pii.sh`, `check_legal.sh`, `lint_comments.sh` e `internal/archtest` en
verde; la celda de firma de la fila SRC-DEP-WEB idéntica byte a byte a `dev` y
12 columnas conservadas; `open_now` es `null` en el esquema, en el código, en los
tres tests, en la tool MCP y en el golden (nunca se calcula) y las dos ausencias
salen como aviso; el emparejamiento de horarios con su piscina es el de la
captura (fechas de entrada en vigor 2026-09-07 en Luis Asensi y 2026-09-28 en Vía
Parque, estados «cerrada» literales, empate o una sola palabra no pega nada); tres
fichas comprobadas a mano (Monte Tossal, Luis Asensi, Vía Parque: nombre, tipo,
calle, número, código postal y horario son los del HTML); la guía da 27 fichas
(28 enlaces menos el de la propia guía); los dos comandos y sus alias están en el
índice y la ayuda, con render legible, `--json`, `--jsonl`, esquema y golden; la
tool MCP es de solo lectura y su test llama al handler; y las cifras del golden
de la cuenta ya son las diez reales.

## Hallazgos

- **JD-A-001 · medio · nombres de persona en la salida.** Las fichas llevan el
  nombre oficial con nombre de persona (Luis Asensi, Joaquín Villar, Pitiu
  Rochel, Sandra Paños, José Antonio Chicoy, Nacho Novoa, Antonio Valls) y la
  instrucción del dueño («ningún nombre de ninguna persona, ni menor ni adulta»)
  lo prohibía literalmente; el escritor lo resolvió por su cuenta. *Corregido con
  el dueño:* preguntado en chat el 2026-12-15, **ratificó dejarlos** por ser el
  nombre oficial de la instalación. Queda anotado en la fila SRC-DEP-WEB de
  `docs/legal.md` y en L3 de la tarea; lo que sigue prohibido es el dato de
  cualquier persona.

- **JD-A-002 · bajo · `internal/source/dep-web/client.go`.** El cliente de
  producción importaba el paquete `testing` para saltar el Crawl-delay en las
  pruebas. *Corregido:* el retardo se salta cuando la base es loopback (la espera
  protege al host real; un servidor de fixtures en `127.0.0.1` no se rastrea) y
  `testing` sale del cliente.

- **JD-A-003 · bajo · `internal/source/dep-web/parse_hours.go`.** `titleCase` era
  una función que no hacía nada y su comentario describía un comportamiento que
  no implementaba. *Corregido:* borrada; se usa la coincidencia tal cual.

- **JD-A-004 · bajo · `internal/source/dep-web/parse_hours.go`.** El párrafo «a
  partir del …» sólo fechaba las líneas que venían después; si el portal lo
  moviera debajo de la lista, las fechas de entrada en vigor desaparecerían en
  silencio, que es justo el calendario que pidió el dueño. *Corregido:* si una
  instalación ya tiene líneas sin fecha y el párrafo con fecha llega después, el
  parser para con `source_changed` y dice a qué instalación le pasa, con su test.

- **JD-A-005 · bajo · `internal/cli/sports_test.go` y goldens de la cuenta.** La
  muestra hecha a mano llevaba 3 puntos de tramitación y el binario sirve 10.
  *Corregido:* la muestra lleva los 10 reales y los tres goldens de
  `sports-account` se regeneraron; sólo cambiaron esos tres.

- **JD-A-006 · bajo · `internal/cli/sports.go`.** Una consulta en frío tarda unos
  minutos (guía + 27 fichas + noticia, con 10 s de Crawl-delay entre peticiones)
  sin decir nada a la persona. *Corregido:* la ayuda del comando lo dice (la
  primera consulta sin caché tarda unos minutos y por qué).

- **JD-A-007 · bajo · rama sin rebasar.** La rama salía de `83c31de` y `dev` ya
  estaba en `692a0c7`. *Corregido:* rebase sobre `dev` antes del PR.
