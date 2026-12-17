# D-06 · Perfiles para citas: sí, opcionales, 0600, borrables

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

Pedir cita repetidamente reescribe los mismos datos. Guardarlos ahorro trabajo,
pero son datos personales: no pueden ser el estado por defecto ni guardarlos sin
que la persona lo pida.

## Decisión

Sí, opcional, `0600`, borrable.

## Consecuencias

- El almacenamiento vive en `internal/config/config.go`: nada se guarda hasta
  que la persona lo pide (opt-in), el fichero TOML va con permisos `0600`, no va
  cifrado y es borrable con `alicante profile rm`.
- Al guardar un perfil, la CLI imprime el aviso `ProfilesNotice` verbatim
  (definido en `internal/config/config.go`): «Los perfiles no van cifrados: se
  guardan en un fichero TOML con permisos 0600 y se pueden borrar con 'alicante
  profile rm'.»
- `appointments` usa el perfil con el flag `--profile`
  (`internal/cli/appointments.go`).
- Pendiente: el subcomando `alicante profile rm` citado por el aviso aún no está
  registrado en `internal/cli/commands.go`.
- Los perfiles nunca van a `testdata/` ni a los logs (AGENTS.md §5.1: nada de
  datos personales versionados).
