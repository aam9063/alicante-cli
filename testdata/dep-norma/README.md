# Captura · las normas de deportes (DEP-04)

Lectura en origen del **2026-12-16**, anónima, una petición por recurso y 10 s
entre peticiones (`robots.txt` de `www.alicante.es`: `Crawl-delay: 10`). Cinco
recursos, cinco respuestas **200**; ninguna 403, 429 ni anti-bot.

| Fichero | URL | Estado | Bytes |
|---|---|---|---|
| `normativa-deportes.html` | `https://www.alicante.es/es/normativa/deportes` | 200 | 18 634 |
| `ficha-ordenanza.html` | `https://www.alicante.es/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales` | 200 | 20 219 |
| `ficha-reglamento.html` | `https://www.alicante.es/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante` | 200 | 19 451 |
| `ordenanza-precios.pdf` | `…/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf` | 200 | 104 568 |
| `reglamento-uso.pdf` | `…/documentos/202201/reglamento-instal-deport-municip.pdf` | 200 | 359 147 |

- **Ordenanza**: «Ordenanza reguladora del precio público por utilización de
  instalaciones deportivas municipales», aprobada por el Pleno de 29-10-2015
  (definitiva 28-01-2016), **BOP nº 243, de 21 de diciembre de 2015**. Con capa
  de texto: artículos 1º–7º, bonificaciones A.1 (50 % a empadronados menores de
  26, mayores de 63, discapacidad ≥ 33 %, familias numerosas…) y cuadro de
  tarifas B) por bloques romanos.
- **Reglamento**: «Reglamento de uso de las instalaciones deportivas
  municipales», aprobado por el Pleno de 25-11-2021, **BOP nº 244, de 24 de
  diciembre de 2021** (confirma la cita de ARRANQUE §2). Con capa de texto:
  artículos (27 sobre reservas y anulación, 19 sobre pérdida de condición…).
- Los HTML llevan teléfonos y correos institucionales, anonimizados con los
  tokens de `scripts/scan_pii.sh`. Los PDF son binarios y el escáner los salta
  por extensión; la salida no sirve sus datos de contacto.
