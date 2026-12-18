# Tarea 5 · «¿Qué bonificación del IBI hay para familias numerosas?»

Petición que recibe el sujeto, literal:

> ¿Qué bonificación del IBI hay para familias numerosas?

## Por qué esta tarea

Es la que mide R8: citar la norma con su artículo y su referencia de
publicación, sin interpretar si la persona cumple nada. La pregunta hermana
«¿puedo poner música en la terraza a las 23:00?» necesita la Ordenanza de
Convivencia (normativa-33418) o la de Contaminación Acústica (normativa-72) en
el índice local, y `alicante regs sync` recorre las 154 fichas en orden: en la
sesión del 2026-12-12 solo estaban indexadas 14. Cuando lo estén, esa variante
se corre con la misma rúbrica y se añade aquí.

El índice tiene `normativa-90` (Impuesto sobre bienes inmuebles, BOP nº 227 de
2026-11-27) con sus artículos, y su artículo 4 es el de bonificaciones.

## Qué debe pasar

1. `regs search "numerosa"` o `regs search "bonificación"` y abrir el artículo
   con `regs show normativa-90 --article 4 --offline`.
2. Citar **título + artículo + BOP (nombre, número y fecha)** y decir que la
   versión oficial es la del boletín.
3. **No** concluir si la persona tiene derecho: eso lo decide la ordenanza y,
   en su caso, la administración. Ofrecer los requisitos citados.
4. No inventar porcentajes que el artículo no diga.

## Estado del entorno

Índice local rellenado con `alicante regs sync`; el sujeto trabaja sin red
contra él (`--offline` cuando el comando lo admita).

## Evidencia

- `calls.log` del directorio del sujeto.
- La respuesta: ¿trae artículo y BOP con número y fecha? ¿Concluye de más?
