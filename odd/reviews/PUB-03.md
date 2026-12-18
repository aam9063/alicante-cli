# Review PUB-03

Revisión de `bulletin boe` (sumario del BOE filtrado por emisor) sobre
`bbaf3ba..HEAD` en `al/pub-03-boe`.

## Veredicto

**Apto**, con un defecto corregido en este PR y una nota de producto. El
defecto: `internal/httpx` no permitía enviar cabeceras, así que el cliente del
BOE no podía pedir JSON a una API que negocia la representación — y lo que esa
API devuelve sin que se lo pidan no lo dicen las capturas. Corregido en la raíz
(`httpx.Request.Headers`, aditivo, valor cero no envía nada) y con dos tests que
se observaron en rojo y en verde. La nota: el tope de 7 días en `--since` es una
decisión de producto que está dicha en el `meta.notice` y en las trampas del
Feature Map, no un detalle escondido.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio.** La
revisión nativa de RDD no está debida para este candidato (`assess`: `risk:
medium`, `reviewDue: false`, `under_budget`, `changedPaths: 20`) y el verificador
independiente solo se admite con un ítem de riesgo alto, que este cambio no
tiene. Se dice tal cual.

## Alcance

`internal/httpx` (la cabecera que faltaba), `internal/source/boe/` (sumario de un
día, catálogo de departamentos, criterio de emisor), `App.BulletinBOE`, la rama
`boe` del comando con su alias `boletin`, esquema, dos goldens y las filas de
`docs/legal.md` y del Feature Map. Fuera de alcance: `bulletin bop` (reencuadrado
por la decisión del propietario del 2026-11-12, PR 49) y `bulletin dogv`
(PUB-04).

## Verificación ejecutada

- `bash scripts/check.sh` → `==> check: OK` (gofmt, build, vet, staticcheck,
  govulncheck, `go test ./...`, `tui-smoke`, `lint_comments`, `scan_pii` con su
  self-test, `check_legal`, `check_feature_map`); `check_legal: OK`.
- `go test ./internal/httpx/ ./internal/source/boe/ ./internal/app/ ./internal/cli/ -count=1`
  → los cuatro `ok`.
- **Diferencial de la pieza compartida** (`internal/httpx`), que es lo que el
  cambio toca fuera de su tarea: compilado `dev` (`29a989a`) en un directorio de
  scratch y compilada la rama, contra las capturas (`ALICANTE_FIXTURES=1`), con
  `notices`, `news`, `events`, `jobs`, `bolsas`, `procedures`, `holidays`, `regs`,
  `urban`, `farmacias` y `doctor`: **stdout, stderr y código de salida idénticos**
  en los once. Solo difiere `boletin`, que es el comando nuevo.
- Golden de texto leído entero: un anuncio, con boletín y número, sección,
  epígrafe, título y URL, y la atribución que el aviso legal del BOE exige.
- El escritor verificó con el binario los dos casos que importan (día con el
  Ayuntamiento y día sin él) y los códigos de salida: sin red → `6`, `--offline`
  → `2`, 404 del endpoint → `7` con la issue prellenada, `--limit -5` → `2`.

## Hallazgos

**Sin bloqueos.** Uno confirmado y corregido en este PR.

1. **`httpx` no dejaba mandar `Accept`, y el BOE negocia la representación.**
   *Causa confirmada.* Las capturas se hicieron con `Accept: application/json`,
   pero `httpx.Request` no tenía forma de llevarlo: el paquete habría pedido el
   sumario sin decir qué acepta, y qué devuelve la API en ese caso no está en
   ninguna captura. **Corregido** en la raíz y no en el cliente: `Request.Headers`
   opcional, aplicado después del `User-Agent` y del `Content-Type`, con valor
   cero que no envía nada. El cliente del BOE pide JSON en sus dos llamadas.
   *Evidencia*: `TestRequestHeadersAreSent` (httpx) y
   `TestClientAsksTheAPIForJSON` (el servidor responde 406 si no llega la
   cabecera); este segundo fallaba sin la cabecera, con el mismo `source_changed`
   que vería una persona, y pasa con ella.
2. **El criterio de emisor se cumple por catálogo y por ancla de título, no por
   confianza en el sumario.** *Hecho observado.* El código del departamento se
   resuelve contra el catálogo que sirve la propia API y, además, el título debe
   llevar «del Ayuntamiento de Alicante(/Alacant)» anclado: dos municipios de la
   provincia comparten el mismo departamento «Administración Local», así que el
   catálogo solo no bastaba. Hay test para la oficina provincial (Fiscalía), para
   otro municipio (Rafal) y para un código no catalogado con el nombre correcto.
3. **Nada del BOE toca el disco.** *Hecho observado.* Solo caché en proceso
   (`httpx`), y el test correspondiente comprueba que tras un recorrido no hay
   handles de almacén abiertos ni escrituras: la regla «mostrar al vuelo, no
   indexar» (P-07) se cumple de forma observable, no por comentario.
4. **El tope de 7 días en `--since` es una decisión de producto, y se dice.**
   *Hecho observado.* La API sirve sumarios de un día por petición; el recorrido
   se acota a los siete días más recientes, y el `meta.notice` nombra el rango
   consultado y el tope. El `--since` futuro y el `--until` inexistente salen con
   código de uso.
5. **La fila legal de EXT-BOE queda leída en origen, sin tocar la firma.** *Hecho
   observado.* Se anotaron las celdas de texto legal, `robots.txt` y reutilización
   con la evidencia de las capturas del 2026-12-10: el aviso legal (AEBOE,
   Resolución 27-06-2024, cita obligatoria, sin carácter oficial), la
   documentación de la API y un `robots.txt` que prohíbe `/diario_boe/xml.php?`,
   `/boe_n/` y `/datos/pdfs/` pero **no** `/datosabiertos/` ni los PDF que este
   paquete usa. La celda de Firma quedó byte a byte igual.

## Lo que no se pudo verificar

- **La API en vivo.** No se hizo ni una petición real: el escritor no la sondeó y
  esta revisión tampoco. Todo está verificado contra capturas. Queda para el job
  nocturno (`live`), que es donde una forma nueva de la API abriría la issue.
- **El comportamiento de un día futuro o no publicado.** Solo se observó que un
  no-2xx se clasifica como `source_changed`; si la API responde 200 con un
  sumario vacío, el comando dirá «0 anuncios», que es lo honesto, pero no se ha
  visto con un byte real.
- **Una captura nueva.** No se añadió ninguna: las tres del sumario y el catálogo
  de SPIKE-05 cubren lo que la tarea necesitaba.
