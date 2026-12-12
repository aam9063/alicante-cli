# Review MCP-03

Revisión del transporte HTTP del servidor MCP sobre `1cf08ce..HEAD` en
`al/mcp-03`.

## Veredicto

**Apto**, con una desviación sobre mi decisión que **acepto** y que el escritor
declaró en lugar de esconder: hizo falta un segundo hunk de excepción en
`archtest`, porque `internal/httpx` está en la lista de datos prohibidos para las
capas. Verifiqué que los dos hunks son exactamente `internal/mcp → internal/httpx`
y nada más, que hay un test que los fija y que **el código de producción de
`internal/mcp` no importa `net/http`** (solo sus tests, para `httptest`, que la
regla permite por diseño).

## Verificación ejecutada

- `go test ./internal/mcp/ ./internal/archtest/ -count=1` → los dos `ok`.
- `bash scripts/check.sh` con el código de salida **real** → verde.
- `bash scripts/scan_pii.sh` → `OK`.
- `grep -rln net/http internal/mcp/*.go` → solo `http_test.go` y
  `server_test.go`; `http.go` (producción) no.
- `git diff internal/archtest/rules.go` leído línea a línea: los dos hunks son
  `own == "internal/mcp"` (y en el segundo, además, `rimp == "internal/httpx"`),
  con su comentario y su test de fijación. `checkNetHTTP` sin tocar.
- Prueba a nivel de binario hecha por el escritor y comprobada en su informe:
  `--http --http-addr 127.0.0.1:7891 --token …` sirve `initialize` + 26
  herramientas por HTTP con el cliente del SDK; sin cabecera y con token
  equivocado → **401** con el **mismo cuerpo fijo**; `0.0.0.0` sin token → **exit
  2** y el puerto queda cerrado (curl → conexión rechazada); y **0 apariciones
  del token** en `stdout` y en `stderr`.

## Hallazgos

**Sin bloqueos.**

1. **La seguridad vive en `internal/mcp`, la fontanería en `internal/httpx`.**
   *Hecho observado.* La validación cierra **antes de abrir el socket**, la
   comparación es `crypto/subtle` sobre digests SHA-256 (no filtra longitud ni
   prefijo), y el 401 tiene un cuerpo fijo idéntico para «sin token» y «token
   equivocado»: un cliente no puede distinguir si el servidor tenía token.
2. **El token no sale por ningún lado.** *Hecho observado.* Ni en `stdout`, ni en
   `stderr`, ni en los logs del SDK, ni en el mensaje del 401; el anuncio de
   arranque dice el requisito, no el secreto. Hay tests que lo pinzan por valor y
   por digest, y la prueba con el binario lo confirma con `grep` sobre los dos
   flujos.
3. **Una desviación necesaria, declarada y estrecha.** *Hecho observado y
   aceptado.* Mi decisión autorizaba una sola excepción; el árbol no compila en
   verde sin la segunda, porque `checkLayerTalksToApp` también prohíbe a las capas
   importar `internal/httpx`. El escritor la aplicó con la misma condición exacta,
   la documentó con la misma razón y añadió `TestMCPHTTPXAllowanceIsPinned`, que
   comprueba que la excepción **no es vacua y no se ensancha** (`internal/cli` y
   `internal/tui` importando `httpx` siguen siendo violación). Es la forma
   correcta de ceder un tornillo: con el test al lado.
4. **stdio no cambió.** *Hecho observado.* El servidor de stdio se extrajo a
   `newServer` y los dos transportes sirven el mismo registro: hay un test que
   comprueba que HTTP y stdio listan las mismas 26 herramientas, y las pruebas de
   stdio de MCP-01 siguen pasando.
5. **Un fallo real cazado en rojo.** *Hecho observado.* El guard cortaba el
   prefijo `Bearer ` con `strings.CutPrefix`, que devuelve la cadena original
   cuando el prefijo no está: el primer test lo puso en rojo y se corrigió
   descartando en `!ok`. Es exactamente el tipo de error que un test de token
   tiene que cazar.

## Un defecto del test, encontrado en la máquina del propietario

**Síntoma reportado**: avalancha de avisos del firewall de Windows de
`mcp.test.exe` pidiendo acceso a redes públicas.

**Causa confirmada**: la prueba de «no se abrió socket» intentaba escuchar en
`0.0.0.0` para comprobar que el servidor rechazado no había dejado el puerto
tomado. Un binario de test que escucha en `0.0.0.0` es exactamente lo que el
firewall de Windows avisa, y hay un `mcp.test.exe` por corrida: de ahí la
avalancha. **Corregido**: la sonda escucha en `127.0.0.1` del mismo puerto, que
sigue fallando si el servidor hubiera tomado el comodín (un listener de comodín
también ocupa el loopback) y no pide nada al sistema. El producto no tiene este
problema — solo escucha fuera de loopback si se le pide **y** con token.

**Lección**: un test que se abre a una interfaz pública es un defecto, no un
detalle: molesta en la máquina de una persona y contradice la regla que el propio
test está comprobando.

## Lo que queda abierto (y no bloquea)

- **Sin `TimeoutHandler` ni tope de concurrencia.** *Riesgo declarado.* El
  `http.Server` tiene tiempos de cabecera e idle, y el SDK limita el cuerpo a 1
  MiB, pero no hay un tope explícito de peticiones concurrentes ni un tiempo
  máximo por petición: trafico-cli los tiene y quedaron fuera de la superficie
  autorizada. **Seguimiento** para cuando el servidor se use fuera de loopback.
- **Dos flakeos previos en `internal/cli`** (`pools` y `taxes`) bajo carga, sin
  relación con este diff: pasan en aislamiento y en las cuatro corridas completas
  finales. **Seguimiento** propio, no se tocaron.
- Ni una prueba con un cliente MCP de terceros; se usó el cliente del SDK por
  HTTP, que es el mismo protocolo.
