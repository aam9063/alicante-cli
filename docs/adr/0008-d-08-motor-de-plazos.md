# D-08 · Motor de plazos: reutilizar el motor de tramites-cli

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El cómputo de plazos de la LPAC con el calendario de días inhábiles de Alicante
ya estaba resuelto en tramites-cli; reescribirlo era riesgo innecesario. La
regla dura de AGENTS.md §5.1 exige que el paquete no importe red, reloj global
ni `os`: puro y verificable.

## Decisión

Extraer `internal/plazos` de tramites-cli a un módulo Go compartido y usarlo
aquí.

## Consecuencias

- El motor vive hoy en este repositorio como `internal/deadline` (`deadline.go`,
  `deadline_test.go`): computa los plazos de la Ley 39/2015 con el calendario de
  días inhábiles de la Sede Electrónica de Alicante como datos (PLZ-01). La
  extracción a un módulo externo compartido no está hecha: `go.mod` no declara
  ningún módulo hermano.
- `internal/deadline` es puro (sin red, sin reloj global, sin `os`); lo comprueba
  `internal/archtest` y lo permite el motor de `internal/archtest/rules.go`
  (construir y parsear fechas sí, leer el reloj no).
- El comando `deadline` (alias `plazo`, grupo AYUNTAMIENTO Y DINERO PÚBLICO) lo
  usa desde `internal/cli` vía `internal/app`; el Feature Map de
  `docs/feature-map.md` documenta su reproducción con capturas.
- La regla del paquete: nunca asumir que agosto es inhábil; si el cómputo pasa
  por agosto, la salida lo dice explícitamente (no hay captura que lo declare
  para Alicante).
