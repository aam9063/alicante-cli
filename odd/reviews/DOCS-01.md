# DOCS-01 · review

Las docs públicas que el ARRANQUE y AGENTS.md ya citaban y no existían:
`docs/sources.md` (una sección por fuente, derivada de `docs/legal.md`,
`docs/feature-map.md`, `docs/spikes/*.md` y los ficheros reales de
`testdata/`), `docs/cli-spec.md` (el contrato de la CLI según el binario y
ARRANQUE §6), `docs/mcp.md` (el servidor MCP según el registro real: 53
herramientas de lectura contadas, las seis de tramitar tras `--allow-tramitar`,
el flujo de elicitación, resources y prompts), `docs/adr/` (un ADR por decisión
D-01..D-22 de la tabla de ARRANQUE §16) y `docs/glossary.md` (los 16 términos
de AGENTS.md §9). Rama `al/docs-publicas`, worktree `alicante-cli-wt/docs-pub`,
ola 8. Commits `d2dc074` (tarea), `d67dee4` (ronda de correcciones) y el del
informe. `docs/legal.md` (y su firma) y `docs/ARRANQUE.md` no se tocaron; ningún
fichero de código ni esquema cambió.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario construido y sondas propias (conteo de las 53
herramientas desde `internal/mcp/tools_*.go`, `bin/alicante --help`, `zzz
--json`, `schema`, comprobación de enlaces y de capturas contra `testdata/`).
Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir. Sin defectos de fondo.** El juez verificó lo
cargante: las 53 herramientas de lectura contadas nombre a nombre coinciden con
`docs/mcp.md`, las anotaciones de las seis de tramitar, el flujo de elicitación,
los 2 resources y 3 prompts; las flags, grupos, alias, códigos de salida y
sobres de `docs/cli-spec.md` reproducen el binario byte a byte y las citas de
§6.1/§6.2/§6.3/§6.4 son verbatim; unas quince fuentes de `docs/sources.md`
cuadran con las filas de `docs/legal.md`, los spikes y los listados reales de
`testdata/` (URLs, capturas, fechas, tamaños, `Disallow: /datos/` del DOGV,
robots/403 del BOP, los 85 ítems de edictos, los plazos de deportes); los 22 ADR
citan la tabla de §16 verbatim y solo ficheros que existen; el glosario no
inventa definiciones de repositorio. Los seis hallazgos fueron de exactitud
documental (2 medios, 3 bajos, 1 nit), corregidos en la ronda. `docs/legal.md` y
`docs/ARRANQUE.md` intactos; `check_legal`, `lint_comments` y `scan_pii` en
verde; `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` → **EXIT=0**.

## Hallazgos

- **JD-A-001 · medio · `docs/mcp.md`.** La nota de divergencia con §9 decía que
  ARRANQUE nombra «`grua`-afines» que no existen; §9 no nombra ninguna
  herramienta de grúa, y sí nombra `grants_list`, que no tiene herramienta MCP en
  el registro real. *Corregido:* la lista cita `grants_list` como la divergencia
  real (y `transit_arrivals`/`air` con el nombre que sí existe, `bus_arrivals`).

- **JD-A-002 · bajo · `docs/cli-spec.md`.** Decía que `meta` lleva «exactamente
  estos ocho campos» y enumeraba nueve (el `Meta` real tiene nueve), con un
  paréntesis que atribuía `schema_version` a `meta`. *Corregido:* nueve campos,
  sin el paréntesis.

- **JD-A-003 · bajo · `docs/cli-spec.md`.** El ejemplo de esquemas citaba
  `schemas/edict.json`, que no existe (el de edictos es `notice.json`).
  *Corregido:* `notice.json`.

- **JD-A-004 · medio · `docs/glossary.md`.** Expandía OEP como «Oficina de
  Empleo Público», que no es el significado estándar y contradice la evidencia
  del repo (los spikes hablan del «año o los años del OEP de origen de la
  plaza»). *Corregido:* Oferta de Empleo Público, con la nota de que el repo solo
  lo nombra y la expansión es el significado estándar público.

- **JD-A-005 · bajo · `docs/adr/0007`.** Las consecuencias decían que «el
  empadronamiento es el trámite certificado por la persona propietaria
  (TRAMITA-05)» como si ya estuviera; el catálogo está vacío y espera el
  recorrido real. *Corregido:* «será el primer trámite certificado cuando el
  propietario lo recorra, pendiente de SPIKE-09 y TRAMITA-05».

- **JD-A-006 · nit · `docs/glossary.md`.** La cita del handoff atribuía «ARRANQUE
  §intro», que no existe; la frase es de §1.1. *Corregido:* cita a §1.1.
