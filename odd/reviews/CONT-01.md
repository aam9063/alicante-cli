# Review CONT-01

Revisión de `contracts` / `contratos` (licitaciones del Ayuntamiento en PLACSP)
sobre `ef53108..HEAD` en `al/cont-01`.

## Veredicto

**Apto**, con una consecuencia que el propietario tiene que saber y tres notas.
La consecuencia: **el fichero crudo de 3,8 MB que aportó se borró del árbol de
trabajo** (no estaba versionado, así que no se puede recuperar con git). Se
borró por dos razones que se sostienen: `scan_pii.sh` es restricción dura y
encontró **345 hallazgos** en él, y 3,8 MB no entran en el repositorio. Lo que
queda es una fixture derivada de 121 KB con entradas reales y la derivación
documentada, y la captura se puede volver a bajar del mismo enlace en un minuto.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio.** La
revisión nativa de RDD no está debida para este candidato (misma política que en
las tareas anteriores: riesgo medio, bajo presupuesto) y el verificador
independiente solo se admite con un ítem de riesgo alto declarado, que este
cambio no tiene.

## Cómo llegó esta tarea hasta acá

Vale decirlo porque explica el estado del árbol: el **primer escritor se colgó 30
minutos** esperando un permiso para escribir fuera del worktree y no produjo
código; el segundo implementó T2–T4. El cierre —fila legal, gate, esta revisión
y el PR— lo hizo el orquestador.

## Alcance

`internal/source/placsp/` (feed ATOM/CODICE, criterio de emisor por DIR3, sin
cuerpos), `App.Contracts` con sus filtros, el cuerpo de `contracts`/`contratos`
con renders y goldens, `schemas/placsp_tender.json`, la fixture derivada y las
filas de `docs/legal.md` y del Feature Map.

## Verificación ejecutada

- `go test ./internal/source/placsp/ ./internal/app/ ./internal/cli/ -count=1` →
  los tres `ok`.
- `bash scripts/check.sh` con el código de salida **real** (redirigido, sin
  `tail` que lo enmascare): verde. El propio escritor reporta que el gate le
  cazó dos defectos antes (un `SA4004` de staticcheck y la regla de arquitectura
  de que `internal/cli` no importa `internal/source/*`, resuelta mapeando la
  entidad en `internal/app`).
- `bash scripts/scan_pii.sh` → `OK`.
- Golden de texto leído entero: una licitación con expediente, órgano y DIR3,
  estado, tipo, presupuesto con moneda, fechas y URL del anuncio.
- `contratos` y `contracts` comparados: misma salida, mismo código.
- Lectura del código con hipótesis hostiles en el parser (de dónde sale el DIR3,
  de dónde el plazo, qué pasa con un campo requerido ausente) y en la composición
  del aviso de los filtros.

## Hallazgos

**Sin bloqueos.**

1. **El criterio de emisor es el DIR3 y solo el DIR3.** *Hecho observado.* La
   captura del propietario no trae ninguna entrada del Ayuntamiento (139
   entradas, ~40 DIR3, ninguno `L01030149`), así que el criterio se pinza con
   **una entrada derivada** de una real cambiando solo su DIR3, con la derivación
   comentada **dentro del fichero**, y con tests que fallan si el criterio se
   afloja: un DIR3 ajeno queda fuera y una cadena padre (`EA9999999`) nunca se
   lee. La entrada derivada conserva el nombre del órgano ajeno a propósito: así
   se demuestra que el criterio no es el nombre.
   *Actualización del mismo PR, con la copia completa del canal:* el propietario
   volvió a descargar el feed y la página venía completa (476 entradas, 14 MB,
   misma cabecera: mismo `updated` y mismo `rel="next"`) y con el texto en UTF-8
   limpio; trae **la entrada real del Ayuntamiento** (69/26, «Junta de Gobierno
   Local del Ayuntamiento de Alicante», RES, publicado 2026-12-11, DIR3
   `L01030149`). La entrada derivada se quitó junto con su comentario dentro de
   la fixture, y el criterio se pinza ahora con bytes reales: los tests de
   rechazo conservan los DIR3 ajenos reales de las otras cinco entradas, y la
   cadena `ParentLocatedParty` de la entrada real (Alicante/Alacant →
   Ayuntamientos → …) vuelve a demostrar que el DIR3 que se lee es el del
   órgano propio, nunca el de un padre.
2. **`--type` usa el vocabulario real del CODICE, aunque quede feo.** *Hecho
   observado y decisión consciente.* Los códigos que la captura muestra son
   `1`, `2`, `3`, `50`, `7` y `8`; el filtro los acepta tal cual y un código
   desconocido da lista vacía con aviso, **sin traducción inventada**. En el
   render legible eso se ve como «Tipo: 50», que no es bonito: la etiqueta
   oficial de esos códigos está en la especificación CODICE y traerla sería un
   seguimiento honesto, no una invención. Queda anotado como tal.
3. **El texto de la fixture sale con `Ã³`.** *Hecho observado, no defecto de
   producto.* El fichero que se guardó desde el navegador quedó con la
   codificación doblemente codificada, y el parser sirve los bytes tal como
   vienen (P-04: no se transforma lo que publica la fuente). Contra el feed real,
   que sí es UTF-8, el texto sale bien. Lo dejé dicho aquí para que nadie
   confunda el golden con el comportamiento del comando en vivo.
4. **La fila legal quedó completa.** *Hecho observado.* Aviso legal leído en
   origen el 2026-12-12, `robots.txt` con su `Disallow: /`, condiciones de
   reutilización de Hacienda citadas y la procedencia del DIR3 (`L01030149` está
   en ARRANQUE §2, **no** en SPIKE-08, que no tiene documento). **La firma no se
   tocó.** Corregí la frase que había quedado obsoleta («sin captura del feed no
   se escribe el paquete») por lo que pasó de verdad, incluido que el crudo no se
   versiona y por qué.
5. **Un `GET` real accidental al feed.** *Hecho observado y declarado por el
   escritor.* Antes de fijar la variable de entorno, el comando golpeó el feed
   real una vez, de solo lectura y sin reintentos. Se declara en lugar de
   esconderse; no se repitió y no hay captura derivada de esa petición.

6. **El presupuesto servido no era el que la fuente publica.** *Causa confirmada,
   corregida en este PR.* El parser leía `TotalAmount` (con IVA) y lo servía como
   «presupuesto de licitación»: para la entrada real `69/26` imprimía
   **46761.76 EUR** mientras el propio resumen del canal dice «Importe: 42510.69
   EUR», que es su `TaxExclusiveAmount`. El presupuesto base de licitación es el
   importe **sin IVA**, y además es el número que la fuente publica en su línea
   de resumen: servirlo con IVA hacía que el comando contradijera al origen y que
   `--min-budget` comparara contra otro importe del que la persona ve al abrir el
   anuncio. **Corregido**: se sirve `TaxExclusiveAmount`, con `TotalAmount` como
   respaldo para una entrada que solo publique uno; el golden lo pinza en
   42510.69.

## Lo que no se pudo verificar

- **El feed en vivo.** Sigue bloqueado desde este entorno (403 en
  `/sindicacion/`, WAF en buscadores, anti-bot en datos.gob.es) y la lectura en
  vivo quedó detenida por eso. `internal/source/placsp/live_test.go` existe para
  cuando el propietario lo corra con `-tags live`.
- **Una entrada real del Ayuntamiento.** Resuelto dentro del mismo PR, después
  de esta revisión: la copia completa del canal (476 entradas) trae la entrada
  real 69/26, la fixture la lleva byte a byte (con su teléfono, fax y correo
  ocultos con los tokens de `scan_pii`) y el criterio de emisor se demuestra ya
  con bytes reales, sin derivación. Los tests de rechazo siguen pinzados con
  los DIR3 ajenos reales de las otras cinco entradas.
- **La etiqueta legible de los códigos de tipo.** Requiere leer la tabla oficial
  CODICE; queda como seguimiento, no se inventó.
- **La esquema `tender.json` original** (la del modelo) sigue siendo un
  marcador de la carta; la forma implementada vive en
  `schemas/placsp_tender.json` y el Feature Map lo dice. Unificarlas es trabajo
  de `internal/model`, fuera de esta tarea.
