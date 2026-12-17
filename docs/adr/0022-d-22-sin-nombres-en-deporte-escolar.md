# D-22 · Nombres de deportistas del Deporte Escolar: no, equipos, centros y categorías

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El Deporte Escolar trata con menores: sus calendarios y clasificaciones
combinan equipos, centros educativos y categorías, y las clasificaciones
pueden venir con nombres de menores. Recoger, guardar, mostrar o indexar
nombres de personas no es una consulta de datos publicados: es tratamiento de
datos personales, y en el caso de menores no cabe opt-in posible.

## Decisión

No: equipos, centros y categorías.

## Consecuencias

- La fila SRC-DEP-ESC de `docs/legal.md` es más estricta todavía que la
  decisión de la tabla: la decisión del dueño de 2026-12-15 es ningún nombre
  de ninguna persona, ni menor ni adulta. El nivel de detalle queda limitado a
  equipos y centros; ningún nombre guardado, mostrado ni indexado.
- La vigilancia `sports-school` de `internal/watch/kind.go` usa
  `SubjectSportCategory` como sujeto: la categoría deportiva es la entidad del
  aviso, no la persona. Un `notice` nunca lleva datos personales (P-07).
- El comando `school` (alias `deporte-escolar`, `escolar`) ya está registrado
  en `internal/cli/commands.go` (grupo `deportes`, familia `sports`) con la
  trampa anotada en `docs/feature-map.md`: nunca guarda ni muestra nombres de
  deportistas. El paquete fuente y el cuerpo de la salida llegan con la Ola 5C
  (DEP-05); cuando exista, seguirá esta restricción.
- La salida de clasificaciones es por equipo y centro, con su categoría y su
  deporte como parámetros (`--sport`, `--category`), nunca por persona.
- `scripts/scan_pii.sh` vela porque ningún dato personal se cuela en el
  repositorio; aplica igual a las capturas del Deporte Escolar cuando se
  añadan a `testdata/`.
- Mostrar nombres de deportistas necesitaría una decisión nueva, no una
  ampliación de esta.
