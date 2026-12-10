# MODEL-01 · Modelos de la §4 y JSON Schema

Rama `al/model-01`, worktree `C:/Users/alber/orca/alicante-cli-wt/model-01`, base `al/ops-01-esqueleto` (OPS-01).
Dueño de superficie: `internal/model/`, `schemas/`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| MODEL-01 | Modelos de la sección 4 y JSON Schema | Validación en CI |»

**S2.** ARRANQUE §4, verbatim: «Todos los objetos llevan `id` estable, `source`, `source_url` y `retrieved_at`. Fechas en ISO 8601 con zona; la salida legible usa la hora de Madrid.»

**S3.** ARRANQUE §4, verbatim (entidades):
«| `AppointmentService` | `code` (`ÁREA-GESTIÓN`), `area`, `name`, `office`, `phone_only`, `days_ahead`, `needs_reason` |
| `AppointmentSlot` | `service_code`, `date`, `time`, `queue_id`, `office` |
| `Appointment` | `code`, `service_code`, `date`, `time`, `office`, `status` (el documento nunca se devuelve completo: se enmascara `***1234*`) |
| `Procedure` | `id`, `title`, `area`, `description`, `documents[]`, `places[]`, `online_url`, `auth` (`none`, `clave`, `certificate`), `handoff` |
| `Notice` (edicto) | `id`, `title`, `category` (`municipal`, `other_body`), `published_at`, `url`, `expediente` (si viene en el título), `raw_title` |
| `Regulation` | `id`, `title`, `kind` (`ordenanza_fiscal`, `ordenanza`, `reglamento`, `estatutos`, `instruccion`, `criterio_urbanistico`, `decreto`, `otra`), `subkind` (impuesto, tasa, precio público...), `area`, `approved_by`, `approved_at`, `bulletin` (`{name: "BOP", number, date}`), `in_force_from`, `pdf_url`, `sha256`, `articles[]` |
| `Article` | `regulation_id`, `number`, `heading`, `text`, `path` (título/capítulo/sección) |
| `DraftRegulation` | `title`, `stage` (`consulta_previa`, `exposicion_publica`, `aprobacion_inicial`, `aprobacion_definitiva`), `deadline`, `url` |
| `JobCall` (oposición) | `year`, `nconv`, `idconv`, `title`, `group` (A1...OAP), `shift` (`libre`, `promocion_interna`, `movilidad`, `estabilizacion`, `diversidad_funcional`...), `seats`, `access` (`oposicion`, `concurso`, `concurso_oposicion`), `status`, `status_history[]`, `documents[]` |
| `BulletinEntry` | `bulletin` (`BOP`, `BOE`, `DOGV`), `number`, `date`, `issuer`, `title`, `kind`, `url`, `pdf_url` |
| `CouncilSession` | `body` (`pleno`, `jgl`), `number`, `kind` (`ordinaria`, `extraordinaria`, `urgente`), `date`, `agenda[]`, `stream_url`, `minutes_url` |
| `Tender` | `placsp_id`, `title`, `type`, `status`, `budget`, `deadline`, `awardee`, `url` |
| `Grant` | `bdns_code`, `title`, `budget`, `open_from`, `open_to`, `beneficiaries`, `url` |
| `TaxPeriod` | `tax`, `from`, `to`, `direct_debit_date`, `rule_note` |
| `Holiday` | `date`, `scope` (`nacional`, `autonomico`, `local`), `name`, `source` |
| `Deadline` | ver `tramites-cli` `docs/plazos.md`: mismo vocabulario (`assumed`, `provisional`, `pending_human_decision`...) |
| `Stop`, `Arrival`, `Parking`, `AirReading`, `Beach` | Ola 6, se define tras SPIKE-07 |
| `PharmacyDuty` | `date`, `from`, `to` (la guardia puede cruzar medianoche), `zone`, `name`, `address`, `phone`, `lat`, `lon` (si la fuente los da), `source`, `retrieved_at` |
| `EcoPoint` | `date`, `shift` (`morning`, `afternoon`), `location`, `district`, `accepted[]` |
| `WaterOutage` | `streets[]`, `from`, `to`, `reason`, `url` |
| `SportsActivity` | `id`, `season`, `name`, `family` (`acuatica`, `sala`, `aire_libre`, `adaptada`, `mayores`), `min_age`, `max_age`, `level`, `facility`, `days[]`, `time`, `price` (con cita a la ordenanza), `bonus_note`, `enrolment` (`sorteo`, `directa`) |
| `SportsWindow` | `kind` (`preinscripcion`, `sorteo`, `matricula`, `renovacion`, `reserva_temporada`, `inscripcion_escolar`, `subvencion`), `audience` (`personas`, `menores`, `entidades`), `from`, `to`, `opens_at_time`, `source_url` |
| `TrackStatus` | `date`, `open_now` (bool o `null` si no se puede saber), `hours_today[]`, `schedule_period` (`general`, `verano`, `festivo`, `especial`), `closures[]` (competiciones, obras, avisos con fecha y fuente), `protocol_version` (fecha del protocolo vigente), `access` (`federado`, `entidad`, `entrada`, `abono`), `source_urls[]` |
| `SportsFacility` | `id`, `name`, `kind` (`piscina`, `pabellon`, `polideportivo`, `campo`, `pistas`, `estadio`), `address`, `phone`, `hours[]`, `bookable_online` (bool), `rules_url` |
| `HousingProgram` | `id`, `name`, `owner` (`PMVA`, `EVha`, `Ayuntamiento`), `target` (`jovenes`, `mayores`, `general`, `vulnerables`, `universitarios`...), `regime` (`alquiler_social`, `alquiler_asequible`, `venta_vpp`, `alquiler_opcion_compra`, `ayuda_alquiler`), `requirements[]` (cada uno con `text` y `source_url`), `how_to_apply` (`handoff`), `open` |
| `HousingPromotion` | `id`, `name`, `neighbourhood`, `promoter` (`PMVA`, `Plan Vive/EVha`, `cooperativa`, `privada VPP`), `units_total`, `units_public`, `regime`, `target`, `rent_from`, `status` (`planificada`, `licitacion`, `adjudicada_obra`, `en_obras`, `adjudicacion_a_demandantes`, `entregada`), `status_date`, `evidence[]` (`{url, date, kind: noticia\|acuerdo\|contrato\|boletin}`) |
| `Facility` | `id`, `kind` (`biblioteca`, `centro_social`, `mercado`, `oficina`, `deportivo`, `museo`...), `name`, `address`, `phone`, `hours[]`, `exceptions[]`, `map_url` |»

**S4.** ARRANQUE §3 P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`.»

**S5.** ARRANQUE §3 P-05, verbatim: «**Atribución y referencia oficial siempre** (2.3). Una norma sin referencia de publicación se marca `unverified_publication: true`.»

**S6.** ARRANQUE §3 P-09, verbatim: «**El esquema es un contrato** con `schema_version`. Cambios en PR aparte y en el CHANGELOG.»

**S7.** ARRANQUE §6.1, verbatim: «```json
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

**S8.** ARRANQUE §6.2, verbatim: «`alicante schema <nombre>` imprime el JSON Schema. Los tests validan la salida real contra él.»

**S9.** AGENTS.md §5.1, verbatim: «Sin escapes de tipos: ni `interface{}`/`any` en modelos públicos, ni `//nolint` sin motivo, ni `unsafe` | `staticcheck` + `scripts/lint_comments.sh`»

**S10.** ARRANQUE §8.1, verbatim: «| Fechas | `time` con `time/tzdata` embebido |»

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S2, S4, S9 | Tipos base comunes: identificador, fuente, frescura, campos `raw_*`, fechas con zona y `null` explícito en vez de cero inventado | hecha (00e30a5) |
| T2 | S3, S4 | Entidades de la Ola 2 a Ola 4 (cita, trámites, edictos, normativa y artículos, proyectos, oposiciones, boletines, pleno, contratos, subvenciones, calendario fiscal, inhábiles, plazos) | hecha (00e30a5) |
| T3 | S3, S4 | Entidades de la Ola 5B, 5C y 6 (farmacias, vida diaria, vivienda, deportes, ciudad), incluidas las que la §4 deja «se define tras SPIKE-07» con el mismo criterio de campos que las demás | hecha (00e30a5) |
| T4 | S6, S7, S8 | `schemas/`: un JSON Schema por entidad pública y por el sobre de respuesta, con `schema_version` y validación de los datos reales del modelo | hecha (00e30a5) |
| T5 | S5, S6, S9 | Reglas del contrato comprobadas por test: ningún campo inventado, `unverified_publication` cuando falta la referencia, sin `any` en los modelos públicos | hecha (00e30a5) |
| T6 | S8 | Test que valida la salida real contra `schemas/` (el que la CI ejecuta como «Validación en CI») | hecha (00e30a5) |

## Log

- **L1** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L2** (petición del humano, verbatim): «Vamos a empezar este proyecto. Dentro tienes los dos md para que los leas. Lo primero de todo crea la rama main y push al repo remoto y como default branch, sacas dev e igual al repo y a partir de ahi empiezas a trabajar»
- **L3** (decisión): Ola 1 autorizada por L1/L2 y por ARRANQUE §0 y §17. MODEL-01 va en su propio worktree porque su superficie (`internal/model/` y `schemas/`) no la toca ninguna otra unidad del lote.
- **L4** (restricción de esta unidad): no importar `internal/output`, `internal/errs`, `internal/config`, `internal/httpx` ni `internal/store`; esas unidades se escriben en paralelo. `internal/model` no conoce red, ni disco, ni reloj global.
- **L5** (alcance): las entidades que la §4 remite a un SPIKE (`Stop`, `Arrival`, `Parking`, `AirReading`, `Beach`) se definen con los campos mínimos que la propia §4 fija y se completan en su ola cuando el SPIKE diga la forma real. No se inventan campos nuevos.
- **L6** (decisión): `Handoff` and the envelope belong to `internal/output` (it owns ARRANQUE §6.1 and §6.4 and does not import `model`); the L4 restriction is lifted because `internal/output` merged into `dev` before this unit.
- **L7** (corrección de review): ronda de corrección tras review independiente. Majors: el invariante de AGENTS §5.1 de `housing_promotion` pasa a condicional en el esquema (`if`/`then`: con `status` se exigen `status_date` y `evidence`), los modelos siguen sin inventar estado; se registra la decisión de L6; `age_seconds` pasa a nullable en `schemas/envelope.json` (null = desconocido). Minors: `Validate()` del contrato base en la interfaz `Entity`, patrones de fecha con año plausible (`^2[0-9]{3}-...`, `0001-01-01` rechazado), máscara del documento con cuatro alfanuméricos pendiente de confirmar contra captura anonimizada de `citaprevia`, `minLength: 1` en los `status` de appointment/job_call/deadline, ceros legítimos permitidos en `walkJSON` bajo `age_seconds` y `price`, muestra mínima de promoción que deja el estado nil, y esta tabla puesta al día.
