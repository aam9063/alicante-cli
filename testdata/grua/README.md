# Capturas de grúa y objetos perdidos · DIA-06 (2026-12-13)

Tres respuestas reales de `www.alicante.es` del 13-12-2026, guardadas tal como
llegaron salvo el anonimizado. Son las únicas fuentes de DIA-06, y son de
**tres tipos de contenido distintos**: comprobarlo antes de escribir un parser
es parte de la tarea.

- **Comentario de captura inyectado:** cada fichero lleva como primera línea
  `<!-- Captura DIA-06 (2026-12-13): <URL> (completa) -->`, que **no** viene
  del servidor.
- **Anonimizado:** `scripts/scan_pii.sh` es el juez y pasa limpio. Los
  teléfonos del depósito y del pie del portal van como `[[TELEFONO_OCULTO]]` y
  el correo del depósito como `[[CORREO_OCULTO]]`.

## Ficheros y qué trae cada uno

### `grua/retirada-deposito-mal-estacionado.html` — 70 423 B

Ficha de **trámite** (`node-type-tramites`), la que explica cómo retirar un
vehículo mal estacionado. Trae, en texto:

- `field-name-field-tramite-descripcion`: qué hacer, **dónde** («Depósito
  Municipal de Vehículos de la calle Metalurgias s/n»), y las **tasas**, en
  `<li>`: retirada 51,81 € / 106,09 € / 159,14 € según el vehículo,
  almacenaje 10,61 € / 21,22 € / 31,83 € por día, inmovilización 53,05 €.
  Con la línea «consulte la ordenanza fiscal», que es donde manda la fuente.
- `field-name-field-tramite-documentacion`: la documentación a presentar
  (DNI y permiso de conducir, permiso de circulación, ITV, seguro; y
  autorización del titular si no es su propietario).
- `field-name-field-tramite-anexos`: el PDF de autorización de retirada.
- **El horario del depósito no está aquí**: está en su ficha de equipamiento
  (`grua/deposito-municipal-vehiculos-babel.html`).

### `grua/deposito-municipal-vehiculos-babel.html` — 66 396 B

Ficha de **equipamiento** (`node-type-equipamientos`), la del depósito. Trae
la dirección (calle Metalúrgicas nº 1, CP 03008), el barrio, el teléfono y el
correo, y el horario en `field-name-field-equipamiento-horario`, que dice,
literalmente, «**Nunca cierra.**». Es la misma forma que ya parsea
`internal/source/equip` (DIA-02): este comando la reutiliza en vez de copiarla.

### `perdidos/objetos-perdidos.html` — 61 643 B

Página de **contenido** (`node-type-contenidos`), **no** una ficha de trámite.
Cuerpo Drupal estándar con: qué hacer si encontrás algo (entregarlo a un
agente), cómo llega la devolución (correo; si no residís en Alicante, a la
Policía Local de tu municipio; si sos extranjero, a la oficina consular), el
horario de atención presencial (8:00 a 13:30, sábados/domingos/festivos
cerrado), la oficina (Avda. D. Julián Besteiro nº 15, Edificio Jefatura
Policía Local) y el aviso de que la consulta en línea «en breve» estará.

**No publica** teléfono propio de la oficina, ni tasas, ni consulta en línea.

## Lo que esto fija para el parser

- `towing` y `lost-found` **no comparten forma**: una es `tramites`, la otra
  `contenidos`. Dos parsers, no uno con dos modos.
- Las tasas se sirven **verbatim** y con la remisión a la ordenanza fiscal que
  la propia ficha hace: el comando no calcula importes ni los resume.
- El horario del depósito viene de la ficha de equipamiento ya existente, con
  su fuente y su fecha, no duplicado a mano.
