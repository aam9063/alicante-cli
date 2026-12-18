# Review SPIKE-12

Trabajo de campo sobre la fuente de farmacias de guardia (`EXT-FARMA`), que
faltaba para poder escribir FARMA-01.

## Alcance

`docs/spikes/SPIKE-12-farmacias.md` y las capturas de `testdata/farmacias/`:
catálogo de localidades, Alicante el 11 y el 12 de diciembre de 2026, y
Torrevieja el 11. No se tocó ni una línea de `internal/`.

## Verificación ejecutada

- `bash scripts/scan_pii.sh` → OK: son oficinas de farmacia (nombre y
  dirección publicados para este servicio), sin teléfonos ni correos en las
  capturas.
- Siete peticiones en total con `User-Agent` propio, una a la vez y 10 s de
  pausa; cero 403/429. El `robots.txt` del colegio solo prohíbe `/wp-admin/`.
- Contraste de las capturas: 10 farmacias en Alicante cada día y **distintas**
  entre los dos días; 6 en Torrevieja; 140 localidades en el catálogo.

## Hallazgos

1. **La fuente es un API REST público**, no un PDF ni HTML raspado: dos
   endpoints (`locations` y `pharmacies`) con fecha ISO, localidad y código
   postal opcional. El calendario de la web se pinta desde ahí, así que es la
   misma verdad que ve una persona.
2. **La trampa que hay que fijar con un test:** con la fecha en formato español
   el API responde **200 con lista vacía**, que se lee como «no hay guardia» y
   no lo es.
3. El turno **cambia a las 09:30** y dura 24 h; `state`, `time_in_state` y
   `time_to_next_state` vienen calculados.
4. **Los teléfonos vienen vacíos** en las 26 farmacias capturadas: el modelo
   llevará `null` por farmacia y la salida mostrará el del colegio, como prevé
   la carta para el caso sin dato fresco.
5. Las pedanías del ARRANQUE no son localidades del API: se resuelven por `pc`,
   y eso queda como trabajo de implementación con sus propias capturas.

**Lo que no se pudo leer.** Un domingo y un festivo (solo hay jueves y viernes),
y el aviso legal del COF en su integridad: la fila `EXT-FARMA` sigue
`go condicionado` por eso, y así queda escrito.

## Veredicto

**Aceptada.** La pregunta de SPIKE-12 —cómo publica el COF el turno— queda
respondida con evidencia capturada y un contrato claro para FARMA-01, que deja
de necesitar raspado. Lo que falta (festivo, pedanías, aviso legal) está
declarado y no impide escribir el cliente.

Riesgo: **item 4** de la rúbrica (una fuente nueva sin el aviso legal leído en
su integridad; la firma de `EXT-FARMA` mantiene esa condición).
