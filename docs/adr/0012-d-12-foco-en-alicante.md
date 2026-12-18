# D-12 · No ampliar a otros municipios: el foco es Alicante

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

La ventaja del proyecto frente a agregadores más generales es la profundidad en
una sola administración: catálogos, sedes, ordenanzas, calendarios y trámites de
Alicante. Generalizar diluiría esa ventaja y multiplicaría las filas legales por
municipio.

## Decisión

No. El foco en Alicante es la ventaja frente a alc-connect.

## Consecuencias

- Los paquetes de `internal/source/*` (cita, sede, edictos, normativa,
  oposiciones, pleno, placsp, bdns, dogv, tributos, zbe, playas, movilidad,
  deportes/dep-web, …) corresponden todos a fuentes de la Administración de
  Alicante o de organismos que publica para ella; no hay paquetes de otros
  municipios.
- Cada fuente nueva entra por su fila firmada en `docs/legal.md` y su sección en
  `docs/sources.md`, así que el foco limita el número de filas que el
  responsable tiene que mantener.
- El nombre del binario y del repo (D-02) y el glosario del proyecto hablan de
  Alicante; un cambio de foco sería una decisión nueva, no una ampliación de
  esta.
