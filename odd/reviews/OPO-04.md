# Review OPO-04

Revisión del cruce de una convocatoria con edictos, BOP, BOE y DOGV sobre
`40e52aa..HEAD` en `al/opo-04-cross`.

## Veredicto

**Apto**, con un defecto de legibilidad corregido en este PR y tres límites de
evidencia que quedan dichos. El defecto: la línea de «enlaces a boletines» salía
de una sola tirada de 280 caracteres, que en un terminal de 80 es ilegible;
ahora va un boletín por línea. Los límites no son del código: son de las
capturas (dos días aproximados) y del criterio de coincidencia por título, que es
deliberadamente conservador pero no infalible.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio.** La
revisión nativa de RDD no está debida para este candidato (misma política que en
las tareas anteriores: riesgo medio, bajo presupuesto) y el verificador
independiente solo se admite con un ítem de riesgo alto declarado, que este
cambio no tiene.

## Alcance

`App.JobCross` y la clasificación de enlaces de la ficha, el subcomando
`jobs cross` con su modo lote acotado, `schemas/job_cross.json`, cinco goldens y
la fila de `jobs` en el Feature Map. Fuera de alcance: la herramienta MCP
(`job_cross`, llega con MCP-02) y consultar el BOP, que por la decisión del
propietario del 2026-12-11 no se pide nunca.

## Verificación ejecutada

- `bash scripts/check.sh` → `==> check: OK`.
- `go test ./internal/app/ ./internal/cli/ -count=1` → `ok` en los dos, con la
  suite del boletín dentro y **los goldens y tests de `jobs show` sin modificar**
  (`git status` no muestra `jobs-show.*`).
- Contra las capturas en loopback, tres corridas observadas: una convocatoria con
  cuatro enlaces a boletines y ninguna coincidencia; otra con una coincidencia
  real de edicto casada por título; y el lote, con su tope y su aviso.
- Golden de texto leído entero antes y después del arreglo de legibilidad.
- Lectura del código con hipótesis hostiles en la regla de coincidencia
  (`jobCrossMatchCall`), en el clasificador de enlaces (`jobCrossLinks`) y en el
  aviso de degradación.

## Hallazgos

**Sin bloqueos.** Uno confirmado y corregido en este PR.

1. **La línea de enlaces a boletines no cabía en ningún terminal.** *Causa
   confirmada.* Una ficha puede publicar cuatro boletines con su referencia y su
   fecha, y el render los juntaba en una sola línea de 280 caracteres: contra la
   regla de «salida legible por defecto» (UX-04) y contra el propio pie del
   comando, que sí es corto. **Corregido**: un boletín por línea, con su
   referencia y su fecha. *Evidencia*: el golden `jobs-cross.txt` regenerado; el
   resto de la salida no cambia.
2. **La regla de coincidencia es «explicable o silencio», y eso se sostiene.**
   *Hecho observado.* Un anuncio casa **por identificador** cuando su título
   contiene `AÑO/NCONV` como dos términos consecutivos (así «año 2025 … 10
   plazas» no se disfraza de «2025/10»), y **por título** cuando contiene todos
   los términos significativos del título de la convocatoria. El identificador
   manda cuando existe. Un parecido parcial es silencio con nota, y hay test que
   lo pinza (`TestJobCrossPartialTitleSimilarityIsSilence`).
3. **Un límite real del criterio, dicho aquí y no escondido.** *Hecho observado.*
   Un título de una sola palabra («Bombero», «Conserje») casa con cualquier
   anuncio que nombre esa palabra. La salida no lo presenta como certeza: dice
   «casó por título» y nombra los términos que coincidieron, y el identificador
   gana cuando está. Es el precio de no aplicar stemming ni umbrales opacos, y es
   preferible a una coincidencia que la persona no pueda auditar.
4. **Degradar en vez de romper.** *Hecho observado.* Cada fuente del cruce se
   consulta por separado: la que no responde deja `checked: false` con su nota y
   su tipo de error (sin diagnósticos de red en stdout, P-05), el `meta.notice`
   repite qué no se pudo comprobar, y el comando sale `0` si la ficha se pudo
   leer. Solo una ficha ilegible hace fallar el comando.
5. **El BOP no se pide, ni una vez.** *Hecho observado.* Se clasifican y se
   muestran los enlaces que la ficha ya publica, con su referencia y su fecha
   sacadas de la URL o del texto, y `null` cuando no están: nada se inventa. Es
   exactamente lo que el propietario decidió el 2026-12-11.
6. **El lote está acotado de verdad.** *Hecho observado.* Sin `--limit` el lote
   se corta en 5 convocatorias, solo se leen esas fichas, y el aviso lo dice. Hay
   test que lo comprueba contando fichas leídas y que el tablón se pide una sola
   vez por comando.

## Lo que no se pudo verificar

- **Una coincidencia positiva de BOE y de DOGV de punta a punta.** Las capturas
  del BOE son del 2026-10-14 y las del DOGV del 2026-12-10, mientras que las
  fichas capturadas enlazan otros días; el caso positivo está probado a nivel de
  caso de uso con dobles, y el positivo real probado es el del tablón. Es un
  límite de la evidencia, no del código, y queda escrito.
- **La API en vivo de cualquiera de las tres fuentes.** Ni una petición real:
  todo contra capturas, como en el resto de la ola. Queda para el job nocturno
  `live`.
- **El BOP real.** Por decisión del propietario no se consulta; lo único que se
  hace con él es mostrar los enlaces de la ficha.
