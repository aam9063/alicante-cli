# Changelog

Formato de [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); la
gestión de versiones sigue [SemVer](https://semver.org/lang/es/). Las entradas
de los cambios del esquema (`schema_version`, P-09) van en este fichero, en su
propio grupo cuando aplica.

No hay ninguna fecha de release publicada todavía: nada se ha etiquetado ni
publicado (la release la dispara el dueño con un tag `v*`, REL-01).

## [Unreleased]

### Added

- Índice agrupado de la terminal (UX-02) y `help TEMA` por tema; `alicante`
  sin argumentos abre la TUI con banner, índice y buscador universal (UX-01,
  TUI-01, TUI-03) y en tubería o CI imprime el mismo índice sin color.
- Comandos de lectura contra las fuentes del Ayuntamiento, cada uno con
  salida legible, `--json`/`--jsonl`, esquema JSON y goldens:
  - **Citas y trámites**: `cita` (huecos, reservar, anular; las escrituras
    solo con `--confirm` tras el «sí» de la persona), `tramites` (catálogo y
    fichas), `tramitar`/`procedures do` (sesiones con navegador), `acceder`.
  - **Normativa y publicaciones**: `normativa` (`list`, `show`, `sync`,
    `search`, `drafts`), `urbanismo`, `edictos`, `boletin` (BOE y DOGV; BOP
    pendiente), `noticias`, `agenda`.
  - **Empleo público**: `oposiciones` (`list`, `show`, `cross`), `bolsas`.
  - **Vivienda**: `vivienda` (`programs`, `requirements`, `census`, `calls`,
    `promotions`).
  - **Deportes**: `calendario`, `cursos`, `natacion`, `instalaciones`,
    `cuenta`, `pista`, `precios`, `devoluciones`, `entidades`.
  - **Ayuntamiento y dinero público**: `pleno`, `contratos` (PLACSP),
    `subvenciones` (BDNS), `presupuesto`, `tributos`, `inhabiles`, `plazo`
    (cómputo de la Ley 39/2015).
  - **Ciudad**: `bus` (GTFS del NAP, con `ALICANTE_NAP_TOKEN`), `tram`,
    `aire`, `playas`.
  - **Vida diaria**: `farmacias` (handoff), `reciclaje`, `agua` (handoff),
    `zbe` (cita la ordenanza, no interpreta), `grua`, `equipamientos`
    (`places` + `places sync`), `calle`, `objetos-perdidos`, `aviso`.
- Buscador universal `search` sobre los índices que existen: comandos y
  artículos de normativa (`regs sync`); trámites, oposiciones, edictos y
  plenos entran cuando tengan índice propio.
- Vigilancias `watch` (Ola 7): tipos con intervalo mínimo, sinks `stdout`,
  `file`, `desktop`, `smtp`, `telegram`, `ntfy` y `webhook`; un aviso lleva
  solo título recortado y URL oficial, nunca datos de terceros.
- Servidor MCP (Ola 8): stdio y HTTP con token, 53 herramientas de lectura
  (`readOnlyHint`), resources de normativa y prompts; con `--allow-tramitar`
  se registran las seis herramientas de tramitar y la confirmación de la
  persona viaja por elicitation, nunca por un `confirm` del agente. `book` y
  `cancel` de cita no se registran nunca.
- `alicante skills` (la SKILL.md del producto para agentes) y `alicante
  schema NAME` (los esquemas viajan dentro del binario).
- `doctor`: diagnóstico de la instalación local, sin red.
- Distribución (REL-01): `.goreleaser.yaml` (linux/darwin/windows ×
  amd64/arm64, `CGO_ENABLED=0`, ldflags con `-X main.version`), el workflow
  `release.yml` con tags `v*`, `scripts/install.sh`, plantillas de Homebrew
  y Scoop en `packaging/`, `LICENSE` (MIT, «alicante-cli contributors») y
  este `CHANGELOG.md`.

### Changed

- `alicante schema` dejó de ser un stub (OPS-02): sirve cada esquema byte a
  byte y lista los disponibles cuando falta el nombre.

### Pendiente (se dice, no se inventa)

- El catálogo de `tramitar` está vacío: `procedures do list` sirve una lista
  vacía con `meta.notice` y `plan`/`start` responden 4 hasta que el dueño
  recorra un trámite real (TRAMITA-05/DEP-08); la fila legal de SRC-BPM
  sigue pendiente de firma.
- Fuentes y comandos pendientes declarados en el backlog: BOP (PUB-02),
  `parking` (MOV-03), Deporte Escolar (DEP-05), reservas de la plataforma de
  deportes (DEP-08), `grants_list` y otras herramientas MCP, y los índices de
  búsqueda que faltan.
- Documentación pública pendiente: `docs/sources.md`, `cli-spec.md`,
  `mcp.md`, `adr/` y `glossary.md` (docs/glossary.md llega con otra tarea).
- La versión del binario sigue siendo `0.1.0` hasta la primera release.
