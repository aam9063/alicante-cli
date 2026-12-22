# Capturas de SPIKE-04 · Oposiciones y bolsas

Capturas recortadas (solo el bloque `<main>` de cada página, o el cuerpo del
fichero) tal y como las devolvió cada servidor. Sin nombres de personas: las
páginas de listas de admitidos y excluidos solo se capturaron en su índice de
letras, que no lleva nombres. Los teléfonos públicos de contacto municipal y el
correo del aviso legal están enmascarados con `[[TELEFONO_OCULTO]]` y
`[[EMAIL_OCULTO]]` porque el gate (`scripts/scan_pii.sh`) rechaza cualquier
número con forma de teléfono, sea municipal o no.

- Fecha de captura: 10-12-2026 (una sola pasada, sin reintentos; la única
  repetición fue resolver el 301 de `/rrhh/bolsas` → `/rrhh/bolsas/`).
- User-Agent: `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- Un maestro del detalle y el listado completo de peticiones:
  `docs/spikes/SPIKE-04-oposiciones.md`.

## Contenido

| Ruta | Qué es | Petición |
|---|---|---|
| `robots/www.alicante.es.robots.txt` | robots.txt de www.alicante.es (200) | `GET https://www.alicante.es/robots.txt` |
| `robots/w3.alicante.es.robots.404.txt` | cuerpo del 404: w3.alicante.es no publica robots.txt | `GET https://w3.alicante.es/robots.txt` |
| `aviso-legal/www.alicante.es.aviso-legal.main.html` | Aviso legal (LSSI) del Ayuntamiento; `w3.alicante.es` enlaza a esta misma página | `GET https://www.alicante.es/es/contenidos/aviso-legal` |
| `listado/oposiciones.listado.main.html` | Lista completa de convocatorias de oposiciones (126 entradas, sin paginación) | `GET https://w3.alicante.es/rrhh/oposiciones/` |
| `listado/oposiciones.listado.entries.json` | Las 126 entradas extraídas de la captura anterior. Claves derivadas todas en inglés (`header`, `year`, `nconv`, `idconv`, `title`, `group`, `shift`, `seats`, `access`, `status`, alineadas con `JobCall`); los valores se conservan verbatim en español tal y como los imprime la fuente | derivado, sin red |
| `ficha/oposicion.YYYY.nN.idM.main.html` | Ocho fichas de ejemplo en distintas fases (2025/18+37, 2025/10+20, 2025/29+22, 2025/6+11, 2024/3+14, 2024/4+14, 2024/37+32, 2024/35+31) | `GET https://w3.alicante.es/rrhh/oposiciones/oposicion.php?anyo=...&nconv=...&idconv=...` |
| `listas/lista_prov.2024.n3.id14.indice.main.html` | Índice de letras de la lista provisional de admitidos y excluidos (rangos a-f, g-l, m-q, r-z y «Todos (191)»; sin nombres) | `GET https://w3.alicante.es/rrhh/oposiciones/lista_prov.php?anyo=2024&idconv=14&nconv=3&letras=1` |
| `bolsas/empleo-temporal-ayuntamiento.main.html` | Página municipal de empleo temporal que enlaza a los procesos selectivos de bolsas | `GET https://www.alicante.es/es/contenidos/empleo-temporal-ayuntamiento` |
| `bolsas/bolsas.listado.main.html` | Lista de bolsas en w3 (una entrada activa) | `GET https://w3.alicante.es/rrhh/bolsas/` |
| `bolsas/bolsas.listado.provisionales.main.html` | La misma lista el 22-12-2026, con la bolsa en «Listas provisionales» (OPO-05; teléfonos ocultos) | `GET https://w3.alicante.es/rrhh/bolsas/` |
| `bolsas/bolsa.2026.n501.id1.provisionales.main.html` | Ficha de esa bolsa el 22-12-2026, en «Listas provisionales de admitidos y excluidos» (OPO-05; las listas con nombres no se han descargado) | `GET https://w3.alicante.es/rrhh/bolsas/bolsa.php?anyo=2026&nconv=501&idconv=1` |
| `bolsas/bolsa.2026.n501.id1.main.html` | Ficha de la bolsa activa | `GET https://w3.alicante.es/rrhh/bolsas/bolsa.php?anyo=2026&nconv=501&idconv=1` |

No se capturaron: páginas de listas con nombres (`lista_prov.php?letras=2..4`
y las equivalentes `lista_def*`), formularios de instancia
(`instancias/instancia_p1.php`), el PDF de `bases.php` (solo se probó una vez,
HTTP 200 `application/pdf`) ni ningún organismo autónomo (SRC-OOAA).
