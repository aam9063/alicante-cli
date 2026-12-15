# SPIKE-15 · review

Descubrimiento en origen de las fuentes de deportes (ola 5C): 26 recursos de
`www.alicante.es`, y las dos superficies que no se pudieron leer
(`deporte-escolar.alicante.es` parada por 429 y `w2.alicante.es/ciudadano/` sin
respuesta observable). Rama `al/spike-15-deportes`, worktree
`alicante-cli-wt/spike-15`, commit `ed014ed` más la ronda de correcciones.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), sobre `git show ed014ed` y los archivos del worktree. Una ronda
de correcciones.

## Veredicto

**Aprobado tras corregir.** Lo confirmado en la revisión, comprobado de forma
programática: las **siete celdas de firma** de `docs/legal.md` de las filas
`SRC-DEP-*` quedaron **byte a byte idénticas**; el número de columnas de cada
fila editada no cambió (12 campos), así que `scripts/check_legal.sh` sigue
parseando la tabla; **no hay** teléfonos, correos ni DNI en el diff; la decisión
del dueño del 2026-12-15 («ningún nombre de ninguna persona, ni menor ni
adulta») está registrada de forma consistente en el spike y en la celda de datos
personales de SRC-DEP-ESC; y las specs S1, S2, S3, S5, S6 y S7 son **verbatim**
contra `docs/ARRANQUE.md` (líneas 848, 134/138, 945-953, 786, 554 y 1073).

Queda pendiente lo que el propio spike declara como no verificado y no puede
resolver un PR de documentación: la forma de
`https://deporte-escolar.alicante.es/es/tournaments` (429 a la tercera petición
del host) y cualquier observación de `w2.alicante.es/ciudadano/` (fetch fallido,
estado desconocido). Ninguna de las dos se da por buena en el texto.

## Hallazgos

- **JD-A-001 · medio · `odd/tasks/SPIKE-15-deportes.md` (S4).** El extracto
  etiquetado «verbatim» de §5.1 omitía la fila `sports track`, que está en el
  mismo bloque de `docs/ARRANQUE.md` (línea 287) y es DEP-09 de esta ola.
  *Corregido:* la fila se añadió con su texto exacto.

- **JD-A-002 · medio · `docs/spikes/SPIKE-15-deportes.md` §3.** El texto decía
  «enlaza **28 fichas**» y acto seguido enumeraba 24, sin decir que el censo era
  exhaustivo. *Corregido:* son **27 fichas** (28 enlaces menos la guía a sí
  misma) y la enumeración ahora suma 27: 2 piscinas, el complejo Monte Tossal,
  10 polideportivos, 4 pabellones, 3 campos de fútbol, 2 ciudades deportivas, el
  centro de tecnificación, el estadio, la zona de la playa y las 2 oficinas.

- **JD-A-003 · medio · `docs/spikes/SPIKE-15-deportes.md`.** El spike hablaba de
  «las capturas» y de sus tokens de `scan_pii` como si estuvieran en el repo, y
  no había ninguna captura versionada: los números no eran corroborables desde
  el repositorio. *Corregido:* el spike dice ahora que las capturas en crudo se
  tomaron en un directorio de trabajo y **no se versionan en este PR** (cada
  tarea de la ola guardará las suyas, anonimizadas, en `testdata/<fuente>/`),
  y se añadió la **§9 con el registro de las 26 peticiones** (URL, estado y
  bytes), que es la evidencia de todos los tamaños citados.

- **JD-A-004 · bajo · `docs/spikes/SPIKE-15-deportes.md`.** Los 26 recursos no
  eran enumerables por separado (las URLs explícitas sumaban unas 23 y no se
  sabía si las fichas de ejemplo se habían pedido). *Corregido:* la §9 los
  numera uno a uno con su estado y sus bytes, y declara aparte las peticiones
  fuera de `www.alicante.es` con sus tamaños desconocidos.

- **JD-A-005 · bajo · `docs/spikes/SPIKE-15-deportes.md` §1.** El enlace roto
  que publica la propia página se citaba con el nombre de usuario de una ruta
  local de Windows (`C:/Users/…/Downloads/...`), que puede contener un nombre de
  persona. *Corregido:* redactado como `C:/Users/<usuario>/…`, conservando la
  observación (el portal publica un enlace a un fichero local que no se sigue ni
  se sirve).

- **JD-A-006 · bajo · `docs/spikes/SPIKE-15-deportes.md` y
  `odd/tasks/SPIKE-15-deportes.md`.** `w2.alicante.es/ciudadano/` aparecía como
  «bloqueada» cuando lo observado es un fetch fallido con estado desconocido: no
  hubo 403, 429 ni WAF. Sólo `deporte-escolar.alicante.es` tiene un bloqueo
  confirmado (429). *Corregido:* el texto reserva «bloqueo» para el 429 y dice
  «sin respuesta observable» para `w2`.

- **JD-A-007 · bajo · `odd/tasks/SPIKE-15-deportes.md` (cabecera).** La cabecera
  era un párrafo de seis líneas; las tareas hermanas usan dos o tres. *Corregido:*
  título, rama/worktree y superficie, y la línea de modelo y salida.

- **JD-A-008 · bajo · `odd/tasks/SPIKE-15-deportes.md` (L1).** La cita «verbatim»
  llevaba un marcador de elisión y una frase que no era contigua en el mensaje
  del dueño. *Corregido:* L1 es la cita contigua de la petición y la regla de
  método va aparte como L1b, también verbatim.

- **JD-A-009 · bajo · `docs/spikes/SPIKE-15-deportes.md` §1.** «No publica:
  plazas ni cupos (viven en `w2`, tras login)» presentaba como observación un
  paréntesis que es inferencia. *Corregido:* se dice que no aparecen en la
  página y que lo probable es que estén en `w2` tras login, pero que eso no se
  observó.

- **JD-A-010 · bajo · `docs/spikes/SPIKE-15-deportes.md` §1 y fila legal
  SRC-DEP-WEB.** «18 PDF por programa» no cuadraba con los 9 grupos enumerados.
  *Corregido:* son **18 ficheros PDF** con sufijos de versión `_1`/`_2`/`_3`/`_5`
  (la razón de que 9 programas den 18 enlaces), dicho igual en el spike y en la
  fila legal.
