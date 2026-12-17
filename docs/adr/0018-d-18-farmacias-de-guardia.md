# D-18 · Farmacias de guardia: sí, con fila legal propia y salvaguardas de frescura; sin go, enlace y teléfono

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

Las farmacias de guardia no las publica el Ayuntamiento sino el Colegio de
Farmacéuticos (EXT-FARMA): una corporación de derecho público con su propio
aviso legal. La fila de `docs/legal.md` (leída en origen el 2026-12-11,
SPIKE-12) concluye: no-go para el API y go para el enlace, porque el aviso legal
del Colegio prohíbe extraer y reutilizar sus contenidos y bases de datos sin
consentimiento.

## Decisión

Sí, por uso diario, con fila legal propia (EXT-FARMA) y salvaguardas de
frescura; si no hay go, enlace y teléfono.

## Consecuencias

- La fila EXT-FARMA de `docs/legal.md` documenta el no-go del API; por eso no se
  ha creado ningún paquete `internal/source/farmacias/` y el CLI no lee ni sirve
  el turno del Colegio.
- `pharmacies` es un handoff (`internal/app/pharmacies.go`, tarea FARMA-01):
  entrega el buscador oficial de guardias (`FarmaciasURL`, la página que el
  propio Colegio publica) y el teléfono del Colegio (`COFPhone`).
- La salvaguarda de frescura sigue en pie para el día en que la fuente sea
  reutilizable (AGENTS.md §5.1): `pharmacies` nunca sirve una caché de otro día
  ni más vieja que el cambio de turno; sin dato fresco, sale con el teléfono del
  COF y `meta.stale: true`, fijado por `internal/app/pharmacies_test.go` con
  reloj controlado.
- Antes de servir turnos hay que leer el aviso legal y las condiciones del
  Colegio y, si hace falta, pedir permiso (`docs/legal.md`, nota de EXT-FARMA);
  el dato lleva siempre fecha de turno y fuente.
