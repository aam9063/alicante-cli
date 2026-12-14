# Captura de los avisos de incidencias · ENV-03 (2026-12-14)

Respuesta real de `www.alicante.es` del 14-12-2026, guardada tal como llegó
salvo el anonimizado.

- **Origen:** el inventario nombra la página de avisos como `/es/node/8136`, y
  hoy ese nodo responde **301** a
  `https://www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion`
  (200, 84 782 bytes). La captura es la del destino, con la redirección
  anotada en el comentario de cabecera: el nodo cambió de ruta, no de
  contenido, y el parser no puede asumir la URL del inventario.
- **Comentario de captura inyectado:** la primera línea
  `<!-- Captura ENV-03 (2026-12-14): <URL> (vía /es/node/8136, 301; completa) -->`
  **no** viene del servidor.
- **Anonimizado:** `scripts/scan_pii.sh` es el juez y pasa limpio. Los
  teléfonos que publica la página —el 010 del Servicio de Atención Telefónica,
  el del pie del portal y los de las concesionarias— van como
  `[[TELEFONO_OCULTO]]`.

## Qué publica

Es una ficha de **trámite** (`node-type-tramites`), y los canales **no están
en campos**: viven en la prosa de `field-name-field-tramite-descripcion`, en
una lista «¿Dónde pueden presentarse?»:

1. El **formulario** de avisos e incidencias (`/es/formularios/…`).
2. Las **redes sociales** del SAIC.
3. El **Servicio de Atención Telefónica 010**, con su número.
4. Presencialmente, con **cita previa** en las **OAC**, con modelo de
   solicitud.
5. La **Sede Electrónica**.
6. Después, en un párrafo aparte, los canales de las **concesionarias**: Aguas
   de Alicante (alcantarillado, imbornales), limpieza pública «Tú haces
   Alicante» (WhatsApp y teléfono) y plagas de la Mancomunidad de l'Alacantí.

## Lo que esto fija para el comando

- **Es solo handoff** (S1, S3): el aviso es una **escritura** en un formulario
  ajeno, así que el comando sirve los canales publicados —con su enlace y, si
  la página lo publica, su teléfono— y **no envía nada**, ni siquiera una
  prueba.
- Los canales salen de la **prosa**, no de campos: el parser tiene que leer la
  lista y los enlaces del párrafo, y **citar**: ni agrupa «por tipo de
  incidencia» ni decide cuál te toca.
- Los teléfonos se sirven **tal como la página los escribe** (con sus puntos o
  espacios); la captura los enmascara, así que los tests fijan la **forma**,
  nunca los dígitos.
