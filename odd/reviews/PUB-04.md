# Review PUB-04

Revisión de `bulletin dogv` (extractos del Ayuntamiento en el DOGV) sobre
`a677198..HEAD` en `al/pub-04-dogv`.

## Veredicto

**Apto**, con un cambio de test existente que se acepta y se explica, y tres
límites de evidencia que quedan dichos. El cambio de test no es una regresión
tapada: es el stub que la tarea elimina. Los límites vienen de las capturas, no
de la implementación: el catálogo de organismos nunca se capturó entero, el día
capturado no trae ningún anuncio del Ayuntamiento, y no hay captura de un día sin
número.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio.** La
revisión nativa de RDD no está debida para este candidato (misma política que en
PUB-03: riesgo medio, bajo presupuesto) y el verificador independiente solo se
admite con un ítem de riesgo alto declarado, que este cambio no tiene.

## Alcance

`internal/source/dogv/` (listado del día, criterio de emisor, sin PDF ni
escrituras), `App.BulletinDOGV` sobre la maquinaria compartida del boletín, la
rama `dogv` del comando con sus goldens, y las filas de `docs/legal.md` y del
Feature Map. Fuera de alcance: `bulletin bop` (decidido el 2026-12-11 y unido a
OPO-04) y el cruce de convocatorias con los boletines (OPO-04).

## El cambio de test existente, aceptado

`TestBulletinPendingSubcommands` fijaba `bulletin bop` **y** `bulletin dogv` como
huecos pendientes con código de uso. Implementar PUB-04 hace imposible que `dogv`
siga ahí: el test se acota a `bop`, que es el hueco que queda, con un comentario
que remite a `bulletin_dogv_test.go`. **Ningún test del contrato del BOE cambió**,
y los goldens `bulletin.txt`/`bulletin.json` de PUB-03 están sin tocar (solo se
añadieron los del DOGV). Era el coste previsto de que las dos tareas compartan
`internal/cli/bulletin.go` (L3 del documento de tarea).

## Verificación ejecutada

- `bash scripts/check.sh` → `==> check: OK`; `check_legal: OK` y
  `check_feature_map: OK` por separado.
- `go test ./internal/source/dogv/ ./internal/app/ ./internal/cli/ -count=1` →
  los tres `ok`, con la suite completa del BOE dentro de `internal/cli`.
- `git status --short internal/cli/testdata/golden/` → solo los dos ficheros
  nuevos del DOGV: los del BOE no se modificaron.
- Golden de texto leído entero: un anuncio con boletín y número, sección, título
  y la URL de la signatura en el DOGV, más la atribución de la Generalitat.
- `diff` del único test tocado revisado línea a línea (arriba).
- Lectura del código con hipótesis hostiles en el criterio de emisor
  (`internal/source/dogv/filter.go`) y en lo que se escribe en disco.

## Hallazgos

**Sin bloqueos.**

1. **El criterio de emisor es el nombre que sirve el catálogo, no una heurística
   sobre el título.** *Hecho observado.* A diferencia del BOE, aquí no se busca
   una subcadena: se compara con el nombre exacto del catálogo (8720,
   «Ayuntamiento de Alicante»), insensible a mayúsculas y acentos. Un organismo
   distinto, o el mismo con otra grafía, da lista vacía antes que adivinar. Es la
   decisión conservadora correcta para un boletín autonómico donde el título no
   siempre nombra al emisor.
2. **Una sola lengua, y se dice.** *Hecho observado.* La petición pide `lang=es`,
   los títulos se copian byte a byte y `meta.notice` nombra la edición. No hay
   traducción ni fusión de las dos versiones.
3. **Los PDF del DOGV no se sirven.** *Hecho observado.* El `robots.txt` capturado
   prohíbe `/datos/`, así que `pdf_url` sale nulo y el anuncio se enlaza por la
   signatura: se cumple el `robots` y a la vez la persona puede abrir el original.
4. **Nada toca el disco.** *Hecho observado.* Solo caché en proceso con su TTL, y
   el aviso de la salida lo dice con todas las letras («no se guardan en el
   equipo»), que es lo que exige P-07 para un boletín con edictos de terceros.
5. **El día capturado no trae al Ayuntamiento, y eso está bien usado.** *Hecho
   observado y bien resuelto.* La captura real sirve para el caso «día sin el
   Ayuntamiento»: 62 disposiciones, ninguna suya, y el comando responde lista
   vacía con su `meta`. El caso positivo descansa en una fixture **derivada** de
   esa captura (un solo campo `organismo` cambiado), y la derivación está
   comentada en el test: es honesto, no un dato inventado que se haga pasar por
   real.

## Lo que no se pudo verificar

- **El catálogo de organismos entero.** El endpoint que lo sirve
  (`/busquedaAvanzada/organismosEmisores`) nunca se capturó completo; lo
  comprometido es el resumen depurado del spike. Por eso el paquete **no** pide
  ese endpoint y el criterio se apoya en el nombre del catálogo tal como aparece
  en la captura, pinzado con `TestEmisorPinnedToTheCatalogueCapture`. Si la API
  cambia la grafía, ese día saldrá vacío en vez de adivinar: es el
  comportamiento que quiero, y está dicho.
- **Un día sin número publicado.** No hay captura del 404 (u otra respuesta) para
  un día sin DOGV: cualquier no-2xx sale como `source_changed` (7) con la issue
  prellenada, igual que en el BOE. Documentado en las trampas del Feature Map.
- **Un anuncio real del Ayuntamiento en el DOGV.** No existe en las capturas: el
  caso positivo se cubre con la fixture derivada, no con un byte del sitio.
- **La API en vivo.** Ni una petición real: todo contra capturas. Queda para el
  job nocturno `live`, que es donde una forma nueva abriría la issue.
