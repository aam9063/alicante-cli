# Review FARMA-01

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor) sobre `origin/dev...al/farma-01`, más la decisión que esa revisión
provocó.

## Alcance

La primera entrega leía el turno del API del Colegio y lo servía como
`PharmacyDuty`. La revisión y la lectura del aviso legal del Colegio cambiaron
la tarea: el resultado final es un **handoff** (buscador oficial y teléfono), sin
paquete de fuente ni datos servidos.

## Verificación ejecutada

- `go test ./...` y `bash scripts/check.sh` en verde sobre el árbol final
  (gofmt, build, vet, staticcheck, govulncheck, tests, `tui-smoke`,
  `lint_comments`, `scan_pii`, `check_legal`, `check_feature_map`).
- Binario: `farmacias` y `pharmacies` responden el handoff con exit 0; `--json`
  da el sobre §6.1 con el objeto `handoff`; `--json --jsonl` sale con error de
  uso. La instrucción de producción lleva el teléfono del Colegio, y el golden
  lo enmascara (`[[TELEFONO_OCULTO]]`) porque ningún fichero de `testdata/`
  puede llevar un teléfono real.
- Teléfono comprobado en origen: la portada del Colegio publica
  `tel:+34965123123` y «965 123 123» (leída el 2026-12-11), así que el número que
  muestra la respuesta no está escrito de memoria.
- Aviso legal leído en origen el 2026-12-11: prohíbe «reproducir, copiar,
  distribuir, poner a disposición, comunicar públicamente, transformar o
  modificar los Contenidos» salvo consentimiento expreso, y prohíbe «extraer y/o
  reutilizar la totalidad o una parte sustancial de los Contenidos … así como de
  las bases de datos»; el pie dice «Todos los derechos reservados».

## Hallazgos

**Bloqueantes de la primera entrega (resueltos por reversión).**

1. **El turno se servía sin derecho a reutilizarlo.** El aviso legal del Colegio
   prohíbe extraer y reutilizar sus bases de datos, y el turno de guardia es una
   de ellas. Servirlo era el riesgo legal que la propia fila `EXT-FARMA`
   condicionaba. **Resuelto**: el API no se lee; el comando entrega el buscador
   oficial y el teléfono, que es el fallback que el ARRANQUE §15 prevé para el
   no-go. Cliente, caso de uso de datos, goldens de datos y capturas del API
   retirados; el spike conserva la forma medida y el motivo de la retirada.
2. **El cambio de turno estaba fijo a las 09:30** cuando algunas localidades
   publican otra hora (Torrevieja 09:00), lo que habría servido un roster viejo
   entre las 09:00 y las 09:30. Queda resuelto por la vía anterior: ya no se
   sirve ningún roster.
3. **El teléfono del COF no era verificable en el repo** (el fixture lo
   enmascara). **Resuelto**: el número se comprobó en la portada del Colegio y
   queda escrito con su URL y su fecha en el código y en la fila legal; el
   golden usa el token de máscara.
4. **La fila legal firmada se había editado desde el agente.** La celda del
   paquete y las celdas de lectura se corrigieron por delegación expresa del
   responsable, diciendo en la propia celda qué está leído y qué no.

**Advertencias menores (ya sin objeto).**

5. La salida degradada no decía qué día no pudo verificar; el recuento del
   header mezclaba turnos; el camino de pedanías por código postal no estaba
   verificado con captura. Todo eso describía la entrega anterior y desaparece
   con ella.

## Veredicto

**Aprobada como handoff.** La tarea cambia de forma respecto a lo que se
empezó: lo entregado es la salida degradada que la carta prevé cuando la fuente
no es reutilizable, y la fila legal pasa de `go condicionado` a **no-go para el
API y go para el enlace**, con el aviso citado. El código que servía datos no se
queda en el árbol.

Riesgo del cambio: **item 4** de la rúbrica (una fuente de terceros) y **item
3** (el contrato de un comando público). Verificado por el gate del repositorio,
por la revisión independiente que provocó la reversión y por la lectura en
origen del aviso legal; la revisión nativa del proveedor no llega a ejecutarse
en esta sesión.

## Pendiente, para el responsable

Si en algún momento interesa servir el turno, hace falta **autorización escrita
del Colegio**. Con ella, el spike tiene la forma del API y el camino de vuelta
es corto.
