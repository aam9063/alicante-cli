# ENV-02 · `beaches` (alias `playas`)

Rama: `al/env-02-playas` · Ola 6 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §15, Ola 6, verbatim: «| ENV-02 | `beaches` |».

**S2.** ARRANQUE §5.1, verbatim: «| `air [--station]` / `beaches` | `aire`, `playas` | Ola 6 |». La fila ya está registrada en el índice con alias `playas`; esta tarea le pone cuerpo.

**S3.** ARRANQUE §2.1, inventario, verbatim: «| SRC-PLAYAS | Playas | Banderas azules 2026 (San Juan, El Postiguet, El Saladar, Tabarca), informes de calidad del agua en temporada | HTML + PDF | **[V]**; estado diario de bandera en SPIKE-07 |».

**S4.** **La forma ya está capturada** (`docs/spikes/SPIKE-07-playas.md`, 2026-12-12). El estado se lee de la plataforma a la que el Ayuntamiento delega, con **una sola petición GET**:

```
GET https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES
→ 200 application/json; charset=utf-8, ~54 KB
```

- La respuesta es un **string JSON doblemente codificado** que hay que un-quotear antes de parsear.
- Contiene un `FeatureCollection`: el primer *feature* es el polígono de la costa (`Id` 12, `Nombre` «Costa Blanca (ALC)», `Tipo` `Costa` — se descarta por su `Tipo`, no por no tener nombre, que sí lo tiene) y el resto son playas con `properties`: `Id`, `Nombre`, `Descripcion`, `Tipo`, `BanderaAzul`, `Servicios`, `Equipamientos`, `CertificadosCalidad` y `UltimaPublicacion`.
- `UltimaPublicacion` trae `FechaRegistro`, `Banyo` (bandera de baño), `CalidadAgua{Id,Descripcion}`, `TempAgua`, `TempMaxima`, `TempMinima`, `PrevisionMeteorologica`, `DireccionViento`, `FuerzaViento`, `HumedadRelativa`, `RadiacionUltravioleta`, `PeligroMedusas`, `NivelPH`, `FechaAnalitica`, `RecomendacionIndicacion`, `Pleamar1`, `Bajamar1` y `PublicarMareas`.
- Playas observadas: Postiguet (35), Cabo de las Huertas (38), Albufereta (36), Almadraba (37), San Gabriel (178), San Juan (39), Tabarca (141), Saladar (34) y Parque La Marjal (146).

**S5.** **Lo que la fuente no publica no aparece.** El 2026-12-12 `Banyo` llega `null` en todas las playas (fuera de temporada), no hay ningún bloque de ocupación y `NivelPH` es siempre `null`. El comando **no inventa** bandera, aforo ni pH: cuando el campo no viene, el dato no está y `meta.notice` lo dice con la fecha de publicación que sí trae `FechaRegistro`.

**S6.** **P-07 en la captura y en el parser.** La respuesta trae, dentro de `UltimaPublicacion`, un `UsuarioPublica` con el correo del centro de control (`control@alicante.com`). Ese bloque **no se lee, no se modela y no se sirve**: no es dato de playa y no pinta nada en la salida. La captura que se guarde en `testdata/playas/` va pasada por `make fixtures-scrub` y sin ese correo.

**S7.** **Atribución honesta.** El dato no lo publica el Ayuntamiento: lo publica la concesionaria del agua en la plataforma `idrometeo.es`. `meta.attribution` lo dice con esas palabras y `source_url` es la URL del servicio, no la de la web municipal. La fila `SRC-PLAYAS` de `docs/legal.md` está firmada por el responsable; la lectura en origen (aviso legal del portal y `robots.txt` de la plataforma, con fecha) la anota el coordinador en esa fila, **sin tocar la firma** (P-12).

**S8.** AGENTS.md §5.2, verbatim: «Para una **fuente nueva**, copia `internal/source/edictos/` (es la más pequeña): `client.go` (peticiones con `httpx`), `parse.go` (forma de la fuente → `model`), `parse_test.go` contra `testdata/`, `live_test.go` con build tag `live`.» Para el comando: «caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura».

**S9.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`»; «Solo `internal/httpx` importa `net/http`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Ningún test de PR toca la red»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «`testdata/` no contiene DNI, NIE, teléfonos ni correos reales».

**S10.** El esquema `schemas/beach.json` ya existe en el modelo con sus campos abiertos hasta este spike: la salida valida contra él, completándolo si falta algún campo que la fuente sí publica (y sin añadir los que no publica).

**S11.** §9 lista `beaches` entre las herramientas MCP de lectura: se registra con `readOnlyHint: true` y la misma forma que su comando.

**S12.** Informe de review en `odd/reviews/ENV-02.md` con `## Veredicto` y `## Hallazgos`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S4, S6, S8 | Captura anonimizada del GeoJSON y su cabecera, y fila legal anotada (sin firma) | `testdata/playas/`, `docs/legal.md` |
| T2 | S4, S5, S6 | Paquete de la fuente: GET del servicio, un-quote, `FeatureCollection` → playas, sin `UsuarioPublica` | `internal/source/playas/` |
| T3 | S5, S7, S9, S10 | Caso de uso `App.Beaches`, cuerpo de `beaches`/`playas`, render, esquema y goldens | `internal/app/`, `internal/cli/`, `schemas/` |
| T4 | S9, S11 | Herramienta MCP `beaches` de solo lectura | `internal/mcp/` |
| T5 | S12 | Verificación con el binario, review y PR | `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «ORDEN, y no se altera: AGENT-01 → WATCH-01 + WATCH-02 → SPIKE-07 → ola 6.» Y, al cerrar el spike: «Sí: entra la fuente y firmás la fila legal» (opción elegida del dueño, 2026-12-12).
- **L2** (estado al abrir la tarea, `dev` = 1deed0a): AGENT-01 y WATCH-01/02 mergeados; `docs/spikes/SPIKE-07-playas.md` en PR 66; `internal/source/playas/` no existe y la fila `beaches` del índice sigue siendo un stub.
- **L3** (por qué ahora): el spike demostró que el acceso no era el problema —una sola petición GET anónima da el estado— y que lo que faltaba era la decisión legal, que el dueño tomó. La fila `SRC-PLAYAS` ya estaba firmada con su «firma todo» del 2026-12-11; lo que se añade es la lectura en origen con fecha (P-12), no una firma nueva.
- **L4** (corrección de S4, decisión del humano): el primer feature de la colección no es «el que no tiene `Nombre`» — trae `Nombre` «Costa Blanca (ALC)» — y lo que lo distingue es `Tipo: Costa`. S4 quedó corregido en este documento; el parser descarta por `Tipo` con cinturón por nombre vacío.
- **L5** (superficies, decisión del humano): se autorizó `internal/app/notices.go` solo para las dos líneas que T3 necesitaba —el campo `playas PlayasSource` en el struct `App` y su wiring en `New()`—, espejando el patrón de grants/bdns (y su import). Nada más de ese fichero.
- **L6** (modo estricto de `Banyo`, decisión del humano): tal como estaba, en temporada el comando respondería exit 7 con la bandera — justo lo que la gente va a mirar. Regla final: `Banyo` `null` → no publicada, se dice en `meta.notice`; entero 1/2/3 → verde/amarilla/roja, con la correspondencia que documenta el propio JS de la interfaz (`infoplayas.js`, `ICON_BANYO`), citado en el comentario del parser y en este log — evidencia del sitio, no invención (la captura la trae `null` porque estamos fuera de temporada, pero la interfaz del mismo servicio pinta esos tres valores); cualquier otra forma (objeto, otro entero, texto, booleano) → `source_changed` (exit 7), el caso de forma no capturada. `NivelPH` igual: `null` → no publicado; número → el valor; otra cosa → 7. Test añadido que alimenta el parser con los tres enteros y con formas raras, pinzado sin depender de la captura de invierno.
- **L7** (TTL): §7.2 no fija TTL para SRC-PLAYAS; el paquete usa **1 h** (la plataforma republisha el estado varias veces al día; una petición por ventana como mucho, P-06). Anotado también en la fila del feature-map; pendiente de ratificación del dueño en §7.2.
- **L8** (implementación T2-T4): paquete `internal/source/playas/` (client + parse + tests contra la captura + live con build tag), caso de uso `App.Beaches` con su `Meta` (atribución a la concesionaria y a la plataforma, `source_url` del servicio, `published_at` con la `FechaRegistro`, y `meta.notice` con lo que la fuente no publica: bandera, ocupación y pH, S5), cuerpo de `beaches`/`playas` con las comunes de §5.2 y goldens de texto/JSON/JSONL, esquema `schemas/beach.json` validado en test, y herramienta MCP `beaches` (readOnlyHint: true) registrada. La captura manda; ningún test toca la red.
- **L9** (esquema, restricción de superficie): `schemas/beach.json` sirve a dos mundos: la entidad carta §4 de `internal/model` (aún el stub de solo campos base, y `internal/model` no es superficie de esta tarea) y la salida de la fila. El fichero queda con `required` en los cuatro campos base (papel de marcador de carta, como `grant.json` hasta que su tarea lo reescriba; `internal/model/schemas_test.go` valida el stub contra él) y declara todos los campos de la fila como propiedades; la forma estricta de la fila (name, blue_flag, id numérico de la colección...) la pinzan `internal/cli/beaches_test.go` (golden byte a byte + esquema + e2e sobre la captura) y los tests del parser. Pendiente de que la tarea que complete la entidad §4 en `internal/model` endurezca este fichero.
