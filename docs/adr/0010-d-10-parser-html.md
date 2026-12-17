# D-10 · Parser HTML: `x/net/html` + helpers, `goquery` solo si SPIKE-02 lo justifica

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

Las fuentes devuelven XML (RSS de edictos y publicaciones), JSON y HTML. La
regla dura de AGENTS.md §5.1 encierra el HTML, RSS, JSON y PDF de cada fuente en
su único paquete `internal/source/<fuente>/`, así que el parser se elige por
paquete y no en global. `docs/spikes/SPIKE-02-sede.md` es la prueba de campo de
la sede.

## Decisión

`x/net/html` + helpers; `goquery` si SPIKE-02 lo justifica.

## Consecuencias

- Hoy el árbol no declara ni `golang.org/x/net` ni `goquery` en `go.mod`: los
  feeds XML se parten con `encoding/xml` y los fragmentos concretos con helpers
  propios dentro de cada paquete de fuente (por ejemplo
  `internal/source/edictos/parse.go`, que parsea el RSS con `encoding/xml` y
  `regexp`).
- Cuando un tramo necesite DOM de HTML completo, la vía elegida es
  `golang.org/x/net/html` + helpers del propio paquete de la fuente; `goquery`
  entra solo si un spike lo justifica y lo documenta en `docs/spikes/`.
- Cada parser va con sus tests contra `testdata/<fuente>/` (capturas reales
  recortadas y anonimizadas) y sus benchmarks donde pesa (`make bench` para los
  parsers de normativa y RSS de PLACSP).
