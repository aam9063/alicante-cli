# Review PLZ-01

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor) sobre `origin/dev...al/plz-01-deadline`, más la pequeña ronda de
correcciones aplicada después.

## Alcance

`internal/deadline` (motor puro del cómputo), `App.Deadline` sobre el calendario
de SEDE-02 y la fila `deadline`/`plazo` con sus renders y goldens. Specs S1–S8 de
`odd/tasks/PLZ-01-deadline.md`, que cita literalmente los artículos 30.1 a 30.4
de la Ley 39/2015.

## Verificación ejecutada

- `go build ./...`, `go vet`, `go test ./...` y `bash scripts/check.sh`: verde
  (archtest, goldens, `scan_pii`, `check_legal`, `check_feature_map` incluidos).
- `go test ./internal/deadline/ ./internal/app/ ./internal/cli/ -count=1 -v`:
  324 PASS, 0 FAIL.
- Binario contra la captura del calendario en loopback, con **aritmética hecha a
  mano** por el revisor: 3 hábiles desde el 2 de enero saltando Reyes → 8 de
  enero; 5 días naturales desde el 1 de enero con Reyes el 6 → prórroga al 7;
  2 hábiles desde el 13 de agosto con la Asunción en sábado → 17 de agosto;
  25 de noviembre + 1 mes con la Navidad encima → prórroga al 28 de diciembre;
  31 de enero + 1 mes → 28 de febrero (sábado) → 2 de marzo; 31 de marzo + 1 mes
  → 30 de abril; 31/01/2028 + 1 mes → 29/02/2028 y 29/02/2024 + 12 meses →
  28/02/2025, sin desbordamiento.
- Guardas: fuera del rango publicado → `not_found` (exit 4) nombrando el año y
  el rango; un hueco de años se rechaza; los 11 errores de uso de §5.1/§5.2 con
  exit 2.
- Pureza del paquete comprobada por lectura y por el test de arquitectura.

## Hallazgos

**Sin bloqueos.**

1. **Cita del paso de inicio.** El art. 30.3 rige literalmente los plazos de
   meses y años; la regla del «día siguiente» para los plazos por días llega por
   doctrina, no por los arts. 30.1–30.4. El código cita el 30.3 en todos los
   casos. La regla aplicada es correcta y universal. **Documentado** en el
   Feature Map como interpretación, para que el siguiente lector sepa por qué.
2. **Anclaje de meses y años.** El vencimiento se ancla al número de día de la
   notificación (de fecha a fecha), que es la lectura dominante y la que hace
   coherente la regla del día sin equivalente. La lectura literalista
   desplazaría un día todos los vencimientos por meses. **Documentado** igual.
3. **Un festivo que cae en sábado** aparece en el paso de fin de semana y no en
   el de festivo. El resultado es el mismo; solo cambia la etiqueta. Anotado,
   sin cambio.
4. **El caso de `--offline` del test no llegaba a esa guardia** (la cantidad
   faltaba primero). **Corregido**: el caso lleva cantidad y alcanza el mensaje
   de la caché.
5. **`crossesAugust` recorre fechas de años no publicados** para decidir si
   menciona agosto. No inventa fechas ni consulta el calendario; anotado.

## Veredicto

**Aprobada.** S1–S8 y T1–T5 cumplidas con evidencia ejecutada; la aritmética se
comprobó a mano caso por caso, incluidos el bisiesto y los finales de mes. Las
dos interpretaciones que el revisor pidió sentenciar quedan escritas en el
Feature Map, y el caso de test que no alcanzaba su guardia está corregido.

Riesgo del cambio: **item 1** (un cómputo jurídico: una fecha equivocada es
difícil de detectar y alguien actúa sobre ella). Verificado por el gate del
repositorio, por la aritmética manual del revisor y por la mía con el binario;
la revisión nativa del proveedor no llega a ejecutarse en esta sesión.
