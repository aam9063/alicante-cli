# Review SUBV-01

Revisión de `grants` / `subvenciones` (BDNS) sobre `d39ebb7..HEAD` en
`al/subv-01`.

## Veredicto

**Apto**, con **una salvedad de evidencia que el escritor marcó y yo confirmo**:
en la ventana capturada del API **no apareció ninguna fila del Ayuntamiento de
Alicante** (las dos páginas eran las más recientes de ese día), así que el caso
positivo se prueba con fixtures construidos, no con bytes reales. El criterio en
sí está fijado contra la captura (todas sus filas quedan fuera), y el resto —la
forma, el plazo, los beneficiarios, la cita obligatoria— se probó con datos
reales.

## Verificación ejecutada

- `go test ./internal/source/bdns/ ./internal/app/ ./internal/cli/ -count=1` →
  los tres `ok`.
- `bash scripts/check.sh` con el código de salida **real** → verde;
  `bash scripts/scan_pii.sh` → `OK` (el correo de contacto de la captura del i18n
  se anonimizó antes de versionarla).
- Golden de texto leído entero: órgano con municipio, fecha de recepción,
  presupuesto, plazo, beneficiarios, URL y la cita que el aviso legal exige
  («Origen de los datos: Intervención General de la Administración del Estado»).
- Contra las capturas en loopback: `grants` y `subvenciones` idénticos, `--json`,
  `--open` (excluye lo que no publica plazo y lo cuenta en `meta.notice`),
  `--limit`, y los códigos 5/6/7/2.

## Hallazgos

**Sin bloqueos.**

1. **El criterio de emisor es el par publicado, no el título.** *Hecho
   observado.* `nivel2 == "ALICANTE"` y `nivel3 == "AYUNTAMIENTO DE ALICANTE"`,
   comparación exacta; hay un test con quince variantes que deben quedar fuera
   (otras localidades de la provincia, variantes de caja, Diputación, prefijos) y
   otro que comprueba que **todas** las filas de la captura real quedan fuera.
2. **Nada inventado.** *Hecho observado.* Lo que la fuente no publica no aparece:
   el plazo nulo se queda nulo, `--open` lo excluye y lo cuenta en el aviso en
   vez de suponer una apertura. El presupuesto se sirve con el número que publica
   el detalle, sin redondear ni convertir.
3. **La cita obligatoria está en la salida.** *Hecho observado.* El aviso legal
   del SNPSAP exige citar el origen; la línea de fuente lo hace literalmente en
   cada respuesta.
4. **El `robots.txt` no es un `robots.txt`.** *Hecho observado.* El WAF de
   Hacienda sirve una página de «Autorización Requerida» en esa ruta: no hay
   directivas que respetar y así queda anotado en la fila legal, con la fecha.
   **La firma no se toca.**
5. **Esquema propio, y explicado.** *Hecho observado.* `schemas/grant.json` es el
   marcador de la carta del modelo y no puede llevar el órgano que el criterio
   necesita; se añadió `schemas/bdns_grant.json` con la razón en su comentario y
   sin tocar el del modelo. Es la decisión correcta: cambiar el contrato del
   modelo es otro PR.

## Lo que no se pudo verificar

- **Una fila real del Ayuntamiento en el API.** La ventana autorizada no la traía.
  Queda para SPIKE-08 o para el job nocturno `live`, que es donde se verá con
  bytes reales.
- **La URL del portal de una convocatoria.** Se deriva de la ruta que el propio
  bundle de la SPA declara; no se pidió en vivo porque es un shell.
- Ni un cliente de terceros; todo contra capturas.
