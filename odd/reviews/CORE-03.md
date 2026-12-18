# Review report: CORE-03

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-10
- **Scope reviewed:** `dev..HEAD` en `al/core-03-httpx`: `internal/httpx/` (7 ficheros), el pin `toolchain go1.26.11` en `go.mod` y las dos apariciones de `go-version` en `.github/workflows/ci.yml`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **blocker** | `internal/httpx/httpx.go` (`client`, guard de modo test) | **El guard de modo test no cubría las redirecciones.** Comprobaba solo la URL inicial, así que un 302 a `http://localhost:1/x` se marcaba (`dial tcp [::1]:1`) en vez de rechazarse: cualquier redirección a un host público habría salido a la red desde un test, rompiendo la única capa dura de ARRANQUE §10 («Ningún test de PR toca la red»). Reproducido por el revisor con una sonda. | **Corregido.** `CheckRedirect` revalida cada salto: comprobación de host en modo test, traspaso del slot al host del salto y error clasificado (`test_refused`, código 6). Test de redirección a host no local que antes marcaba y ahora se rechaza sin marcar. |
| major | `internal/httpx/httpx.go` (`Options.MaxRetries`) | El tope de 3 reintentos de P-06 no se imponía: con `MaxRetries: 10` el servidor recibía **11 peticiones**, y el desplazamiento del backoff desbordaba con valores grandes. | **Corregido.** Tope saturado a 3 con test (4 peticiones, 3 esperas). |
| major | `internal/httpx/errors.go` (`Error()`) | La URL se imprimía sin redactar: un 403 sobre `http://user:secreto@host/...` llevaba las credenciales al mensaje (net/http solo enmascara la contraseña, no el usuario), y el error envuelto repetía la URL completa. | **Corregido.** `redactedURL` quita el userinfo y `redactCause` limpia el `url.Error` envuelto; la URL cruda queda solo en el campo estructurado. La query se conserva a propósito (es identidad de la petición) y queda documentado. |
| major | `internal/httpx/httpx.go` (`hostParts`, `slotFor`) | El slot de concurrencia se indexaba por `host:port`, no por host, así que dos puertos del mismo servidor corrían en paralelo contra P-06 («una petición a la vez por host»), y el test `TestDifferentHostsRunInParallel` **codificaba** la desviación como contrato. | **Corregido.** Clave por hostname, test reescrito (`TestSameHostnameAcrossPortsSharesOneSlot`) y nueva prueba interna que fija el recorte del puerto. |
| minor | `internal/httpx/cache.go` | Un 404 (o cualquier no-2xx) se cacheaba y se servía con `--offline` como si fueran datos, con `stale=false`. | **Corregido.** Solo se cachea 2xx; `--offline` sin caché válida devuelve `source_unavailable` (código 6). |
| minor | `internal/httpx/httpx.go` (`Options.Timeout`) | El doc decía «including retries» pero el timeout de `http.Client` es por intento. | **Corregido.** Documenta el peor caso real `(1+MaxRetries)·Timeout + BaseWait·(2^MaxRetries−1)`. |
| minor | `internal/httpx/httpx.go` | La cancelación de contexto se clasificaba como error de red y se reintentaba; la espera del backoff no respetaba el contexto. | **Corregido.** `ErrTypeCanceled` (código 2), sin reintento, y espera seleccionable sobre `ctx.Done()`, con test de cancelación durante un backoff de 10 s. |
| minor | `internal/httpx/errors.go` (`isAntiBotPage`) | La detección anti-bot buscaba subcadenas en los primeros 8 KB de cualquier 2xx: una página legítima que mencione «captcha» se clasificaba como bloqueo. | **Corregido.** Exige cabecera o marcador de challenge corroborado por el servidor; caminos `Cf-Mitigated` y Cloudflare con test. |
| minor | `internal/httpx/client_test.go` | Faltaban tests del User-Agent en los reintentos y en el salto redirigido, de la liberación del slot en error y cancelación, y los de concurrencia dependían de `time.Sleep`. | **Corregido.** Añadidos, y los de concurrencia usan canales en vez de dormir. |
| nit | `internal/httpx/cache.go` | `--offline` con `TTL: 0` servía una entrada previa sin marcarla nunca como vieja; el cuerpo servido era el mismo slice almacenado. | **Corregido.** Semántica documentada (TTL 0 + `--offline` siempre falla) y copias defensivas al guardar y al servir. |
| nit | `internal/httpx/httpx.go` | `defaultUserAgent` era código muerto. | **Corregido.** Eliminado. |
| nit | `internal/httpx/cache.go` | Caché sin cota ni expulsión: un servidor MCP de larga vida crece sin límite. | **Aplazado** con `// TODO(CORE-03)`: es una política que hay que decidir con el uso real, no inventar en la ronda. |

## Veredicto

Reject en la primera ronda → **correcciones aplicadas y verificadas**. El revisor aprobó el corazón del paquete (clasificación 5/6, no reintento de 403/429/anti-bot, caché por fuente con TTL y reloj inyectable, slot con liberación diferida, inexistencia por construcción de cualquier camino de escritura) y rechazó por el blocker y los tres majors, todos reproducidos con sondas ejecutadas. Las ocho correcciones tienen evidencia RED→GREEN observada: la sonda que marcaba `localhost:1` ahora devuelve `test_refused` sin marcar, el tope de reintentos devuelve 4/3/4, y el mensaje del 403 ya no contiene ni el usuario ni la contraseña.

### Not verified

- **`-race` no se ejecutó**: este host Windows no tiene compilador de C. Sustituido por los tests de concurrencia a `-count=3` (8 de 8 pasan tres veces).
- La tabla de marcadores anti-bot no se ha contrastado con una captura real de una fuente municipal; el revisor avisa del riesgo de falso positivo y la corrección lo acota, no lo elimina.
- Redes con un proxy que reescriba el host en el salto redirigido.
- Memoria y rendimiento de la caché y del mapa de slots a largo plazo.
- Que el pin `toolchain go1.26.11` haga descargar la toolchain en una máquina sin caché y sin red.
