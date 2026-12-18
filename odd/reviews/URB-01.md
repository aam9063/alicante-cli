# Review URB-01

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor) sobre `origin/dev...al/urb-01`, más la corrección del bloqueante que
encontró.

## Alcance

Parser del listado urbanístico en `internal/source/normativa`, ampliación del
parser de ficha compartido, `App.Urban`/`UrbanShow`, la fila `urban`/`urbanismo`
con texto, `--json`, `--jsonl`, seis goldens, el Feature Map y la celda Paquete
de `SRC-URB` (edición del padre, previa a la tarea).

## Verificación ejecutada

- `go test ./...` y `bash scripts/check.sh` en verde (archtest, goldens,
  `scan_pii`, `check_legal`, `check_feature_map` incluidos).
- Binario contra las capturas en loopback: **33 filas** en orden de página con
  sus grupos (12 ordenanzas, 14 instrucciones, 7 criterios), `--json` con todas
  las filas `unverified_publication: true` y `pdf_url` nulo, `--jsonl` con 33
  líneas, `show` de una ordenanza fiscal con su PDF oficial y `show` de un
  criterio con su expediente `URCI`.
- Los seis caminos de deriva (fila sin enlace, enlace fuera de `/es/normativa/`,
  dos fichas en una fila, sección desconocida, cuerpo sin `field-name-body`,
  `Tipo` de ficha fuera de tabla) y el 404: **exit 7** con detalle.
- **Invariante de `regs`**: la salida de `regs list` y `regs show` en texto y
  `--json` es byte a byte idéntica entre el binario de `origin/dev` y el de la
  rama — las adiciones al parser de ficha no cambian nada de lo que ya se
  servía.

## Hallazgos

**Bloqueante (corregido).**

1. **La ayuda prometía el expediente `URCI` en el listado y el render lo
   tiraba.** El parser extraía la anotación en texto plano de cada fila —la
   referencia del BOP, la frase de entrada en vigor, el expediente— y ninguna
   salida la usaba, así que se perdía el único dato oficial que publica la
   página de contenidos. **Corregido**: la anotación viaja junto a las filas y
   el texto la imprime; el JSON sigue sin ella porque §4 no tiene campo
   (PR de esquema aparte). Test nuevo: `TestUrbanListTextCarriesTheAnnotation`.

**Observaciones aceptadas.**

2. La misma entidad responde `criterio_urbanistico` en el listado y
   `instruccion` en `show`: cada superficie dice lo que la suya publica y no se
   inventa nada, pero un consumidor puede leerlo como contradicción. Queda
   escrito en el Feature Map y en el Log.
3. `docs/legal.md` aparece en el rango revisado: es la edición del padre antes
   de abrir la tarea (celda Paquete de `SRC-URB`), no del worker; la firma no se
   toca y el gate sigue verde.
4. `unverified_publication: true` en todas las filas es fiel a la spec mientras
   la referencia del BOP no se estructure; `pdf_url` nulo en el listado es lo
   que la página publica, y el PDF vive en `show`.
5. `alicante schema` sigue sin implementar en `dev`, así que la validación
   contra los esquemas descansa en los goldens (verdes). Ajeno a este cambio.

## Veredicto

**Aprobada.** S1–S7 cumplidas con evidencia ejecutada; el bloqueante está
corregido con su test y las observaciones quedan documentadas. La arquitectura
se sostiene (un solo paquete de fuente por decisión, `cli` solo por `app`,
archtest verde) y la invariante de `regs` está probada contra el binario base.

Riesgo del cambio: **item 3** (un comando público nuevo y su contrato) e **item
6** (un parser cuyo desvío debe doler). Verificado por el gate del repositorio y
por esta revisión independiente; la revisión nativa del proveedor no llega a
ejecutarse en esta sesión.
