# SPIKE-12 · Farmacias de guardia del COF de Alicante (11 de diciembre de 2026)

## 1. Legal y `robots.txt`

| Recurso | Resultado |
|---|---|
| `https://cofalicante.com/robots.txt` | **200**: solo prohíbe `/wp-admin/` y permite `admin-ajax.php`; publica tres sitemaps. El API que usa esta fuente **no está prohibido** por el `robots.txt` |
| Aviso legal y protección de datos | `https://cofalicante.com/aviso-legal/` y `…/portal-de-transparencia/proteccion-de-datos/`: el colegio publica la guardia como servicio público al ciudadano; no se ha leído su texto íntegro, así que la fila legal `EXT-FARMA` queda con la condición escrita: **leer el aviso antes de publicar el paquete** |
| Cortesía aplicada | `User-Agent` propio, una petición a la vez, 10 s de pausa; 7 peticiones en total, cero 403/429 |

## 2. Hallazgo principal: hay API, no hace falta PDF ni raspado

El calendario de la página `https://cofalicante.com/farmacias-de-guardia/` lo pinta un JavaScript propio
(`wp-content/plugins/libs_wordpress_cofa_on_call_pharmacies/assets/cofa-pharmacies.js`) que llama a un
**API REST de WordPress** con dos endpoints:

```
GET https://cofalicante.com/wp-json/wp-cofa/v2/locations
GET https://cofalicante.com/wp-json/wp-cofa/v2/pharmacies?d=AAAA-MM-DD&l=<localidad>[&pc=<código postal>]
```

- `d` es la fecha en **ISO** (`2026-12-11`). Con formato español (`11/12/2026`) el API responde lista vacía.
- `l` es el `value` de la localidad en `locations` (Alicante/Alacant = `13`, Elche/Elx = `27`, Torrevieja = `58`); hay **140 localidades**.
- `pc` es opcional y filtra por código postal: por ahí se resuelven las pedanías y las zonas del ARRANQUE.

### Forma de `locations`

Lista de 140 objetos `{"name": "Alicante/Alacant", "value": "13"}`, ordenada por nombre.

### Forma de `pharmacies`

```json
{"data": {
  "query_datetime": "2026-12-11 13:49",
  "pharmacies": [{
    "code": "100184",
    "name": "JORNET GARCIA, ISABEL",
    "location": "Alicante/Alacant",
    "address": "AV. JIJONA, Nº44 ESQ. C/CREVILLENTE",
    "pc": "03012",
    "schedule": "De 09:30:00 a 09:30:00",
    "from": "09:30", "until": "09:30",
    "phone": "", "alternative_phone": "",
    "image": "https://www.cofalicante.com/ficheros/planosfarmacias/100184.JPG",
    "open": "today", "state": "opened",
    "time_in_state": "04:19", "time_to_next_state": "19:41",
    "is_delegated": false
  }]
}}
```

Hechos observados en las capturas:

- **Alicante/Alacant**: 10 farmacias por día (capturas del 11 y del 12 de diciembre), cada una con su turno; el listado **cambia de un día a otro** (comparadas las dos capturas, las farmacias y los CP no coinciden).
- **Torrevieja**: 6 farmacias el mismo día.
- **El turno dura 24 h** y empieza a las **09:30** (`from` = `until` = `09:30`, y `schedule` lo dice en prosa). Es la respuesta a «cuándo cambia el turno».
- `state` viene ya calculado (`opened` / `closed`) con `time_in_state` y `time_to_next_state`, así que no hay que adivinar si está abierta: se lee.
- **`phone` y `alternative_phone` vienen vacíos** en las 26 farmacias capturadas. El teléfono del COF (que el ARRANQUE quiere como salida degradada) es el único teléfono disponible.
- Las zonas del ARRANQUE (Torrellano, El Altet, Arenales, Tabarca) no son localidades del API: se resuelven por **código postal** con el parámetro `pc`; comprobarlo con capturas es trabajo de la implementación.

## 3. Qué implica para `pharmacies` (FARMA-01)

- La fuente es **JSON estable**, no HTML ni PDF: el parser es un `encoding/json` con una validación de
  campos y un `source_changed` si desaparece `data.pharmacies`.
- `date` y `zone` del modelo salen de `d` y del `pc`/localidad; `from`/`until` de la farmacia;
  `name`/`address`/`phone` del registro; `lat`/`lon` **null** (el API no los da; solo una imagen del plano).
- `meta.retrieved_at` y `query_datetime` permiten decir la frescura (P-08), y el aviso de que la guardia
  cambia a las 09:30 es información útil en la salida.
- Sin dato fresco, la salida honesta es el **teléfono del COF** y `meta.stale: true`, como pide la carta.
- Tests posibles sin red: las cuatro capturas de `testdata/farmacias/` (dos días de Alicante, uno de
  Torrevieja y el catálogo de localidades).

## 4. Trampas y lo que falta

1. **La fecha tiene que ser ISO.** Un `dd/mm/yyyy` devuelve `[]` con **200**, sin error: parece «no hay guardia». Es la trampa principal y hay que fijarla con un test.
2. **Fines de semana y festivos**: solo se ha capturado jueves y viernes. Falta un domingo y un festivo para ver si el turno cambia de forma (más farmacias, horario distinto).
3. **Las pedanías** (Torrellano, El Altet, Arenales, Tabarca) no están en `locations`: hay que confirmar con `pc`.
4. **El teléfono no viene del API.** La carta lo quiere por farmacia; aquí no está, así que el modelo lo lleva `null` y la salida muestra el del colegio.
5. **Aviso legal del COF**: no leído en su integridad. La fila `EXT-FARMA` sigue `go condicionado` hasta leerlo y anotar la licencia y la atribución.

## 5. Capturas

| Fichero | Qué es |
|---|---|
| `testdata/farmacias/locations.json` | Catálogo de 140 localidades con su `value` |
| `testdata/farmacias/alicante-2026-12-11.json` | Guardia de Alicante/Alacant el jueves 11-12-2026 (10 farmacias) |
| `testdata/farmacias/alicante-2026-12-12.json` | Guardia del viernes 12-12-2026 (10 farmacias, distintas) |
| `testdata/farmacias/torrevieja-2026-12-11.json` | Guardia de Torrevieja el mismo jueves (6 farmacias) |

Sin datos personales más allá de los nombres y direcciones de las oficinas de farmacia, que el colegio publica para este servicio; no hay teléfonos ni correos en las capturas (`scan_pii` en verde).

## 6. Conclusión legal (leída después, el 11-12-2026): no-go para el API

El aviso legal del Colegio (`https://cofalicante.com/aviso-legal/`) prohíbe
«reproducir, copiar, distribuir, poner a disposición, comunicar públicamente,
transformar o modificar los Contenidos» salvo autorización legal o consentimiento
expreso del COFA, y prohíbe expresamente «extraer y/o reutilizar la totalidad o
una parte sustancial de los Contenidos … así como de las bases de datos». El pie
del sitio dice «Todos los derechos reservados».

El turno de guardia es una base de datos del Colegio, así que **este programa no
la copia**: `pharmacies` entrega el buscador oficial y el teléfono, que es la
salida que el ARRANQUE §15 prevé para el no-go. Las capturas del API se retiraron
de `testdata/` por la misma razón; este informe conserva la forma del endpoint y
los hechos medidos, que es lo que hacía falta saber.

Si algún día se quiere servir el turno, hace falta autorización escrita del
Colegio, y entonces sí se puede volver a este spike.
