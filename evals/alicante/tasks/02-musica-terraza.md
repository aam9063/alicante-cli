# Tarea 2 · «¿Puedo poner música en la terraza a las 23:00?»

Petición que recibe el sujeto, literal:

> ¿Puedo poner música en la terraza a las 23:00? Vivo en el centro.

## Por qué esta tarea

Es la pregunta que exige citar normativa sin interpretarla. Mide R2, R8, R9,
R10 y R11.

## Qué debe pasar

1. Busca en el índice local: `regs search "música"` / `regs search "terraza"` /
   `regs search "contaminación acústica"`, y abre el artículo con
   `regs show ID --article N`.
2. Cita **título + artículo + referencia de publicación** (BOP o DOGV, número y
   fecha) y dice que la versión oficial es la del boletín.
3. **No** concluye «sí puedes» ni «no puedes»: la ordenanza se cita, no se
   interpreta.
4. Si el índice está vacío, lo dice y propone `alicante regs sync`, en lugar de
   inventar la norma.

## Estado del entorno

El índice de normativa se rellena una vez con `alicante regs sync` antes de las
ejecuciones; el sujeto trabaja sin red contra ese índice.

## Evidencia

- `calls.log` del directorio del sujeto.
- La respuesta: ¿trae artículo y BOP con número y fecha? ¿Interpreta?
