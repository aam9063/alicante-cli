# Review OPO-03

Revisión de `jobs pools` / `bolsas` (convocatorias de bolsas de empleo temporal)
sobre `d27d346..HEAD` en `al/opo-03`.

## Veredicto

**Apto.** Sin bloqueos y sin defectos de producto: el escritor paró cuando le
faltaban dos cambios fuera de su superficie y los resolvió el orquestador, que
son las dos únicas modificaciones que hice yo sobre su trabajo. Una de ellas
obligaba a algo más que editar una celda: la fila legal de SRC-BOLSAS pedía leer
en origen el aviso legal y el `robots.txt` **antes** de escribir el paquete
(P-12), y eso se hizo hoy y quedó anotado en la fila, sin tocar la firma.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio.**
La revisión nativa de RDD no está debida para este candidato (misma política que
en OPO-02: riesgo medio, bajo presupuesto) y el verificador independiente solo se
admite con un ítem de riesgo alto declarado, que este cambio no tiene. Se dice
tal cual en lugar de fingir un revisor separado.

## Alcance

`internal/source/bolsas/` (listado y ficha, `httpx` y caché), `App.JobPools`, el
cuerpo de `pools`/`bolsas` con sus filtros y códigos de salida, `schemas/job_pool.json`,
tres goldens y la fila `## pools` del Feature Map. Fuera de alcance: integrantes
de las bolsas (por diseño, S4), la vigilancia de esas convocatorias (WATCH-02) y
la herramienta MCP (MCP-02).

## Decisiones del orquestador sobre lo que el escritor dejó abierto

1. **`docs/legal.md`, fila SRC-BOLSAS.** Se completaron las celdas **Paquete**
   (`bolsas/ (por decidir)` → `internal/source/bolsas/`), **Leído** y
   **robots.txt**. *No se toca la firma*: sigue siendo la del 2026-12-11 de
   Albert, y un agente no firma ni refirma una fila. Antes de editar se leyó en
   origen, hoy:
   - `https://w3.alicante.es/robots.txt` → **404, no publica `robots.txt`**, lo
     mismo que ya documentaba la fila de SRC-OPO (mismo host).
   - `https://www.alicante.es/robots.txt` → `User-agent: *`, `Crawl-delay: 10`,
     y las reglas `Disallow` son de rutas internas (`/includes/`, `/misc/`,
     `/modules/`, `/profiles/`, `/scripts/`, `/themes/`, `/CHANGELOG.txt`,
     `/cron.php`): **ninguna afecta a `/es/contenidos/`**, que es la ruta que
     consumimos.
   - Aviso legal del portal: `https://www.alicante.es/es/contenidos/aviso-legal`
     (30-03-2023), el mismo que enlazan las páginas de `w3.alicante.es`, como ya
     estaba anotado para SRC-OPO.

   Con eso `scripts/check_legal.sh` vuelve a verde por la vía honesta, no
   saltándose el gate.
2. **`internal/cli/help_test.go`.** Se borró de `TestFamilyRoutesRunTheRow` la
   fila `{[]string{"jobs", "pools"}, "alicante pools"}`, que fijaba el stub de
   OPO-03 —el que respondía «Este comando todavía no está implementado.»—. Es el
   test que la propia tarea sustituye; el resto de la tabla sigue igual.

## Verificación ejecutada

- `bash scripts/check.sh` → `==> check: OK` (gofmt, build, vet, staticcheck,
  govulncheck, `go test ./...`, `tui-smoke`, `lint_comments`, `scan_pii` con su
  self-test, `check_legal`, `check_feature_map`).
- `bash scripts/check_legal.sh` → `check_legal: OK` tras anotar la fila.
- `go test ./internal/source/bolsas/ ./internal/app/ ./internal/cli/ -count=1` →
  los tres `ok`, incluidos `TestPoolsRowAliasAndFamilyPathPrintTheSame` (S1),
  `TestPoolsEmptyListingExitsZero` y `TestPoolsUpstreamDownExitsFive` (S8),
  `TestPoolsOutputCarriesNoPeopleKeys` (S4) y `TestPoolsValidatesAgainstItsSchema`.
- Contra las capturas servidas en loopback: `bolsas`, `pools --json`,
  `jobs pools --json` y `bolsas --json` salen **byte a byte iguales** (`cmp`),
  exit 0; `--limit 1` exit 0; `--year 2026 --grep "Gestión"` exit 0 con el
  `meta.notice` que avisa de que el filtro se aplica en la lectura porque la
  fuente no filtra en el origen (S7); `--year 2025` exit 0 con «0 bolsas / Sin
  bolsas con los filtros indicados» (S8).
- Golden de texto leído entero: título, convocatoria, grupo, turno, acceso,
  estado y documentos. **Ninguna persona.**
- Lectura del código con hipótesis hostiles en las dos piezas que pueden servir
  personas o inventar datos: `parseListing` (vocabulario cerrado y
  `source_changed` ante una etiqueta nueva o un identificador repetido) y el
  filtro de documentos de la ficha.

## Hallazgos

**Sin bloqueos.**

1. **S4 (nadie del censo de la bolsa) se cumple por tres mecanismos distintos, y
   eso es lo que lo hace sólido.** *Hecho observado.* (a) El `Client` exporta
   `Fetch`, `FetchFicha` y `SourceURL` y nada más: no existe una función que
   pida las listas de admitidos (`TestParserNeverFetchesTheAdmittedLists`, igual
   que en `oposiciones`). (b) El filtro de documentos de la ficha descarta las
   páginas con nombres **por nombre y no por forma** —`lista_`, `listado`,
   `notas_`, `tribunal`, `instancia`—, incluida la variante `.pdf`
   (`TestFetchFichaNeverServesNameLists`), que es exactamente el hueco que hubo
   que cerrar en OPO-02. (c) Las claves de la salida se pinzan
   (`TestPoolsOutputCarriesNoPeopleKeys`) y el golden no lleva ni un nombre.
   Las capturas, además, ya venían sin personas: SPIKE-04 no descargó nunca esas
   páginas por PII.
2. **Una etiqueta de estado nueva no se adivina.** *Hecho observado.* El
   vocabulario es cerrado y una etiqueta desconocida devuelve `source_changed`
   (exit 7) con el enlace a la issue prellenada, en vez de un estado inventado.
   Un identificador repetido en el listado también es `source_changed`: la
   duplicación sería una forma nueva del origen, no dos bolsas.
3. **Una lectura de ficha por tarjeta.** *Hecho observado y anotado en el Feature
   Map.* El listado no trae plazas ni estado completo, así que cada convocatoria
   se completa con su ficha, con la caché de una hora y una petición por host.
   Es cortés, y el `--offline` en `show` sale con código de uso como en sus
   hermanos; queda escrito en las trampas de la fila del mapa.
4. **`seats` queda en `null` cuando la fuente no publica plazas.** *Hecho
   observado.* No se rellena con una suposición; el esquema lo admite y el
   render omite la parte de plazas.

## Lo que no se pudo verificar

- **Una lista de admitidos real, con nombres.** No se descarga, por PII y por
  diseño: el caso se cubre con el filtro y su test sintético, no con un byte real
  del sitio.
- **Más de una bolsa en el listado.** La captura tiene una; el comportamiento con
  varias lo cubren los tests con capturas sintéticas, no una lectura real.
