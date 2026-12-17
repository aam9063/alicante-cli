# D-19 · Solicitar recogida de enseres o avisar de incidencias: no, handoff

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

La recogida de enseres y las incidencias de la vía pública son escrituras en
canales de la concesionaria o del SAIC, no en webs del Ayuntamiento. AGENTS.md
§5.1 fija la regla dura: solicitudes a concesionarias (enseres, incidencias,
alertas de agua) solo como handoff; ningún paquete hace POST a esos servicios.

## Decisión

No: son escrituras en canales de la concesionaria o del SAIC. Handoff con
enlace, WhatsApp y teléfono.

## Consecuencias

- El comando `report-issue` (alias `aviso`, grupo CIUDAD, en
  `internal/cli/commands.go`) enseña los canales oficiales; el caso de uso está
  en `internal/app/reportissue.go` y la lectura de los canales en
  `internal/source/incidencias/`.
- `recycling` (alias `reciclaje`) cubre ecopuntos, ecoparques y enseres en el
  mismo grupo, también como información y handoff.
- No hay ningún paquete que envíe POST a los servicios de la concesionaria o
  del SAIC (regla impuesta por `internal/archtest`, lista de hosts de solo
  lectura).
- Lo mismo vale para las alertas de agua: la fuente correspondiente va de
  lectura y la solicitud se deja en handoff con los canales oficiales.
