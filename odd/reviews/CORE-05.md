# CORE-05 · review

Los fallos menores del informe del dueño: `--lang`, `schema` sin nombre, la
concordancia de `boletin bop`, el aviso de los perfiles, y la documentación que
prometía cosas que no existen (`ALICANTE_FIXTURES`, un trabajo nocturno, códigos de
salida incompletos).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda y una tanda de correcciones.

## Veredicto

**Aprobado con correcciones, aplicadas.** Sin BLOCKER ni HIGH. Los puntos de S6 se
cumplen; los de comportamiento tienen test.

## Hallazgos

- **JD-A-001 · MEDIUM · corregido.** `docs/ARRANQUE.md` seguía prometiendo un trabajo
  nocturno para las farmacias.
- **JD-A-002 · LOW · corregido.** `docs/cli-spec.md` citaba el mensaje antiguo de
  `schema` sin nombre.
- **JD-A-003 · LOW · corregido.** El código 130 solo lo da el terminal en Linux y macOS;
  la CLI no captura la interrupción. El README lo dice así.
- **JD-A-004 · NIT · corregido.** El ADR 0006 daba por hecho un comando que guarda
  perfiles; hoy el fichero se edita a mano.

## Verificación

- En rojo antes del cambio: `--lang xx`, `--lang va`, `schema` sin nombre y el aviso de
  los perfiles.
- Con el binario: `--lang xx` sale con código 2; `--lang va` avisa por stderr y sale con 0.
