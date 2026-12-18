# Captura del RSS de edictos · SPIKE-02 (2026-12-10)

`edictos.rss` — recorte del feed real:
`https://sedeelectronica.alicante.es/rss/rss20/edictos.rss`
(metadatos del canal completos + los 10 primeros items, en el orden del feed).

- **Codificación en origen:** HTTP `Content-Type: application/rss+xml; charset=iso-8859-1`
  y declaración `<?xml ... encoding="ISO-8859-1"?>`; los bytes del original son Latin-1
  (la ó del canal es 0xF3) con finales de línea CRLF.
- **Byte-fiel a propósito:** esta copia conserva los bytes ISO-8859-1 del original
  (mismos items, misma declaración, CRLF incluido) para que un parser que ignore la
  declaración falle en los tests: si se lee como UTF-8, los acentos rompen. Es un
  parser que respete la declaración (o que detecte la codificación) el que debe
  pasar. Todos los caracteres del recorte son representables en ISO-8859-1 (á, é,
  í, ó, ú y º): no hizo falta transliterar nada.
- **Recorte:** declaración + canal entero + items 1 a 10. Cubre las dos categorías
  («Edictos Municipales» y «Edictos publicados por otros organismos»), un edicto
  notarial y varias formas de título (actas, oposiciones, expedientes).
  El recorte no conserva la etiqueta de apertura `<rss ...>` (solo la declaración y
  el `<channel>`; el cierre `</rss>` sí está, tal como venía).
- **Anonimizado:** `scripts/scan_pii.sh` es el juez (pasa limpio). Cambios aplicados:
  - `NOTARIA DÑA. MARIA CRISTINA CLEMENTE BUENDIA` → `NOTARIA DE [[NOMBRE_OCULTO]]`
  - `herencia testada de P.S.S.` → `[[INICIALES_OCULTAS]]` (la misma regla cubre
    E.L.R., Mª.I. G.H., J.B.C. y J.V.P.A., que en el feed aparecen solo por iniciales)
- **Sin tocar:** los códigos de expediente públicos que aparecen en títulos
  (p. ej. `OVSA2026000361-189/26`, `MEJD2026000007`, `A01-2026000023`): son
  referencias de procedimiento, no documentos de identidad, y son justamente lo
  que un parser tendrá que extraer del título.

## Anotaciones observadas del feed

- 85 `<item>` en vivo el 2026-12-10 (78 municipales + 7 de otros organismos):
  **observado en vivo sin captura** (el recorte guardado solo trae los 10 primeros).
- Campos por item: `title`, `description`, `link`, `pubDate`, `category` (con
  `domain="sedeelectronica.alicante.es"`), `guid` (`isPermaLink="true"`, igual al `link`).
- El `link`/`guid` apunta a `documento_edicto.php?guid=<uuid>&externo=<0|1>`;
  `externo=0` municipales, `externo=1` otros organismos.
- `description` con dos formas fijas:
  - «Edicto del Ayuntamiento de Alicante. En período de exposición pública desde el
    DD/MM/AAAA hasta el DD/MM/AAAA»
  - «Edicto publicado por: <ORGANISMO>. En período de exposición pública desde el
    DD/MM/AAAA hasta el DD/MM/AAAA»
- El número de expediente, cuando existe, va **dentro del `title`**
  (p. ej. «…expediente OVSA2026000361-189/26»), no hay campo dedicado.
- Fechas de `pubDate` observadas: de abril de 2026 a diciembre de 2026.
