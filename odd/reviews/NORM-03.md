# Review NORM-03

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor) sobre `origin/dev...al/norm-03-regs-show`, más la ronda de
correcciones aplicada después. La tarea la empezó un worker que se atascó y la
terminó el padre en línea (L5 de la ficha); el revisor leyó ese relevo y lo
tuvo en cuenta.

## Alcance

`internal/source/normativa` (lector del PDF con `sha256` y extracción, parser de
aprobación/BOP/entrada en vigor y paseo de sincronización), `internal/store`
(tablas, lecturas y escritura transaccional del índice), `internal/app`
(`RegsShow`, `RegsSync`, adaptador del índice y apertura perezosa de la base) e
`internal/cli` (`show` y `sync` ocultos, cuatro goldens, ayuda de la fila), más
el Feature Map. Specs S1–S9 de `odd/tasks/NORM-03-regs-show.md`.

## Verificación ejecutada

- `go test ./...` verde; `go test ./internal/app ./internal/cli ./internal/store
  ./internal/source/normativa -count=1` verde; `bash scripts/check.sh` →
  `check: OK`.
- Binario con `XDG_DATA_HOME`/`XDG_CONFIG_HOME` de scratch: índice vacío →
  exit 4 nombrando `regs sync`; `--offline` → exit 6; sin ID → exit 2;
  `--article 99` → exit 2 con el recuento real; `--json --jsonl` → exit 2.
- `regs sync` contra corpus servido en loopback: primera pasada descarga y
  segunda pasada en **otro proceso** salta todo sin descargar.
- SQLite real inspeccionado tras el paseo: normas y artículos con sus campos,
  sin datos personales (`scan_pii` verde).
- Salida de `show` contrastada campo a campo con `schemas/regulation.json`.

## Hallazgos

**Bloqueo (corregido).**

1. **`regs show` inventaba su `retrieved_at`.** El adaptador ni siquiera
   transportaba el sello guardado: la respuesta llevaba un instante hardcodeado
   mientras la base tenía el real. **Corregido**: el sello viaja al `Base` de la
   norma y una fecha ilegible es error tipado; `TestShowCarriesTheSyncStamp` lo
   fija.

**Mayores.**

2. **Escritura no atómica del índice (corregido).** La norma y sus artículos se
   guardaban en dos transacciones: un fallo entre ambas dejaba un `sha256` nuevo
   junto al texto viejo, y el salto incremental lo daba por bueno para siempre.
   Ahora `SaveRegulation` escribe ambos en una transacción.
3. **El salto incremental es por identidad, no por `sha256` (aceptado con
   motivo).** Un PDF reemplazado en la misma URL no se re-sincroniza sin
   `--refresh`. Calcular el hash de los 154 PDF en cada pasada cuesta más de 25
   minutos con el `Crawl-delay: 10` firmado, así que se prefiere la identidad y
   se documenta en la ficha (L9) y en el Feature Map; el portal suele publicar
   un nombre nuevo al modificar, que sí se detecta.

**Advisories.**

4. Un 403/429 al bajar el PDF no aborta el paseo (solo en la ficha). El paseo es
   educado —10 s entre peticiones, sin reintento— y el fallo se cuenta; anotado.
5. Los goldens de `show`/`sync` fijaban avisos escritos a mano en el test en vez
   de los que emite el binario. **Corregido**: los avisos son exportados por
   `internal/app` y los goldens los consumen.
6. Tres tests del paseo no sustituyen la espera del `Crawl-delay`, así que el
   paquete tarda 182 s. Anotado: preferible lento que un retardo debilitado.
7. Un fallo del listado aborta el paseo entero; el progreso parcial queda en la
   base y la siguiente pasada lo reanuda, pero el resumen de esa pasada se
   pierde. Decisión de diseño, comunicada.

## Veredicto

**Aprobada.** S1, S3, S4, S6, S7, S8 y S9 cumplidas con evidencia ejecutada; S5
cumplida tras corregir el bloqueo 1; S2 cumplida con la desviación 3, que es
una decisión de coste documentada. El bloqueo y el mayor 2 están corregidos con
su test; el resto queda anotado con motivo.

Riesgo del cambio: **item 1** (una base local que guarda texto extraído y la
escribe `sync`), **item 3** (dos comandos públicos nuevos con su contrato JSON)
e **item 6** (un paseo web con espera de 10 s). Verificado por el gate del
repositorio y por esta revisión independiente; la revisión nativa del proveedor
no llega a ejecutarse en esta sesión.

## Nota de proceso

El revisor lanzó una sonda de `regs sync` sin el override de URL y el binario
hizo un paseo real y educado contra `www.alicante.es` (solo GET, `Crawl-delay`,
~70 peticiones) antes de que lo cortara el timeout; todas las escrituras
quedaron en su scratch. Lo declaró como desviación de su propia ejecución y no
lo repitió.
