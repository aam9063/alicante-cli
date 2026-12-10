# H-01 · Gate legal por fuente

Rama `al/h-01-legal`, worktree `C:/Users/alber/orca/alicante-cli-wt/h-01-legal`.
Dueño de superficie: `docs/legal.md`, `odd/tasks/H-01-legal.md`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| H-01 | Gate legal por fuente (sección 13) | | `docs/legal.md` con una fila por fuente de la sección 2 y su firma |»

**S2.** ARRANQUE §13, verbatim: «`docs/legal.md` con una fila por fuente, mismo formato que el `legal.md` de iberdrola-cli: texto legal leído en origen y fecha, robots.txt, condiciones de reutilización, datos personales, decisión (go / go condicionado / no-go), condiciones, **firma del propietario**. Un agente puede preparar la tabla; no puede firmarla.»

**S3.** ARRANQUE §13, verbatim (puntos que hay que mirar sí o sí):

```
| Fuente | Qué mirar |
|---|---|
| Todas las de `alicante.es` | Aviso legal y condiciones de reutilización del portal; robots.txt de cada subdominio; Ley 37/2007 de reutilización |
| SRC-CITA | Que reservar por API para uno mismo no contradiga las condiciones del servicio; límite de consultas; la resolución del Síndic de Greuges de 2025 sobre lo difícil que es conseguir cita en Alicante (argumento a favor de vigilancias que avisan y en contra de cualquier cosa que acapare huecos) |
| SRC-EDICTOS, EXT-BOP, EXT-BOE, EXT-DOGV | Datos personales en edictos de notificación: finalidad limitada de esa publicación (RGPD y LPAC art. 44). Por eso P-07: mostrar al vuelo, no indexar |
| SRC-MOV | Si los datos en tiempo real tienen licencia o condiciones; si la API es interna, no-go hasta que se publique o se pida permiso |
| EXT-GTFS-BUS, EXT-GTFS-TRAM | Condiciones de registro y token del NAP y de FGV; si permiten redistribuir el GTFS o solo descargarlo cada usuario |
| SRC-OPEN | Licencia por conjunto (hay ODbL, CC BY y sin especificar) |
| EXT-PLACSP, EXT-BDNS | Condiciones de reutilización de Hacienda e IGAE |
| EXT-FARMA | Aviso legal y condiciones de uso de la web del COF de Alicante y de `farmaceuticos.com`; si hay que pedir permiso para reutilizar el turno de guardias (es una corporación de derecho público, no el Ayuntamiento). Si es no-go, `pharmacies` se queda en enlace oficial + teléfono |
| EXT-AGUA | Condiciones de la web de Aguas de Alicante |
| SRC-GUIA | Condiciones del visor y de sus servicios de mapas |
| SRC-DEP-* | Condiciones de la plataforma `w2.alicante.es/ciudadano/` y de `deporte-escolar.alicante.es`; si las clasificaciones del Deporte Escolar (que incluyen menores y centros) se pueden reutilizar y con qué nivel de detalle. Por defecto: equipos y centros sí, nombres de menores nunca |
| SRC-PMVA, SRC-PROMO, EXT-GVA-VIV | Condiciones de las webs del Patronato y de la Generalitat. Datos socioeconómicos: `housing requirements` no recoge ni guarda ingresos, unidad de convivencia ni situación de la persona (P-07); solo enseña requisitos citados |
| Modo tramitar (SRC-BPM) | Condiciones de uso de la sede y de Cl@ve (identificación del interesado; actuar por otro solo con apoderamiento, Ley 39/2015 arts. 5 y 9); que la persona se identifica y firma ella misma; anti-bot de la sede |
| Modo tramitar con navegador remoto | RGPD: quien ofrezca el agente con un navegador en la nube es responsable o encargado del tratamiento (base jurídica, información a la persona, contrato con el proveedor, datos en la UE, grabación desactivada). Con `local` no hay tercero en medio. El README y `plan` lo explican antes de empezar |
```

**S4.** ARRANQUE §2.3, verbatim: «- Cada respuesta lleva `source` (ID de la tabla), `source_url`, `retrieved_at` y, si la fuente la da, `published_at`.
- Datos abiertos: la licencia de cada conjunto se copia tal cual en `meta.license`. Si es "no especificada", se dice.
- Texto de normas: se cita con su referencia de publicación (BOP número y fecha) y con aviso de que la versión oficial es la publicada en el boletín.
- H-01 fija, fuente por fuente, si se puede usar, con qué condiciones y quién lo firma (sección 13).»

**S5.** ARRANQUE §3 P-12, verbatim: «**Fuente legal antes que fuente cómoda.** Ninguna fuente entra en código sin su fila firmada en `docs/legal.md` (H-01).»

**S6.** AGENTS.md, verbatim (lista de «Nunca»): «Firmar o dar por firmada una fila de `docs/legal.md`.»

**S7.** ARRANQUE §0, verbatim (marcas de verificación): «- **[V]** verificado en origen el 9 o 10 de diciembre de 2026 (página oficial leída o copia de la página oficial).
- **[A]** lo documenta `alc-connect` (README del 8 de diciembre de 2026). No lo hemos comprobado nosotros: lo confirma su SPIKE antes de escribir código.
- **[S]** existe, pero el formato o la API se averigua en su SPIKE.»

**S8.** QA-01, `scripts/check_legal.sh`, vigente: el gate exige que todo paquete de `internal/source/` tenga su fila con celda exacta y fecha plausible. Hoy no hay fuentes, así que el fichero pasa con la tabla vacía.

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S2 | Una fila por cada fuente de §2.1 y §2.2 (las del inventario completo), en el orden del inventario, con las columnas que ya define el fichero | f37c0e4 · done |
| T2 | S3 | En cada fila, el punto concreto que H-01 exige mirar para esa fuente, copiado de la tabla de §13 cuando lo haya | f37c0e4 · done |
| T3 | S3, S4, S7 | Decisión **propuesta** por fuente con su motivo, distinguiendo lo que el ARRANQUE marca `[V]` de lo que marca `[A]` o `[S]`: en los dos últimos casos la decisión va marcada como «propuesta sin verificar en origen» y nombra el SPIKE que la confirma | f37c0e4 · done |
| T4 | S5, S6 | La columna de firma queda **vacía** en todas las filas, y el fichero explica en una línea qué falta para firmar (leer la URL, confirmar `robots.txt`, decidir) | f37c0e4 · done |
| T5 | S3 | Sección aparte para las fuentes que no son del Ayuntamiento (COF de farmacias, Aguas de Alicante, Generalitat, Diputación) y para el modo `tramitar` con navegador remoto, que tienen implicaciones propias | f37c0e4 · done |

## Log

- **L1** (petición del humano, verbatim): «no veo el documento de legal.md»
- **L2** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L3** (decisión): esta unidad **prepara** la tabla; no decide ni firma. El ARRANQUE lo dice expresamente: «Un agente puede preparar la tabla; no puede firmarla.»
- **L4** (restricción de esta unidad, dura): no se inventa ninguna firma, ninguna fecha de firma y ninguna verificación. Lo que no se haya leído en origen se marca como no verificado y se nombra el SPIKE que lo confirmará. Una fila con «firmada el …» puesta por un agente es un fallo grave, no un atajo.
- **L5** (restricción de superficie): solo `docs/legal.md` y este doc de tarea. No se toca `scripts/check_legal.sh` (es de QA-01) ni se crean paquetes en `internal/source/`.
- **L6** (corrección de review, una ronda, dos majors y seis minors aprobados y aplicados): MAJOR 1, las 21 filas que decían `go` con solo la marca `[V]` pasan a `go condicionado` con la condición de §13 escrita en la fila (aviso legal, `robots.txt` y Ley 37/2007 confirmados antes de firmar); ninguna fila dice `go` a secas. MAJOR 2, primera columna = solo el ID (el gate compara la celda exacta) y columna nueva `Nombre` tras `Fuente`. Minors: sin fecha de lectura inventada en EXT-BOE ni EXT-EXTR, Ley 37/2007 añadida al `## Estado` y a «Cómo se firma», punto §13 de SRC-DEP-* añadido a SRC-DEP-PLAT y SRC-DEP-ESC, canales de SRC-INC según §2, aclaración de «pendiente de leer» en la cabecera, y tabla de tareas cerrada con el commit `f37c0e4`.
