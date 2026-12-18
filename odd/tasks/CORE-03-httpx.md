# CORE-03 · httpx: cliente HTTP común

Rama `al/core-03-httpx`, worktree `C:/Users/alber/orca/alicante-cli-wt/core-03-httpx`, base `al/ops-01-esqueleto` (OPS-01).
Dueño de superficie: `internal/httpx/`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| CORE-03 | `httpx`: UA, caché por fuente, reintentos, sin reintento en 403/429/anti-bot, una petición por host | Tests con `httptest` |»

**S2.** ARRANQUE §3 P-06, verbatim: «**Educado con el servidor.** User-Agent propio `alicante-cli/<versión> (+repo)`, sin fingir navegador. Caché por fuente (sección 7.2). Reintentos solo ante 5xx y conexión caída, 3 como máximo con espera creciente. Nunca reintenta 403, 429 ni páginas anti-bot. Una petición a la vez por host.»

**S3.** ARRANQUE §7.2, verbatim: «| Fuente | TTL |
|---|---|
| Servicios de cita, catálogo de trámites, índice de normativa | 24 h |
| Huecos de cita | 2 min (y nunca más de una consulta por gestión y día cada 2 min) |
| Edictos RSS | 15 min |
| Oposiciones | 1 h |
| Boletines, pleno, contratos, subvenciones | 6 h |
| Calendario fiscal, inhábiles | 7 días |
| Tiempos de bus, parkings, aire | 60 s |
| Farmacias de guardia | Hasta el próximo cambio de turno que indique la fuente, y nunca más de 6 h. Si la caché es de otro día, no se usa: se dice y se da el teléfono del COF |
| Ecopuntos, equipamientos, cortes de agua | 24 h, 24 h y 6 h |»

**S4.** ARRANQUE §8.2, verbatim: «`internal/httpx` es el **único** paquete que hace HTTP. Nadie más importa `net/http` (lo comprueba un test de arquitectura).»

**S5.** AGENTS.md §5.1, verbatim: «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx` | `internal/archtest`»

**S6.** AGENTS.md §5.1, verbatim: «Ningún test de PR toca la red | `httpx` en modo test falla si el host no es `127.0.0.1`»

**S7.** ARRANQUE §10, verbatim: «- Ningún test de PR toca la red.»

**S8.** ARRANQUE §3 P-08, verbatim: «**Frescura visible.** `meta.retrieved_at`, `meta.published_at`, `meta.age_seconds`, `meta.stale`. Un agente nunca da como "ahora" un dato viejo sin decirlo.»

**S9.** ARRANQUE §14, verbatim: «| Bloqueo por anti-bot (403/429) | Sin reintento, código 5, caché, una petición a la vez por host |»

**S10.** ARRANQUE §5.2, verbatim: «`--json`, `--jsonl`, `--limit`, `--since`, `--until`, `--grep` (texto plano, sin regex por defecto), `--refresh` (ignora caché), `--offline` (solo caché e índice), `--lang es|va` (D-09), `--quiet`.» — `--refresh` y `--offline` se resuelven en este paquete como opciones del cliente.

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S1, S2 | Cliente con User-Agent propio, timeouts y una petición a la vez por host | pendiente |
| T2 | S1, S2, S9 | Reintentos: solo 5xx y conexión caída, máximo 3, espera creciente; 403, 429 y anti-bot nunca se reintentan y se clasifican para que el llamante pueda dar el código 5 | pendiente |
| T3 | S1, S3, S8, S10 | Caché por fuente con TTL, `--refresh` y `--offline`, y los datos de frescura (`retrieved_at`, `age_seconds`, `stale`) que necesita el sobre de respuesta | pendiente |
| T4 | S6, S7 | En modo test, cualquier host que no sea `127.0.0.1` falla antes de salir a la red | pendiente |
| T5 | S1, S6, S7 | Tests con `httptest`: reintento y no reintento por código, espera creciente, caché y TTL con reloj controlado, una petición por host, `--offline` sin caché | pendiente |

## Log

- **L1** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L2** (petición del humano, verbatim): «Vamos a empezar este proyecto. Dentro tienes los dos md para que los leas. Lo primero de todo crea la rama main y push al repo remoto y como default branch, sacas dev e igual al repo y a partir de ahi empiezas a trabajar»
- **L3** (decisión): Ola 1 autorizada por L1/L2 y por ARRANQUE §0 y §17. CORE-03 va en su propio worktree porque su superficie (`internal/httpx/`) no la toca ninguna otra unidad del lote.
- **L4** (restricción de esta unidad): no importar `internal/output`, `internal/errs`, `internal/config`, `internal/store` ni `internal/model`. Devolver errores de Go corrientes con el dato suficiente para que el llamante elija el código de salida (5 o 6). El reloj entra como dependencia explícita, nunca `time.Now()` escondido en la lógica.
