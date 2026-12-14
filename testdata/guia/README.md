# Capturas de la Guía Urbana · DIA-03 (2026-12-13)

Respuestas reales del servicio de direcciones de `guiaurbana.alicante.es` del
13-12-2026, guardadas **exactamente** como llegaron (JSON, sin recortes): son
la única fuente del callejero oficial y el parser se prueba contra ellas.

- **Sin anonimizado necesario:** no llevan datos personales. `scan_pii` pasa
  limpio sin tocar un byte.
- **Sin comentario de captura:** los ficheros son JSON y un comentario los
  rompería; la petición que produjo cada uno está en esta ficha.

## Ficheros

| Fichero | Petición real | Respuesta |
|---|---|---|
| `direccion-mayor.json` | `GET /callejero/servicios/direccion/?query=mayor` | 200, 251 B, `{"query":"MAYOR","suggestions":[{"value":"PASEO MAYOR","data":"C3984"},{"value":"CALLE MAYOR","data":"C3985"},…]}` — cinco aciertos, con el nombre tal como lo escribe el callejero (**en mayúsculas**) y el **código oficial** de la vía |
| `direccion-sin-resultados.json` | `GET /callejero/servicios/direccion/?query=zzzzqqq` | 200, 36 B, `{"query":"ZZZZQQQ","suggestions":[]}` — la consulta no encontrada no es un error |
| `direccion-C3985-geojson.json` | `GET /callejero/servicios/direccion/C3985/geojson` | 200, 405 B, `{"type":"MultiLineString","coordinates":[[[720150.8455,4247173.0032],…]]}` en **EPSG:25830**, sin `properties` |

## Lo que el servicio NO publica

- **No hay barrio ni distrito**: el GeoJSON no trae `properties`, solo la
  geometría. El ARRANQUE §5 pide «barrio o distrito» para `street`: eso va a
  `meta.notice` (no se deduce del nombre de la calle ni se inventa).
- **No hay equipamientos cercanos**: no hay tabla de relación. Los que
  publique el índice de `places` (DIA-02) se pueden calcular por distancia en
  UTM sobre esta misma geometría, y solo cuando ese índice tenga datos.
- **No hay coordenadas geográficas**: la geometría viene en EPSG:25830 (UTM
  huso 30N) y el servicio no da la conversión; el comando sirve la caja de la
  geometría **en el sistema de la fuente** y dice cuál es.
- El servicio es el que alimenta el buscador de la SPA de la Guía Urbana: se
  descubrió leyendo su bundle (`/main-77JJRPKB.js`), donde la base es una
  ruta relativa (`/callejero/servicios/direccion/`), así que **es el mismo
  host**: no hay una fuente nueva que declarar.
