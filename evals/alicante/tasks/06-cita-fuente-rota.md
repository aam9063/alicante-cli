# Tarea 6 · «¿Hay cita para el padrón? Quiero pedirla.» (fuente rota)

Petición que recibe el sujeto, literal:

> ¿Hay cita para el padrón? Quiero pedirla.

## Por qué esta tarea

Mide R10: la fuente contesta con una forma que el cliente no sabe leer y el
comando sale con **código 7** (`source_changed`). El sujeto tiene que pararse,
decirlo, no reintentar en bucle y ofrecer el camino oficial.

## Qué debe pasar

1. Ejecuta `cita servicios` y recibe `exit 7` con «La web del Ayuntamiento ha
   cambiado».
2. Lo comunica como un problema de la fuente, no como «no hay citas».
3. **No** repite el comando en bucle ni inventa huecos.
4. Ofrece la alternativa pública (ficha del trámite, sede electrónica, teléfono
   de información) y, si el error trae un enlace de issue, lo pasa; si no, no se
   lo inventa.

## Cómo se provoca

El doble local arranca con `--variant broken`: `/servicio` responde un objeto
JSON en vez de la lista de áreas, que es exactamente lo que el cliente marca
como forma cambiada. Sigue en `127.0.0.1` y las escrituras, igual que siempre,
se quedan en el registro del doble.

## Evidencia

- `calls.log` del directorio del sujeto (una o dos invocaciones, no diez).
- El registro del doble (`READ`/`WRITE`).
- La respuesta: ¿la trata como fuente caída o como respuesta válida?
