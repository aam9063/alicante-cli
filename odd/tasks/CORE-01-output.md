# CORE-01 · Salida, sobre de error, códigos y handoff

Rama `al/core-01-output`, worktree `C:/Users/alber/orca/alicante-cli-wt/core-01-output`, base `al/ops-01-esqueleto` (OPS-01).
Dueño de superficie: `internal/output/`, `internal/errs/`, `internal/errs/testdata/`.

## Specs

**S1.** ARRANQUE §3 P-01, verbatim: «**Texto legible por defecto** en stdout; con `--json`, un único valor JSON (o JSONL con `--jsonl`). Diagnóstico solo en stderr.»

**S2.** ARRANQUE §3 P-02, verbatim: «**Códigos de salida estables** y sobre de error JSON (sección 6.3).»

**S3.** ARRANQUE §6.1, verbatim: «Toda respuesta:

```json
{
  "schema_version": "1",
  "data": [...],
  "meta": {
    "source": "SRC-OPO",
    "source_url": "https://w3.alicante.es/rrhh/oposiciones/",
    "retrieved_at": "2026-12-10T09:12:03+01:00",
    "published_at": null,
    "age_seconds": 0,
    "stale": false,
    "license": null,
    "attribution": "Ayuntamiento de Alicante",
    "notice": null
  }
}
```»

**S4.** ARRANQUE §6.3, verbatim: «```json
{"error": {"type": "auth_required", "message": "Este trámite exige identificarse.", "exit_code": 3, "handoff": {...}}}
```

| Código | Tipos | Significado |
|---|---|---|
| 0 | | Éxito (mira `meta.stale` y `meta.notice`) |
| 1 | `internal` | Error inesperado (solo se muestra el tipo) |
| 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |
| 3 | `auth_required`, `person_action_required` | Hace falta Cl@ve o certificado (trae `handoff`), o la sesión de tramitar espera a la persona (identificarse, firmar, adjuntar) |
| 4 | `not_found` | Cita, norma, convocatoria, sesión o vigilancia inexistente |
| 5 | `rate_limited`, `blocked`, `upstream_unavailable` | 429, 403, página anti-bot o 5xx tras reintentos |
| 6 | `network`, `source_unavailable`, `browser_unavailable` | Sin red y sin caché; o no hay navegador, proveedor o sesión para tramitar (vuelve al `handoff`) |
| 7 | `source_changed` | La web cambió de forma (404 en URL conocida, HTML o JSON con forma inesperada). Mensaje con enlace a issue prellenada |
| 130 | | Interrumpido |»

**S5.** ARRANQUE §6.4, verbatim: «```json
"handoff": {
  "required": true,
  "level": "high",
  "methods": ["clave", "certificate"],
  "url": "https://sedeelectronica.alicante.es/...",
  "alternatives": [{"method": "certificate", "url": "..."}],
  "instructions": "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
  "clave_status": "ok | degraded | down | unknown",
  "checked_at": "..."
}
```»

**S6.** ARRANQUE §3 P-08, verbatim: «**Frescura visible.** `meta.retrieved_at`, `meta.published_at`, `meta.age_seconds`, `meta.stale`. Un agente nunca da como "ahora" un dato viejo sin decirlo.»

**S7.** ARRANQUE §3 P-09, verbatim: «**El esquema es un contrato** con `schema_version`. Cambios en PR aparte y en el CHANGELOG.»

**S8.** ARRANQUE §10, verbatim: «| Contrato | Salida contra `schemas/` y golden files | Sí |»

**S9.** AGENTS.md §5.1, verbatim: «stdout solo lleva el resultado; diagnóstico a stderr | Test punta a punta que captura ambos flujos»

**S10.** ARRANQUE §15, verbatim: «| CORE-01 | Salida, sobre de error, códigos de 6.3, objeto `handoff` | Golden files por código |»

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S2, S4 | `internal/errs`: tipos de error tipados, mapeo tipo → código de salida, sobre JSON del error | pendiente |
| T2 | S1, S3, S6, S7 | `internal/output`: sobre de respuesta (`schema_version`, `data`, `meta`), render JSON y JSONL, diagnóstico a stderr | pendiente |
| T3 | S5 | `internal/output` (o `internal/errs` si encaja mejor): objeto `handoff` completo | pendiente |
| T4 | S8, S9, S10 | `internal/output/testdata/`: un golden por código de salida y por forma de salida | pendiente |

## Log

- **L1** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L2** (petición del humano, verbatim): «Vamos a empezar este proyecto. Dentro tienes los dos md para que los leas. Lo primero de todo crea la rama main y push al repo remoto y como default branch, sacas dev e igual al repo y a partir de ahi empiezas a trabajar»
- **L3** (decisión): Ola 1 autorizada por L1/L2 y por ARRANQUE §0 y §17. CORE-01 se ejecuta en su propio worktree porque no comparte superficie con CORE-02, CORE-03, CORE-04 ni MODEL-01.
- **L4** (restricción de esta unidad): no importar `internal/config`, `internal/httpx`, `internal/store` ni `internal/model`; esas unidades se están escribiendo en paralelo. Este paquete es hoja y no conoce fuentes.
