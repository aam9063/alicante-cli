# D-20 · Comprobador de requisitos de vivienda («¿cumplo?»): no

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

Decidir si una persona cumple los requisitos de un programa de vivienda exige
datos socioeconómicos (ingresos, unidad de convivencia, situación personal):
eso es asesoramiento y tratamiento de datos sensibles, no una consulta de datos
publicados.

## Decisión

No: solo lista de requisitos citados. Decidir elegibilidad con datos
socioeconómicos de la persona es asesoramiento y tratamiento de datos sensibles.

## Consecuencias

- `housing` no acepta ni guarda ingresos, unidad de convivencia ni situación de
  la persona, y ninguna salida dice «cumples» o «tienes derecho» (regla dura de
  AGENTS.md §5.1, fijada por `internal/app/housing_test.go` y sus golden files).
- La salida es la lista de requisitos citados con su esquema
  (`schemas/housing_requirement.json`) y los programas con su fuente
  (`schemas/housing_program.json`).
- Los estados de promoción (censo, llamamientos, adjudicaciones) llevan
  `status_date` y al menos una evidencia con URL
  (`schemas/housing_promotion.json`, `schemas/housing_promotion_item.json`):
  el código vive en `internal/app/housing_promotions.go` y
  `internal/app/housing_census.go`.
- Un comprobador de elegibilidad necesitaría una decisión nueva, no una
  ampliación de esta.
