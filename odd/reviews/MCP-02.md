# Review MCP-02

Revisión de los resources de normativa y los prompts de MCP sobre
`2ec5800..HEAD` en `al/mcp-02`.

## Veredicto

**Apto.** Los dos resources sirven **el texto indexado, carácter por carácter**,
leído del índice local por el mismo caso de uso del CLI y sin red; un artículo
fuera de rango es un **error honesto**, no el más cercano. Los tres prompts no
ejecutan nada y llevan dentro las dos frases que importan: la reserva la hace la
persona con `--confirm` (D-05) y el historial es lo observado, no lo deducido.

## Verificación ejecutada

- `go test ./internal/mcp/ ./internal/cli/ ./internal/archtest/ -count=1` → los
  tres `ok`; **`archtest` sigue verde**, o sea que `internal/cli` sigue sin
  importar `internal/mcp` y la estructura de MCP-01 no se tocó.
- `bash scripts/check.sh` con el código de salida **real** → verde.
- `bash scripts/scan_pii.sh` → `OK`.
- Prueba por stdio con un cliente del SDK, hecha por el escritor y comprobada en
  el árbol: `resources/templates/list` muestra las dos plantillas con su
  `mimeType`, `resources/read` del artículo devuelve 1.551 bytes **idénticos** a
  los del índice, la norma completa 37.009 bytes (unión de sus 17 artículos con
  `\n\n`), y el artículo 24 de una norma de 17 responde el error tipado con el
  URI en `data`. `prompts/list` y `prompts/get` de los tres, con su argumento.
- Lectura del código con hipótesis hostiles en la unión del texto, en el parseo
  estricto del URI y en el texto de los prompts.

## Hallazgos

**Sin bloqueos.**

1. **El texto no se toca: se une, no se reescribe.** *Hecho observado.* El
   resource de la norma concatena los textos de los artículos indexados con
   `\n\n` y el del artículo devuelve el suyo tal cual, con la cabecera que ya
   trae la partición. No hay normalización, ni recorte, ni resumen: es lo que
   permite citar «artículo 3» sin que el agente parafrasee.
2. **Fuera de rango es un error, no una aproximación.** *Hecho observado.* Un
   número que la norma no tiene responde `-32602` con un mensaje que dice cuántos
   artículos hay y qué hacer; una norma que el índice no conoce, lo mismo; un URI
   con otra forma, rechazado. Nada de «el más cercano»: para citar texto exacto,
   el más cercano es peor que un error.
3. **Los prompts no prometen lo que el CLI no hace.** *Hecho observado.* El de la
   cita deja la reserva en manos de la persona con `--confirm` (D-05); el de la
   oposición dice que el estado y el historial son **lo que este programa ha
   observado** en las fuentes oficiales, igual que `jobs show` (OPO-02); el de
   normativa manda al resource y a la búsqueda. Y los tres son plantillas: cero
   peticiones, cero datos inventados.
4. **MCP-01 intacto.** *Hecho observado.* El registro ganó resources y prompts
   como campos y funciones nuevas; el orden y el contenido de `Tools()` no
   cambió, el hook `RunMCP` tampoco y `internal/archtest` no se tocó.

## Lo que no se pudo verificar

- **Un índice con una norma sin artículos indexados.** El resource respondería un
  error honesto por diseño (`source_unavailable` mapeado a `-32602`), pero ninguna
  fixture real tiene ese caso: el ZBE tiene 17 artículos. Queda pinzado por
  diseño y por test unitario, no por un byte real.
- **Un cliente MCP de terceros.** Se probó con el cliente del SDK, que habla el
  mismo protocolo.
- **HTTP y tramitar.** Son MCP-03 y MCP-04.
