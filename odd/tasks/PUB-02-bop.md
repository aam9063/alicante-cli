# PUB-02 · `bulletin bop`: las referencias al BOP que publica el Ayuntamiento

Rama: `al/pub-02-bop` · Ola 4 (publicaciones), cierre de la tarea reencuadrada

## Specs

**S1.** ARRANQUE §15, Ola 4, verbatim: «| PUB-02 | `bulletin bop` |». La fila del índice es `bulletin` (alias `boletin`), con las ramas `bop`, `boe` y `dogv`.

**S2.** La decisión del propietario del 2026-12-11, recogida en `odd/reviews/PUB-02.md` verbatim: «autorizar peticiones puntuales a URLs conocidas del BOP». Es decir: **no** se pide el listado del BOP, no se rastrea `www.dip-alicante.es` (su `robots.txt` prohíbe `/bop2/`, `/bop/`, `/BOP/`, `/BOP2/`, `/pdf/`, `/pdftotal/` y `/cgi-bin/`, y `/bop2/` responde 403 sin identificación), y no se descarga el PDF.

**S3.** Lo que sí se lee: **lo que el propio Ayuntamiento enlaza**. Cada norma del índice local lleva su referencia de publicación (nombre del boletín, número y fecha), que `regs sync` parsea del PDF del Ayuntamiento. De ahí salen las filas del BOP, con el número y la fecha que la propia norma publica.

**S4.** El filtro por emisor se cumple por construcción: todo lo que hay en el índice es del Ayuntamiento y sus organismos. No hay que adivinar emisor.

**S5.** Fuente de los datos, en este orden: el **índice local** cuando está disponible (cubre `--offline` y no gasta peticiones, P-06); si no hay índice, la lista de normativa del portal, que solo trae la referencia del BOP cuando la ficha la publica. El aviso (`meta.notice`) dice de dónde salió y, si el índice está vacío de referencias, propone `alicante regs sync`.

**S6.** Nada inventado: una norma sin fecha o sin número de BOP no entra. El orden es por fecha del boletín, de la más reciente a la más antigua.

**S7.** AGENTS.md §5.1: «Cada fuente vive en un solo paquete» (aquí no hay paquete nuevo: se lee el índice y, si hace falta, la fuente de normativa que ya existe); «La salida de cada comando valida contra su JSON Schema» (`schemas/bulletin_entry.json`, que ya tiene el valor BOP); goldens de texto y de JSON; «stdout solo lleva el resultado».

**S8.** Informe de review en `odd/reviews/PUB-02-code.md` con `## Veredicto` y `## Hallazgos` (el `PUB-02.md` que ya existe es el corte de decisión, no el de código).

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S5 | Listado del índice (`ListRegulations`) y su uso en el caso de uso | `internal/store/`, `internal/app/` |
| T2 | S2, S4, S6 | `App.BulletinBOP` con el orden, el filtro y el aviso honesto | `internal/app/` |
| T3 | S1, S7 | Rama `bop` en el comando y goldens | `internal/cli/` |
| T4 | S7, S8 | Esquema validado, Feature Map, verificación y review | `schemas/`, `docs/`, `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «vale vale. no, quiero que esté todo bien armado y completo. o todo o nada.»
- **L2** (estado al abrir la tarea, `dev` = 9a2a65f): el corte de decisión de PUB-02 está en `odd/reviews/PUB-02.md`, con la instrucción del propietario; el código nunca se escribió y `bulletin bop` respondía «todavía sin implementar».
- **L3** (por qué ahora): sin listado en origen, la única forma honesta de servir el BOP es la que el propietario autorizó —las referencias que el Ayuntamiento publica— y el índice local ya las tiene tras `regs sync`.
