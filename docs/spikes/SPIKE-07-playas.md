# SPIKE-07 · Playas: ¿dónde está el estado diario y de quién es el dato?

- **Fecha de consulta:** 12-12-2026.
- **Dominios:** `www.alicante.es` (páginas de playas) e `idrometeo.es` (la plataforma a la que el Ayuntamiento enlaza).
- **Método:** `curl` desde la línea de comandos, una petición por recurso, sin reintentos ni paralelismo, con el `User-Agent` de `httpx` (`alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`).
- **Volumen:** 4 peticiones a `www.alicante.es` (node/956 y su redirección, calidad-playas, robots) y 5 a `idrometeo.es` (la página de playas, su lista de playas por el servicio de mapas, `server.js`, `infoplayas.js` y `robots.txt`). **Ninguna escritura**, ninguna autenticación, ningún dato personal.
- **Objetivo:** saber si el estado diario de las playas (bandera de baño, calidad del agua, ocupación) se publica de forma legible por una máquina, antes de escribir un paquete de fuente.

## 1. Lo que publica el Ayuntamiento no es el estado diario

| URL | Qué es |
|---|---|
| `https://www.alicante.es/es/node/956` | 301 → `/es/contenidos/playas-bandera-azul`: página estática sobre el distintivo Bandera Azul (qué es, cuántas playas lo tienen). **Sin estado diario.** |
| `https://www.alicante.es/es/contenidos/calidad-playas` | Página estática de presentación de la calidad de las playas. **Sin estado diario**; enlaza fuera, a `idrometeo.com`. |

La página municipal no publica bandera, ocupación ni temperatura por playa: **delega en una plataforma de terceros**.

## 2. La plataforma de terceros sí publica, con una sola petición

El enlace municipal (`http://www.idrometeo.com/views/extranet/mostrardatos/microsite/index.php?u=18`) acaba en `https://idrometeo.es/views/microsite/infoplayas.aspx?u=18`, una página ASP.NET con un `<select name="playas">` **vacío**: la lista y los datos los pinta un JavaScript, sin ningún POST ni WebMethod.

El dato sale de un servicio WCF, y se obtiene con **una petición GET**:

```
GET https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES
→ 200, application/json; charset=utf-8, ~54 KB
```

- `pLoginID=18` está escrito en el HTML del microsite (`var g_idUsuario = 18`): es el identificador del municipio en esa plataforma.
- La respuesta es un **string JSON doblemente codificado** que contiene un `FeatureCollection` de GeoJSON: el primer *feature* es el polígono de la costa y el resto son puntos, uno por playa.
- De cada playa trae `Id`, `Nombre`, `BanderaAzul` y un `UltimaPublicacion` con: `FechaRegistro`, `Banyo` (la bandera de baño), `CalidadAgua`, `TempAgua`, `TempMaxima`, `TempMinima`, `PrevisionMeteorologica`, `DireccionViento`, `FuerzaViento`, `HumedadRelativa`, `RadiacionUltravioleta`, `PeligroMedusas`, `NivelPH`, `FechaAnalitica`, `RecomendacionIndicacion`, `Pleamar1`, `Bajamar1` y `PublicarMareas`; más `Servicios`, `Equipamientos` y `CertificadosCalidad`.
- Playas observadas: Postiguet (35), Cabo de las Huertas (38), Albufereta (36), Almadraba (37), San Gabriel (178), San Juan (39), Tabarca (141), Saladar (34) y Parque La Marjal (146).

Ejemplo recortado de una playa, tal como respondió el 12-12-2026:

```json
{"Id":35,"Nombre":"Playa del Postiguet","BanderaAzul":true,
 "UltimaPublicacion":{"FechaRegistro":"2026-12-12T22:30:00","Banyo":null,
   "CalidadAgua":{"Id":1,"Descripcion":"Agua excelente"},
   "TempAgua":17.92,"FechaAnalitica":"2026-09-06T00:00:00",
   "PeligroMedusas":null,"NivelPH":null,
   "Pleamar1":"11:00:00","Bajamar1":"01:00:00"}}
```

## 3. Lo que hay y lo que no

- **Calidad del agua, temperatura y fecha del análisis:** sí, y con `FechaRegistro` que se refresca a diario (22:30).
- **Bandera de baño (`Banyo`):** el campo existe y la interfaz lo pinta, pero el 12-12-2026 viene `null` en **todas** las playas (fuera de temporada). No se puede afirmar que en temporada llegue poblada sin observarlo en verano.
- **Ocupación o aforo:** la respuesta **no trae** ningún bloque de densidad (`UltimaPublicacionDensidad` no aparece), aunque la interfaz tenga sección para ello.
- **pH:** el campo está y llega siempre `null`.
- **Mareas:** vienen horas sueltas (`Pleamar1`, `Bajamar1`) con un `PublicarMareas` que puede estar a 0.
- Los datos no los publica el Ayuntamiento: los publica la concesionaria del agua en esa plataforma. El propio registro se firma como `Centro Control Alicante` y la página lleva los logos del Ayuntamiento y de Aguas de Alicante.

## 4. Condición legal visible (no es una firma)

- `https://idrometeo.es/robots.txt`: sin directivas de exclusión; solo el preámbulo de señales de contenido de Cloudflare, con **reserva expresa de derechos** conforme al art. 4 de la Directiva (UE) 2019/790.
- La página del microsite no muestra condiciones de reutilización. La raíz de `idrometeo.es` es un `login.aspx` (extranet de la plataforma).
- El Ayuntamiento solo enlaza: su aviso legal no cubre este dato.

**Lectura:** el dato es de un tercero (la concesionaria, sobre una plataforma comercial). Aunque la lectura sea anónima y una sola petición sirva, **no hay fila legal que lo ampare**: `docs/legal.md` no tiene fila de esta fuente y `scripts/check_legal.sh` no deja crear `internal/source/playas/` sin ella. La firma es del propietario del repositorio (H-01, P-12), nunca del agente.

## 5. Consecuencia para el backlog

ENV-02 (`beaches`) **no está bloqueado por acceso**: hay una forma legible y estable, con una sola petición GET. Está bloqueado por **decisión**: la fuente es de un tercero y hay que decidir si entra, con qué atribución y con qué fila firmada.

Si entra, el trabajo es pequeño y encaja en el patrón del proyecto:

1. `internal/source/playas/`: cliente de esa única URL, `parse.go` que un-quotea el string y lee el `FeatureCollection`, `parse_test.go` contra una captura anonimizada en `testdata/playas/`, `live_test.go` con build tag `live`.
2. `internal/app/beaches.go` con su `Meta` (atribución a la plataforma y a la concesionaria) y el comando `beaches`/`playas` con su render, esquema y goldens.
3. Y lo que la fuente no publica **no aparece**: `Banyo: null` significa que la bandera no está publicada, y la respuesta lo dirá en `meta.notice`, no con una bandera inventada. Lo mismo con la ocupación y el pH.
