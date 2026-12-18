# D-21 · Reservar pistas e inscribir en cursos: solo con `tramitar` y el navegador

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

Las reservas de pistas, abonos e inscripciones se hacen en la cuenta de la
persona en la plataforma de gestión deportiva: entra, identifica y paga. No hay
API pública que lo automatice, y automatizarlo sin la persona rompería la
salvaguarda de confirmación.

## Decisión

Solo con `tramitar` y el navegador: la persona entra en su cuenta y paga; la CLI
rellena y pulsa «reservar» o «inscribir» con `--confirm`. Sin API pública no se
automatiza más.

## Consecuencias

- El único camino de escritura autorizado para deportes es el modo tramitar
  (D-07): `procedures do` (D-17) con `internal/tramitar` + `internal/browser`,
  con `--confirm` tras el «sí» de la persona; cualquier otra automatización
  queda descartada mientras no exista API pública.
- Hoy `sports book` (alias `reservar`, `internal/cli/sports.go`) sirve las
  páginas de reservas de la plataforma como handoff a la persona registrada; la
  parte de navegador que la decisión reserva para reservar/inscribir está en el
  mecanismo de `procedures do` (`internal/cli/do.go`).
- Las vigilancias deportivas de `internal/watch` (kinds `sports-window`,
  `sports-course`, `sports-grant`, `sports-school`, `track`) son de lectura:
  ninguna vigilancia de deportes preinscribe, matricula ni reserva (AGENTS.md
  §5.1).
- El pago siempre lo hace la persona en su cuenta; el programa nunca introduce
  datos de pago ni pulsa un botón de firma (ARRANQUE §5.5).
