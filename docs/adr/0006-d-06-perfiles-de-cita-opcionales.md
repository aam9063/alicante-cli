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
  cifrado y se borra eliminando el fichero o la entrada del perfil.
- Ningún comando guarda perfiles todavía: `profiles.toml` se edita a mano. El que
  los guarde tiene que imprimir el aviso `ProfilesNotice` verbatim
  (definido en `internal/config/config.go`): «Los perfiles no van cifrados: se
  guardan en profiles.toml con permisos 0600 y se borran eliminando ese fichero o
  la entrada del perfil.»
- `appointments` usa el perfil con el flag `--profile`
  (`internal/cli/appointments.go`).
- No hay subcomando para borrar perfiles; el aviso citaba uno que no existía y se
  corrigió en CORE-05.
- Los perfiles nunca van a `testdata/` ni a los logs (AGENTS.md §5.1: nada de
  datos personales versionados).
