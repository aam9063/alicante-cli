# TRIB-03 · review

`presupuesto` solo sabía leer la página de 2025. Ahora responde en los once
ejercicios que publica el portal (2016-2026).

Lo que no estaba en el informe del dueño:

- 2018 tampoco lleva secciones por organismo ni fecha de aprobación.
- Los PDF de ingresos de 2019 y 2020 son imágenes sin texto, y los de 2021
  imprimen dos líneas de cabecera una encima de otra.
- Los títulos «Resumen capítulos» (2024) y «capitulos» sin tilde (2019, 2022)
  dejaban esos importes fuera sin decirlo.
- 2022 publica dos documentos con el mismo título en la misma sección, que
  salían con el mismo `id`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda y una tanda de correcciones.

## Veredicto

**Aprobado con correcciones, aplicadas.** Sin BLOCKER ni HIGH. Los criterios de
S4 se cumplen y tienen test.

## Hallazgos

- **JD-A-001 · MEDIUM · corregido.** La salida de texto no decía por qué faltaban
  importes. Ahora lo dice, igual que `meta.notice`.
- **JD-A-002 · LOW · corregido.** Una página sin fecha de aprobación que cambiara
  el nivel de sus títulos habría servido documentos sin organismo. Con cualquier
  título en el bloque es `source_changed`.
- **JD-A-003 · LOW · corregido.** La fila de total y el lado del PDF se comprueban
  antes que el ejercicio, así que un PDF ajeno sigue siendo `source_changed`.
- **JD-A-004 · LOW · corregido.** La fecha de aprobación solo se busca antes de
  cualquier mención a la publicación.
- **JD-A-005 · NIT · corregido.** Comentarios desfasados.

## Verificación

- En rojo antes del cambio: las cinco capturas nuevas y las redacciones de
  2016-2021.
- Los once ejercicios, con las páginas y los PDF del 22-12-2026 servidos en local:
  código 0, `id` únicos y, donde hay importes, la suma de capítulos coincide con
  el total publicado (comprobación de la revisión; el comando no calcula nada).
- En vivo: sin `--year`, 2024 y 2023.
- Con `pdftotext` y sin él.

## Pendiente

- La descripción de `organism` y de `id` en `schemas/budget_item.json` va en su
  propio PR, como piden las reglas para los esquemas.
