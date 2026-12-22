# OPO-05 · review

`bolsas` vuelve a funcionar con la bolsa en «Listas provisionales». Las tablas de
estados, fases, turnos y accesos de `w3.alicante.es/rrhh` estaban duplicadas en
`internal/source/bolsas` y `internal/source/oposiciones`; ahora hay una sola, en
`internal/model/job_labels.go`.

Dato que no estaba en el informe del dueño: el mismo fallo estaba también en la
ficha («Fase actual»), con tres fases conocidas de ocho. Arreglar solo el listado
no habría bastado, porque `bolsas` toma el estado de la ficha.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda.

## Veredicto

**Aprobado.** Sin BLOCKER, HIGH, MEDIUM ni LOW. Los criterios de S3 se cumplen y
tienen test.

## Hallazgos

- **JD-A-001 · NIT · corregido.** El test de la ficha solo pedía algún documento;
  ahora pide las cinco bases.

## Verificación

- En rojo antes del cambio: cinco estados, cinco fases y seis turnos daban
  `source_changed`, igual que las dos capturas nuevas.
- En vivo (22-12-2026): `alicante bolsas` sale con código 0 y muestra «listas
  provisionales» con sus cinco bases.
- Las listas de admitidos y excluidos no se han descargado ni aparecen entre los
  documentos.
