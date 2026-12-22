# SEDE-05 · review

`noticias` vuelve a funcionar contra el portal real. El parser lee filas y
paginador solo dentro de la vista `view-id-Noticias` (cierre calculado por
equilibrio de `div`), y `meta.notice` dice de qué día es la noticia más antigua.

Dato que no estaba en el informe del dueño: el único paginador de la página (118
páginas) es de «Por temas». Con `?page=1` el listado devuelve las mismas 91
noticias, así que acotar solo las filas habría dado noticias repetidas con
`--limit` alto.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda y una tanda de correcciones.

## Veredicto

**Aprobado con correcciones, aplicadas.** Sin BLOCKER ni HIGH. Los cuatro
criterios de S2 se cumplen y tienen test; el código 0 contra el portal real se
comprobó en vivo.

## Hallazgos

- **JD-A-001 · MEDIUM · corregido.** La captura de la página completa traía
  nombres de particulares en titulares, entradillas, enlaces y textos de imagen.
  Van sustituidos por texto neutro en todas las filas menos la primera noticia,
  que no nombra a nadie. El commit con los nombres no llegó a subirse.
- **JD-A-002 · LOW · corregido.** Los `div` de comentarios y scripts contaban al
  buscar el cierre. Ahora se ignoran, la última fila tiene que llevar
  `views-row-last` y otra vista anidada es `source_changed`
  (`TestParseNewsIgnoresTheDivsOfComments`, `TestParseNewsStopsWhenTheViewChanges`).
- **JD-A-003 · LOW · corregido.** `docs/feature-map.md` hablaba del número de
  páginas leídas en la pantalla TUI.
- **JD-A-004 · NIT · corregido.** El aviso dice «la noticia más antigua».
- **JD-A-005 · NIT · corregido.** Comentario de las 32 filas por página.

## Verificación

- En rojo antes del cambio: los tests del listado, del paginador y de la vista
  que falta o no se cierra.
- En vivo (22-12-2026): `alicante noticias --json` y `--limit 200` salen con
  código 0, 91 noticias y ninguna repetida.
- `agenda` no tiene el mismo problema: busca dentro de sus tres bloques e ignora
  las filas que no son eventos.
