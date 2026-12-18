# Review report: SEDE-04

- **Reviewer:** `jd-judge-a` (juez adversarial ciego, contexto limpio, solo lectura) + ronda de correcciones aplicada por el orquestador
- **Date:** 2026-12-10
- **Scope reviewed:** `dev..HEAD` en `al/ola2-sede-04`: `internal/source/sede/carpeta.go`, `internal/app/access.go`, `internal/model/access.go`, `internal/cli/access.go`, `schemas/access.json`, goldens, y dos cambios en código compartido (`internal/source/sede/client.go`, `internal/app/notices.go`)

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| warning | `internal/source/sede/carpeta.go` (`parseCarpetaAccessURL`) | **El `href` del botón se servía como `handoff.url` sin validar host ni esquema.** Una página que conservara los cuatro contenidos pero apuntara el botón a otro host (phishing), a `//otro`, a `http://` o a `javascript:` se entregaba con nivel `high` y la instrucción «Abre este enlace e identifícate tú», sin `source_changed`: los chequeos de contenidos y de enlace eran independientes. El propio repo ya validaba host para el enlace del tramitador (`internal/source/tramites/parse.go`). Un handoff es la única salida donde el programa pide confianza, así que este era el hallazgo que importaba. | **Corregido.** Tras resolver, el enlace debe ser `https` y vivir en el mismo host que la sede; cualquier otra cosa para con `source_changed` (exit 7). Cuatro casos en `TestCarpetaAccessURLMustBeTheSede`. |
| suggestion | `internal/source/sede/carpeta.go` (`parseCarpetaAccessURL`) | El pareo etiqueta-ancla cogía la **primera** aparición del texto y el `<a ` más cercano anterior **sin comprobar que no hubiera un `</a>` en medio**: si la etiqueta apareciera antes fuera de un enlace (una `meta description`, por ejemplo), el `href` pareado sería el de cualquier enlace de navegación y viajaría como `handoff.url` en silencio. | **Corregido.** Un `</a>` entre la etiqueta y su ancla para el parse. `TestCarpetaAccessLabelOutsideAnAnchorIsRefused`. |
| suggestion | `internal/app/access.go` (`matchCarpetaSection`) | **El pareo por subcadena aceptaba tokens que no identifican nada**: `acceder y` respondía exit 0 con «Expedientes municipales **y** registro…» (observado ejecutando el binario), e igual `tra` o `io`, mientras la ayuda promete una palabra que identifique un solo contenido. | **Corregido.** Un token de menos de cuatro letras (plegado) es error de uso que lista los contenidos válidos, y se responde **antes** de la petición. Siguen valiendo `padron`→«Datos de empadronamiento» y las frases (`MULTAS DE TRAFICO`). |
| suggestion | `internal/app/access.go` (compuerta de vocabulario) | **La compuerta previa al fetch solo cubría `notificaciones` exacto**: `acceder ""` y `acceder notificación` hacían una petición de red antes del error de uso, gastando una petición cortés en un input sabiamente malo. | **Corregido.** Vacío y demasiado corto se responden sin red (`TestAccessShortOrEmptySectionIsRefusedBeforeTheFetch`, que comprueba que la fuente no se consultó). |
| suggestion | `internal/source/sede/carpeta.go` (`parseCarpetaContents`) | **Los contenidos servidos no eran byte a byte los de la página**: se recortaba el punto final de cada `<li>` y se normalizaban espacios, mientras el código y el feature map decían «verbatim»; P-04 pide conservar el texto original. | **Decisión documentada donde ocurre**: el punto es puntuación de la lista y no del contenido (S6 los lista sin él), el resto se conserva y la comparación sigue exigiendo el texto exacto, así que nada más se normaliza. |

## Veredicto

Aprobar tras una ronda de correcciones → **cumplido**. El hallazgo era el correcto para un comando que existe para decirle a una persona «abre este enlace e identifícate»: la procedencia del enlace no estaba comprobada, y ahora sí, con el precedente que el propio repo ya tenía para el tramitador. Las demás eran de la misma familia que en las tareas anteriores —contratos que la ayuda promete y el código no cumple— y están cerradas con test.

Lo que la tarea existía para demostrar se verificó ejecutando: el comando **nunca** sigue la identificación (servidores falsos que fallan si se pide `identifica-clave.php`; `httpx` no tiene cookie jar, así que `CARPETA_SID` no se guarda ni se envía); no inventa ninguna URL ni sección (`notificaciones` se rechaza porque la página no lo publica, sin enlace inventado); una landing rota para con `source_changed` en vez de devolver una lista vacía; y el handoff cumple §6.4 al milímetro.

## Verificación

- `make check` **en verde**, incluido `govulncheck` tras el bump de toolchain de CHORE-01.
- RED→GREEN observado en fuente, caso de uso y CLI.
- El cambio en `internal/source/sede/client.go` (parametrizar `mapFetchError`) es compartido con `holidays`: el revisor comprobó que el mapa de mensajes del calendario es idéntico y que no se tocó ningún golden ni test de `holidays`.
- Binario: `acceder padron` (texto), `access multas --jsonl`, `acceder y` → exit 2 sin red, `acceder notificaciones` → exit 2 con el aviso, `acceder vegetales` → exit 2 con los válidos, `--offline` y `--json --jsonl` → exit 2.
- Handoff validado contra `schemas/handoff.json`.

### Not verified

- **Un recorrido real de la carpeta ciudadana**: exige identificarse, y eso es de la persona (P-10). Lo que hay detrás de la identificación no está observado y este comando no lo intenta.
- **`CARPETA_SID` y las cookies de sesión**: no se prueban contra el servidor real; se comprueba estructuralmente que `httpx` no tiene cookie jar y que el parser no abre la ruta de identificación.
- **`--refresh`**: se propaga, pero no se probó contra un cambio real de la página.
- **Composición con un `App` que inyecte solo la fuente de la sede en tests**: ningún test lo hace hoy; queda como trampa anotada por el revisor.
- **`make e2e`/`mcp-smoke`/`tui-smoke`/`browser-e2e`/`bench`**: ajenos a esta superficie; la herramienta MCP `access_link` llega con MCP-01.
