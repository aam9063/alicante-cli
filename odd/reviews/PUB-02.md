# Review PUB-02 (corte de decisión)

Este corte no trae código: trae la **decisión del propietario** sobre el BOP y el
reencuadre de la tarea que la sigue. El paquete y el comando van en el corte
siguiente, junto con OPO-04.

## Veredicto

**Apto.** El escritor hizo lo correcto: paró en el punto donde la tarea manda
parar en lugar de escribir un paquete sobre una premisa falsa. La fila legal se
anotó con la evidencia, el propietario decidió el mecanismo, y la tarea quedó
reencuadrada a lo que la fuente permite.

## Qué pasó

1. La fila EXT-BOP está firmada «go condicionado» a un mecanismo —«cómo listar
   por fecha y emisor sin certificado»— que las capturas de SPIKE-05 comprometidas
   demuestran inexistente: `robots.txt` de `www.dip-alicante.es` (20-04-2021)
   prohíbe `/bop2/`, `/bop/`, `/BOP/`, `/BOP2/`, `/pdf/`, `/pdftotal/` y
   `/cgi-bin/`; `GET /bop2/` responde **403** sin identificación; el PDF de un
   número conocido responde 200 pero bajo ruta prohibida; no hay RSS ni conjunto
   de boletines en el catálogo de datos abiertos de la Diputación. Verificado por
   el orquestador leyendo las capturas, no solo el informe del escritor.
2. El escritor anotó la lectura (aviso legal y `robots.txt`) en las celdas de la
   fila, sin tocar la firma ni la decisión, y paró.
3. El orquestador preguntó al propietario, que eligió: **«autorizar peticiones
   puntuales a URLs conocidas del BOP»** (2026-12-11). La fila recoge esa
   instrucción en la celda de Decisión y en la de Condiciones, con la fecha y la
   cita entre comillas. **La firma sigue siendo la suya** y no se ha reescrito.

## Consecuencias, ya en la tarea

- **S5′**: `bulletin bop` lista los anuncios del BOP **tal como el propio
  Ayuntamiento los enlaza** en sus fichas y páginas (oposiciones, bolsas,
  normativa). No se pide el listado del BOP, no se rastrea su sitio, no se
  descarga el PDF: se enlaza con su referencia y su fecha. El filtro por emisor
  se cumple por construcción.
- **S11**: la primera entrega va junto con OPO-04 (el cruce), porque sin listado
  en origen el valor está en el cruce. No se crea `internal/source/bop/` hasta
  que exista una forma confirmada de listar.

## Hallazgos

**Sin bloqueos, y ninguno de código.**

1. **La fila legal prometía un mecanismo que no existe.** *Causa confirmada.*
   «go condicionado» estaba condicionado a «cómo listar por fecha y emisor sin
   certificado», y la lectura en origen demuestra que no hay forma: `robots.txt`
   prohíbe las siete rutas del BOP y `/bop2/` responde 403 sin identificación.
   No es un defecto de la implementación —no la hay— sino de la premisa de la
   fila, y por eso el corte correcto era parar y preguntar, como se hizo.
2. **La anotación legal del escritor es correcta y no toca lo que no debe.**
   *Hecho observado.* Las celdas de «Texto legal leído» y `robots.txt` quedaron
   con la evidencia y la fecha de las capturas; Decisión, Condiciones y Firma
   siguieron intactas hasta que el propietario decidió, y su instrucción es lo
   único que ahora cambia esas dos celdas.
3. **Una decisión legal no se delega ni se firma por un agente.** *Hecho
   observado.* El agente podía haber escrito el paquete ignorando el `Disallow`
   y «ya veríamos»; paró. Es el comportamiento que AGENTS.md pide en «Cuándo
   parar y preguntar» y en «Nunca: firmar o dar por firmada una fila».
4. **El reencuadre deja el comando sin listado propio.** *Consecuencia asumida.*
   `bulletin bop` enlaza lo que el Ayuntamiento publica; no habrá paquete
   `internal/source/bop/` mientras no exista una forma confirmada de listar. Es
   lo que la fila dice ahora, y evita un paquete que nacería pidiendo rutas
   prohibidas.

## Verificación ejecutada

- `bash scripts/check_legal.sh` → `check_legal: OK`.
- `gofmt -l .`, `go build ./...`, `go vet ./...` → sin cambios de código, limpios.
- `git status --short` → solo `docs/legal.md` y el documento de la tarea.

## Lo que queda abierto

- Si algún día la Diputación publica una forma de listar (o autoriza por escrito),
  la fila se revisa y aparece `internal/source/bop/`. La fila actual lo deja
  dicho: el listado no existe en origen.
- El aviso legal de la Diputación prohíbe «registrar» contenidos «por ningún
  sistema de recuperación de información» sin autorización escrita: por eso el
  comando enlaza y no guarda nada, y esa es la razón de que P-07 y esta regla
  apunten en la misma dirección.
