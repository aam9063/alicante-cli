# SPIKE-04 · Oposiciones y bolsas: lista, fichas, documentos y estados

- **Fecha de las capturas:** 10-12-2026.
- **User-Agent de todas las peticiones:** `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- **Cortesía:** una petición a la vez por host, sin reintentos automáticos. La lista completa se recorrió **una sola vez**. Única excepción honesta: `/rrhh/bolsas` respondió 301 por falta de barra final y se repitió una vez con `-L` para resolver la redirección; no hubo ningún otro reintento.
- **Solo lectura:** no se envió ningún formulario, no se entró en ninguna instancia, no se tocó la sede.
- **Capturas:** `testdata/oposiciones/` (recortadas al `<main>`, sin nombres; los teléfonos municipales de contacto y el correo del aviso legal van enmascarados porque `scan_pii.sh` los rechaza por forma).
- **Peticiones totales:** 20, recuento reconciliado con el desglose: 2 robots (`www` 200, `w3` 404), 2 aviso legal (el 404 de sondeo de `/es/aviso-legal` y el 200 final), 1 portada de `w3.alicante.es`, 1 lista de oposiciones, 8 fichas, 1 índice de listas, 1 PDF de prueba de `bases.php`, 1 página de bolsas en `www`, 2 de bolsas en `w3` —la 301 y su destino— y 1 ficha de bolsa. La suma del desglose es 20; cada petición tiene captura en `testdata/oposiciones/` o es un sondeo documentado sin cuerpo que conservar (el 404 de `/es/aviso-legal` y el 301 de `/rrhh/bolsas`).

## 1. Aviso legal y `robots.txt` de los dos hosts

| Host | robots.txt | Aviso legal |
|---|---|---|
| `www.alicante.es` | **200** el 10-12-2026. robots.txt Drupal estándar: `User-agent: *`, `Crawl-delay: 10`, des permite `/admin/`, `/search/`, `/user/`, `/misc/`, `/modules/`, `/profiles/`, `/themes/`, `cron.php`, `update.php`... Nada de empleo temporal bloqueado; la página de bolsas es accesible | «Aviso legal» en `/es/contenidos/aviso-legal` (**200** el 10-12-2026; `/es/aviso-legal` sin `contenidos` es **404**). LSSI 34/2002: titular Ayuntamiento de Alicante (Plaza del Ayuntamiento 1, CIF P-0301400-H), dominios `www.alicante.es`, `www.alacant.es`, `sedeelectronica.alicante.es`. «Todos los derechos están reservados» y «No está permitida la modificación de la Web ni de sus contenidos»; «Pueden ser reproducidos libremente y para fines no lucrativos por cualquier persona perteneciente a una institución de carácter educativo o investigador, siempre y cuando se cite la fuente» |
| `w3.alicante.es` | **No existe**: `GET /robots.txt` devuelve **404** (cuerpo capturado). Sin reglas de rastreo declaradas; aplicamos la cortesía por nuestra cuenta | No publica uno propio: la portada `w3.alicante.es/` enlaza «Aviso legal» a `https://www.alicante.es/es/contenidos/aviso-legal`, el mismo documento del host principal |

Consecuencia operativa: para `www.alicante.es` hay que respetar `Crawl-delay: 10`; para `w3.alicante.es` no hay regla publicada, así que la cortesía la marca el código nuestro (una petición a la vez, pausa entre peticiones).

## 2. Lista completa de convocatorias (SRC-OPO)

- **URL:** `https://w3.alicante.es/rrhh/oposiciones/` (variante de idioma con `?idioma=es` y `?idioma=va`; sin parámetro devuelve la misma lista).
- **Paginación: no hay.** La página entera carga las 126 convocatorias de golpe; ni enlaces de paginación ni parámetro de página observados. La petición completa pesa ~100 KB.
- **Años que existen de verdad:** 2019 (1 entrada), **2020 no existe en la lista**, 2021 (6), 2022 (45), 2023 (8), 2024 (29), 2025 (37). Total **126**. No hay selector de años: todo viene en la misma página. Las cabeceras históricas pueden citar años anteriores sin entrada propia (véase la cabecera «CONVOCATORIA 2017-2019 GENÉRICAS», cuya única entrada es de 2019).
- **Estructura HTML** (captura en `testdata/oposiciones/listado/oposiciones.listado.main.html`):

```html
<main class="container">
  <h2 class="lista_convocatorias">LETRADO ASESOR JCO, OFICIAL TALLERES, AYTE TALL Y OF V.Y OBR</h2>
  <div class="convocatoria container">
    <a class="row no-gutters" href="oposicion.php?anyo=2025&nconv=29&idconv=22">
      <h3 class="col-12"> Ayudante de Talleres </h3>
      <span ...><strong>Grupo:</strong> C2 </span>
      <span ...><strong>Turno:</strong> Libre</span>
      <span ...><strong>Plazas:</strong> 1</span>
      <span ...><strong>Acceso:</strong> Oposición</span>
      <span ...><strong>Estado:</strong> Plazo instancias</span>
    </a>
  </div>
  ...
```

- **Relación entrada ↔ ficha:** cada tarjeta enlaza su ficha con la terna `oposicion.php?anyo=YYYY&nconv=N&idconv=M`. La terna es la clave: `nconv` se reinicia cada año (la `(año, nconv)` es única en toda la lista) pero **`idconv` se reutiliza entre años** (el `idconv=11` sirve a convocatorias de 2019, 2021 y 2025). No se puede construir la URL de ficha solo con `anyo` + `nconv`; hace falta el `idconv` que da la tarjeta. El título de la tarjeta y el de la ficha coinciden; la ficha añade `(Grupo X )` tras el título.
- Las 126 entradas extraídas están en `testdata/oposiciones/listado/oposiciones.listado.entries.json` con cabecera, año, nconv, idconv, título, grupo, turno, plazas, acceso y estado.

## 3. Ficha de convocatoria (`oposicion.php`)

- **URL:** `https://w3.alicante.es/rrhh/oposiciones/oposicion.php?anyo=YYYY&nconv=N&idconv=M` (relativa en la lista; el host es el mismo `w3.alicante.es`). Fichas capturadas de ejemplo: 2025/18+37 (Publicación bases), 2025/29+22 (Plazo instancias), 2025/6+11 (Fin plazo instancias), 2025/10+20 y 2024/37+32 y 2024/35+31 (Listas provisionales/definitivas/primer ejercicio), 2024/3+14 y 2024/4+14 (Calificación oposición / global).
- **Campos de la cabecera de la ficha:**
  - Edictos de publicación con enlace al PDF: `B.O.P. nº 167 (03/09/2026)` (PDF en `www.dip-alicante.es/bop2/pdftotal/...`), `B.O.E. nº255 (14/10/2026)` y `D.O.G.V. nº10487 (05/11/2026)` (PDF en `dogv.gva.es`). Aparecen solo los que tocan a esa convocatoria.
  - `Título (Grupo A2 )` — el grupo con un espacio antes del paréntesis.
  - `Plazas: 2` · `Turno: Promoción Interna` · `Acceso: Concurso-Oposición` · `Año: 2023-2024`.
  - **Ojo con `Año:`**: es el año o los años del OEP de origen de la plaza, **no** el `anyo` de la URL. La ficha `anyo=2025&nconv=18` dice «Año: 2023-2024»; `anyo=2025&nconv=10` dice «Año: 2025» y `anyo=2025&nconv=29` dice «Año: 2023». Las plazas de la tarjeta y las de la ficha coinciden en las cuatro fichas comparadas (2/2, 4/4, 7/7, 4/4).
- **`Fase actual:`** texto largo con el estado (vocabulario real en §4) y, debajo, lo que la fase ofrece: plazos con fechas («desde 07/12/2026 hasta 11/01/2027, ambos inclusive»), enlaces a listas, a la instancia (formularios: **no tocados**) y al tribunal.
- **`Historial del proceso selectivo`:** la secuencia completa de fases en orden, cada una con su etiqueta corta (la misma del `Estado` de la lista) y su material: documentos de bases, edictos, fechas de listas con su BOP, lugar y fecha del primer ejercicio, tribunal, listas de aprobados.

### Documentos que cuelga la ficha

| Tipo | Cómo se sirve | Observado |
|---|---|---|
| Bases (genéricas, específicas, edictos de rectificación) | `bases.php?anyo=&idconv=&nconv=&tipo=g|e&numero=N&idioma=es` | **Devuelve el PDF directamente** (probado una vez: HTTP 200, `application/pdf`, ~167 KB); no hay que seguir HTML intermedio. **Observado en vivo sin captura**: el PDF no se guardó (lo declara el README de `testdata/oposiciones/`), así que el tamaño y el tipo de contenido son observación de sesión, no evidencia versionada |
| Edictos de publicación | PDF externo en `www.dip-alicante.es/bop2/pdftotal/YYYY/MM/DD_NUM/bop.pdf` y en `dogv.gva.es` | Hosts externos al Ayuntamiento (Diputación y Generalitat); fuera de SRC-OPO |
| Listas provisionales / definitivas de admitidos y excluidos | `lista_prov.php`, `lista_prov_ex.php`, `lista_def.php`, `lista_def_ex.php?anyo=&idconv=&nconv=&letras=N` | **Llevan nombres y documentos de personas.** Primero un índice de rangos (`a - f`, `g - l`, `m - q`, `r - z`) y «Todos (191)» con el número de candidatos. Solo se capturó el índice, que no lleva nombres; las páginas de nombres no se descargaron |
| Tribunal | `tribunal.php?anyo=&idconv=&nconv=` | Enlace «Tribunal asignado»; no se capturó |
| Instancia de inscripción / subsanación | `instancias/instancia_p1.php` y enlaces a la Sede Electrónica | **Formularios: no se tocaron** (regla dura de lectura) |

## 4. Estados reales (vocabulario exacto observado)

El `Estado` de la tarjeta de la lista y la etiqueta corta de cada fase del historial de la ficha usan el mismo vocabulario corto, **tal cual, con su errata incluida** («exámen» con tilde). La `Fase actual` de la ficha usa textos largos distintos:

| Estado corto (tarjeta e historial) | Texto largo de `Fase actual` en la ficha | Ejemplo capturado |
|---|---|---|
| `Publicación bases` | `Publicadas las bases de la convocatoria` | 2025/18+37 |
| `Plazo instancias` | `Abierto el plazo de presentación de instancias` | 2025/29+22 |
| `Fin plazo instancias` | `Finalizado el plazo de presentación de instancias` | 2025/6+11 |
| `Listas provisionales` | `Listas provisionales de admitidos y excluidos` | 2025/10+20 |
| `Listas definitivas` | `Listas definitivas de admitidos y excluidos` | 2024/37+32 |
| `Fecha primer exámen` | `Lugar y fecha del primer ejercicio` | 2024/35+31 |
| `Calificación oposición` | `Lista de aprobados de la oposición` | 2024/3+14 |
| `Calificación global` | `Calificación global de la convocatoria` | 2024/4+14 |

- Los ocho estados cortos aparecen en la lista capturada; los ocho textos largos se observaron en las fichas (una por estado, salvo que los estados de lista usados fueron todos).
- Las fechas de cada fase: `Fin plazo instancias` da un rango («Desde 15/10/2026 hasta 11/11/2026, ambos inclusive»); las listas dan su BOP de publicación («publicado en el BOP nº139 de 24/07/2025» con enlace al PDF); `Fecha primer exámen` da «Lugar: …» y «Fecha: 14/03/2026 a las 8:30h».
- Ojo al parsear: el rango de instancias usa la forma `07/12/2026` (dd/mm/yyyy), el estado en la tarjeta no lleva fecha y la cabecera de la ficha mezcla edictos con su propia fecha.

## 5. La trampa conocida: cabeceras de sección que no casan con sus entradas

La lista agrupa las tarjetas bajo `<h2 class="lista_convocatorias">`, cabeceras de grupo de una convocatoria (una OEP o un tramo de ella). **No se puede fiar de la cabecera para saber qué contiene.** Dos casos concretos capturados que lo demuestran:

1. **`PSICOLOGO/A,MONITOR DEPORTIVO C2,EDUCADOR SOCIAL,TCO M.EPA`** (2024): la cabecera anuncia «MONITOR DEPORTIVO C2», pero **ninguna entrada Monitor Deportivo cuelga de esa cabecera** — las tarjetas bajo ella son Psicólogo/a, Educador/a Social y TCO. MED. EPA. El Monitor/A Deportivo C2 (2022/45) está en otra cabecera («TURNO LIBRE ESTABILIZACION CONCURSO - PARTE 2»). Un parser que asigne la cabecera como título del grupo pierde esa plaza o la adscribe dos veces.
2. **`OF COND MECANICO,DELINEANTE,APAREJADOR Y VARIOS PROM.INTERNA`** (2024): la cabecera dice «PROM.INTERNA», pero la primera tarjeta bajo ella es **`Aparejador/a` 2024/27 con `Turno: Libre` y `Acceso: Oposición`**. Además nombra «OF COND MECANICO» y «DELINEANTE», que no están entre sus entradas.

Complemento: las cabeceras están **truncadas a 60 caracteres** («PROFESOR BANDA MUSICA TROMPETA E INGENIERO TELECOMUNICACIONE» sin la S final; «INGENIERO SUPERIOR Y TCO,TCO MEDIO ARQ/ING, INSP OBRAS, AY.O» a medias). Conclusión: la única agrupación fiable es la terna `(anyo, nconv, idconv)` del enlace de cada tarjeta; la cabecera es decorativa y como mucho sirve de pista del expediente.

## 6. Bolsas de empleo temporal (SRC-BOLSAS)

- **Página municipal (www):** `https://www.alicante.es/es/contenidos/empleo-temporal-ayuntamiento` («Empleo Temporal en el Ayuntamiento»). Da teléfonos de información (enmascarados en la captura), horario de presentación de documentos en OAC, y enlaza:
  - «Procesos selectivos» → **`https://w3.alicante.es/rrhh/bolsas`** (301 → `/rrhh/bolsas/` con barra final).
  - Bases genéricas en PDF: `/sites/default/files/documentos/contenidos/empleo-temporal-ayuntamiento/bases-genericas...` y `/sites/default/files/documentos/202104/bases-empleo-temporal.pdf`.
- **Lista de bolsas:** `https://w3.alicante.es/rrhh/bolsas/` («Bolsas de empleo temporal»). Misma forma que la lista de oposiciones: tarjetas con título, `Grupo`, `Turno`, `Acceso`, `Estado` y enlace «Más información» a la ficha. Capturada el 10-12-2026 tenía **una sola bolsa activa**:
  - «Técnico de Gestión Cultural», Grupo A2, Turno Libre, Acceso Oposición, Estado `Fin plazo instancias`, ficha `bolsa.php?anyo=2026&nconv=501&idconv=1`.
- **Ficha de bolsa:** `https://w3.alicante.es/rrhh/bolsas/bolsa.php?anyo=YYYY&nconv=N&idconv=M`. Misma forma que la ficha de oposición: plazos («INICIO: 17-11-2026 / FIN: 26-11-2026»), `Fase actual` con el mismo vocabulario, `Historial del proceso selectivo` y documentos vía `bases.php` (mismo patrón, `tipo=g|e&numero=N`). Nota: el `nconv` de bolsas empieza en **501** y el `idconv` arranca en 1; es una serie distinta de la de oposiciones dentro del mismo `w3.alicante.es`.
- Las bolsas **no** están en la lista de oposiciones ni comparten clave con ella; son dos secciones hermanas bajo `/rrhh/`.

## 7. Cruce con el modelo `JobCall` (ARRANQUE §4)

`JobCall`: `year`, `nconv`, `idconv`, `title`, `group` (A1...OAP), `shift`, `seats`, `access`, `status`, `status_history[]`, `documents[]`.

| Campo | Qué da la fuente | Nota de normalización |
|---|---|---|
| `year` | `anyo` de la URL (año de convocatoria, numeración reiniciada) y `Año:` de la ficha (año del OEP de origen; puede ser un rango «2023-2024») | **No son el mismo dato.** Hay que decidir cuál llena `year` y si el OEP de origen merece campo propio |
| `nconv`, `idconv` | En el enlace de la tarjeta | La clave de deduplicación es la terna completa: `idconv` se reutiliza entre años |
| `title` | `h3` de la tarjeta (igual al de la ficha sin el `(Grupo X )`) | Los sufijos de cupo («- PSIQUICA/MENTAL», «- FISICA/SENSORIAL», «- DISCAPACIDAD INTELECTUAL») van pegados al título |
| `group` | `Grupo:` de tarjeta y ficha | Vocabulario observado exacto: `A1`, `A2`, `B`, `C1`, `C2`, `OAP`. **Coincide** con el del modelo; sin normalización |
| `shift` | `Turno:` | Vocabulario observado exacto: `Libre`, `Libre-diversidad funcional`, `Promoción Interna`, `Promoción Interadministrativa`, `Movilidad`, `Estabilización`, `Estabilización-diver.funcional`. **Tres brechas**: (a) «Promoción Interadministrativa» no está en el set nominal del modelo y no es promoción interna; (b) «Libre-diversidad funcional» y «Estabilización-diver.funcional» son **compuestos** de turno + diversidad funcional y el modelo tiene un único campo `shift`; (c) la diversidad funcional también aparece como sufijo del título sin cambio de turno. Habrá que decidir: valor compuesto, segundo campo, o regla título+sufijo |
| `seats` | `Plazas:` de tarjeta y ficha (coinciden en las cuatro fichas comparadas) | Entero directo |
| `access` | `Acceso:` | `Oposición` → `oposicion`, `Concurso` → `concurso`, `Concurso-Oposición` → `concurso_oposicion`. **Coincide**; mapeo trivial |
| `status` | `Estado` corto de la tarjeta (o `Fase actual` largo de la ficha) | Los ocho textos exactos están en §4; hay que respetar la errata `exámen` y decidir si el campo guarda el texto corto, el largo o un enum con ambas formas |
| `status_history[]` | `Historial del proceso selectivo` de la ficha | Cada fase con su etiqueta corta y su material. **Gap del modelo**: `JobCallStatus` tiene una sola `Date`, pero la fuente da rangos («Desde X hasta Y, ambos inclusive»), fechas de publicación BOP por lista, lugar+fecha+hora del primer ejercicio; y no todas las fases llevan fecha (Publicación bases no la trae salvo vía edicto) |
| `documents[]` | `bases.php` (PDF directo), edictos externos (BOP de `dip-alicante.es`, BOE, DOGV), listas `lista_*.php`, `tribunal.php` | **Gaps**: falta el tipo de documento (base genérica/específica/edicto/lista/tribunal) y su fecha; las bases no exponen URL de PDF directa sino el renderizador `bases.php`; los edictos apuntan a hosts externos que no están en el inventario de fuentes |

## 8. Lo no confirmado y riesgos

- **Organismos autónomos (SRC-OOAA):** fuera de T1-T7 y del MVP; sin capturas. Su estado sigue [S].
- **`bases.php` con `idioma=va`, `tipo=e` y otros `numero`:** solo se probó una variante (`tipo=g&numero=1&idioma=es`); el resto por patrón de URL.
- **Páginas de listas con nombres:** no descargadas por decisión (PII). Su forma con nombres dentro queda sin confirmar; el índice por letras y el contador («Todos (191)») sí están capturados.
- **Filtro por año en la lista de oposiciones:** no existe ningún enlace de paginación ni selector observado; si aceptara algún parámetro de filtrado, probarlo obligaría a recorrer la lista otra vez, y la cortesía lo prohíbe en el mismo trabajo.
- **`docs/sources.md`** todavía no existe en el repo; la fila de `#empleo` que pide S1 se redactará al crearlo (el aviso legal, el robots y las formas observadas aquí son su evidencia).
- **Riesgo de forma:** la lista es una sola página de ~100 KB con 126 tarjetas; cualquier cambio de clases (`convocatoria container`, `lista_convocatorias`) rompe el parser. El historial de la ficha no separa fechas de etiquetas: habrá que parsear por posición de encabezado de fase, no por texto plano.
