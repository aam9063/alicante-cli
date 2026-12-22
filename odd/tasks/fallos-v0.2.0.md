# Fallos detectados en v0.2.0

Objetivo: corregir los seis fallos del informe `alicante-cli-fallos-v0.2.0.md` (dueño, 2026-12-22), un PR por fallo contra `dev`.
Rama por tarea `al/<id>` desde `dev` (`99780c0`, igualada a `main` el 2026-12-22 con permiso del dueño). Entrega: PR atómicos con merge `--rebase`; sin release, sin tocar `main`.
Pruebas: `go test ./internal/...` por paquete y gate `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?`.

## Specs

- **S1 · `boletin`**, verbatim:
  > Tratar ese 404 documentado como «día sin sumario»: cero anuncios, seguir con el siguiente día y decirlo en `meta.notice`. Conviene distinguirlo por el cuerpo de la respuesta, para que un 404 por cambio de ruta siga siendo `source_changed`.
  - Un rango con un domingo termina con código 0 y conserva los anuncios de los demás días.
  - `meta.notice` dice qué días no tienen sumario.
  - Sin fechas y en un día sin BOE, responde lista vacía y código 0.
  - Un 404 con otra forma sigue dando código 7.
- **S2 · `noticias`**, verbatim:
  > Acotar el análisis al contenedor `view-id-Noticias` antes de llamar a `splitRows`. Hay que cerrar bien el final del bloque, porque detrás vienen otras vistas con filas parecidas. No conviene saltarse sin más las filas sin título: ocultaría un cambio real de la fuente.
  - `alicante noticias` termina con código 0 contra el portal real.
  - No se cuelan entradas de «contenidos más vistos» ni del bloque final.
  - Hay una captura nueva con la página completa, incluidos el menú y los bloques laterales.
  - Si falta `view-id-Noticias`, el resultado sigue siendo `source_changed`.
- **S3 · `bolsas`**, verbatim:
  > Reutilizar un único mapa de estados para las dos fuentes. Conserva la grafía de la fuente, «Fecha primer exámen».
  > `shiftTokens` tiene el mismo riesgo: en bolsas solo conoce «Libre», mientras que oposiciones documenta siete turnos.
  - `alicante bolsas` lista la bolsa con el estado `listas_provisionales`.
  - Los ocho estados tienen test en bolsas.
  - Un estado que no está en el vocabulario sigue dando código 7.
- **S4 · `presupuesto`**, verbatim:
  > - Hacer opcional la fecha de aprobación: `null` y una nota en `meta.notice` cuando no se pueda leer. `parseIntro` ya hace esto con la fecha del BOP.
  > - Añadir la redacción de 2024.
  > - No servir la aprobación inicial de 2026 como si fuera la definitiva.
  > - Para 2023, admitir un bloque sin secciones por organismo y no inventar el organismo.
  - Sin `--year`, el comando devuelve los documentos de 2026 con código 0.
  - 2024 devuelve sus documentos con las dos fechas.
  - 2023 devuelve su documento y explica la prórroga.
  - 2025 no cambia.
  - Hay una captura de cada redacción en `testdata/transparencia/`.
- **S5 · `cita dias`**, verbatim:
  > Detectar que `--from` queda fuera del horizonte y decir cuál es el último día consultable. Puede ser un error de uso, como ya se hace con un `--from` anterior a mañana, o una lista vacía con un aviso correcto y una `retrieved_at` real.
  - Ninguna respuesta lleva `retrieved_at` en el año 1.
  - El mensaje nombra el último día consultable.
- **S6 · menores**: `--lang va` no traduce y `--lang xx` no da error; `ALICANTE_FIXTURES=1` no hace nada; `alicante profile rm` no existe; `alicante schema` no lista los nombres; códigos de salida del README; «los referencias» en `boletin bop`. Enfoque presentado al dueño: rechazar `--lang` desconocido y avisar de que `va` aún no traduce; quitar `ALICANTE_FIXTURES` de la documentación; corregir los textos de `profile rm`. Además, quitar el «vigía nocturno» programado de la documentación.

Riesgo: S1, S2, S3, S5 ninguno; S4 cambia lo que otros consumen solo donde hoy hay error; S6 toca un flag común (`--lang` con valor desconocido pasa a código 2).

## Tasks

- [ ] T1 · PUB-07 · S1 · en línea · `al/pub-07`
- [ ] T2 · SEDE-05 · S2 · en línea · `al/sede-05`
- [ ] T3 · OPO-05 · S3 · en línea · `al/opo-05`
- [ ] T4 · TRIB-03 · S4 · en línea · `al/trib-03`
- [ ] T5 · CITA-04 · S5 · en línea · `al/cita-04`
- [ ] T6 · CORE-05 · S6 · en línea · `al/core-05`

## Log

L1 (dueño, 2026-12-22, verbatim): «QUÉ HAY QUE ARREGLAR: el dueño dice que "hay que arreglar cosas" — pídele la lista concreta antes de asumir.» […] «Te paso los fallos por aquí: "C:\Users\alber\Downloads\alicante-cli-fallos-v0.2.0.md"». Tras presentarle el plan y preguntar por `dev`: «ok, avanza».

L2 (2026-12-22): los seis fallos se reproducen con el binario de `99780c0`. El BOE usa dos cuerpos de 404: «La información solicitada no existe» (día sin sumario) y «No se ha localizado la operación requerida.» (ruta inexistente). El 404 llega en XML aunque se pida JSON.
