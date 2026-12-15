# Captura · la pista de atletismo Joaquín Villar (DEP-09)

Lectura en origen del **2026-12-15**, anónima, una petición por recurso y 10 s
entre peticiones (`robots.txt` de `www.alicante.es`: `Crawl-delay: 10`). Tres
recursos, tres respuestas **200**; ninguna 403, 429 ni anti-bot. Sin bucle y sin
reintentos. Tamaño medido con `curl -w '%{http_code} %{size_download}'`.

| Fichero | URL | Estado | Bytes |
|---|---|---|---|
| `ficha-estadio.html` | `https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar` | 200 | 25 320 |
| `protocolo-uso.pdf` | `https://www.alicante.es/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf` | 200 | 366 574 |
| `pista-contenidos.html` | `https://www.alicante.es/es/contenidos/pista-atletismo` | 200 | 20 715 |

- **Ficha** (`node-type-equipamientos`, `og:updated_time` 2026-07-04): el horario
  general con su periodo (1-oct → 15-jun) y el aviso de reajuste desde el
  13-7-2026, la ubicación desglosada y el enlace al protocolo.
- **Protocolo** (`application/pdf`, **7 páginas, con capa de texto**, «a partir del
  1 de abril de 2026»): usos y usuarios, registro con 10 puntos presenciales,
  tarifa de entrada 2,35 €, abonos de 5/10/20/30 usos (9,60 / 18,15 / 33,40 /
  48,65 €) con caducidad de 9 meses, bonificaciones del 50 % y del 100 % con sus
  condiciones, y las normas de pista y de gimnasio.
- **Contenidos** (`node-type-contenidos`, `og:updated_time` 2025-05-20): página
  corta que apunta a la ficha, al reglamento, a la ordenanza y al alta de usuario.

Notas de la captura:

- Teléfonos y correos institucionales van anonimizados con los tokens de
  `scripts/scan_pii.sh` (`[[TELEFONO_OCULTO]]`, `[[CORREO_OCULTO]]`). El PDF es
  binario y el escáner lo salta por extensión.
- sha256 (prefijo): `ficha-estadio.html` `f3f290a89d58ee52…`,
  `pista-contenidos.html` `6c3930d3dbab5364…`, `protocolo-uso.pdf`
  `9ac6bff4abefc31a…`.
- La URL de la noticia de horarios de las piscinas y los PDF de la concejalía
  cambian de sufijo entre temporadas (`documentos/<YYYYMM>/…_<n>.pdf`): la
  vigilancia sigue estas páginas, nunca una URL de PDF.
