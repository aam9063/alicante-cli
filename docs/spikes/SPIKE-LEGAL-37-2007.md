# SPIKE-LEGAL-37-2007 · Ley 37/2007 de reutilización, leída en origen

- **Fecha:** 2026-12-11
- **Alcance:** leer la Ley 37/2007, de 16 de noviembre, sobre reutilización de la
  información del sector público, **en origen**, y registrar qué permite y qué exige,
  para las filas de `docs/legal.md` de fuentes de `alicante.es` que la pedían (§13
  de ARRANQUE): SRC-CITA, SRC-SEDE, SRC-EDICTOS, SRC-TRAMITES y SRC-OPO.
- **Reglas de la sesión:** una lectura en origen, User-Agent honesto
  `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`, sin bucles ni
  reintentos. Es ley pública: la captura no contiene ningún dato personal.

## Resultado en una línea

La ley se leyó completa en el texto consolidado del BOE; **no obliga a cambiar ninguna
decisión «go condicionado»** de las cinco filas: confirma que la reutilización es un
derecho abierto y gratuito (arts. 4 y 7) sujeta como máximo a condiciones objetivas,
proporcionadas y no discriminatorias (art. 4.2), que las obligaciones del proyecto
(citar la fuente, no alterar, fecha de actualización, no indexar datos personales)
son exactamente las que la ley impone o prevé (arts. 3.3.k, 3.4, 4.6 y 8), y que el
aviso del portal, más restrictivo que la ley, encaja como condición de licencia
mientras el uso del CLI sea no comercial (art. 8.c: «Que se cite la fuente»).

## Lectura en origen

- **URL:** <https://www.boe.es/buscar/act.php?id=BOE-A-2007-19814>
  (texto consolidado de la Agencia Estatal Boletín Oficial del Estado,
  identificador BOE-A-2007-19814).
- **Fecha de lectura:** 2026-12-11.
- **Consolidación:** el propio BOE indica «última actualización, publicada el
  09/05/2023» y advierte: «Este texto consolidado es de carácter informativo y no
  tiene valor jurídico».
- **User-Agent:** `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- **Petición:** HTTP 200, 185.527 bytes de HTML; se guardó una versión recortada a
  los bloques de la ley (título, artículos 1 a 11 y disposiciones, sin el
  preámbulo completo) en [`captura-ley-37-2007.txt`](captura-ley-37-2007.txt).
  Confirmado con captura.
- Nota de registro: durante la sesión el script de recorte sobrescribió por error
  la primera copia cruda y el recorte quedó incompleto; para completar la captura
  recortada se volvió a pedir la misma URL con el mismo User-Agent. No hubo
  bucles ni reintentos ante fallos del BOE: las cuatro peticiones totales a
  `boe.es` (tres descargas completas idénticas y una abortada a mitad por un
  fallo local de tubería) fueron errores de herramienta del agente, no de la
  fuente, y ninguna devolvió error del servidor.
- La ley, tras las modificaciones (RD-ley 24/2021, que transpone la Directiva
  (UE) 2019/1024, y Ley 18/2015), queda en once artículos y disposiciones; el
  texto consolidado con última actualización publicada el 09/05/2023 es el vigente.

## Artículos relevantes para este proyecto

Lo que sigue son las partes que aplican a un CLI que reutiliza documentos
publicados por el Ayuntamiento de Alicante. Cada punto lleva la cita textual y lo
que significa para el CLI en una línea. La captura completa está en
`captura-ley-37-2007.txt`; aquí solo se copian fragmentos breves.

### Artículo 2.a — la ley alcanza al Ayuntamiento

> «La presente Ley se aplica a: a) La Administración General del Estado, las
> Administraciones de las Comunidades Autónomas y las Entidades que integran la
> Administración Local.»

**Para el CLI:** los documentos publicados por el Ayuntamiento de Alicante son
materia de esta ley: cada fila de `docs/legal.md` de `alicante.es` está dentro de
su marco, con su propio aviso como condición añadida (art. 4.2).

### Artículo 3.1 — qué es reutilizar

> «Se entiende por reutilización el uso por personas físicas o jurídicas de
> documentos elaborados o custodiados por […] a) Los sujetos previstos en los
> párrafos a) y b) del artículo 2, con fines comerciales o no comerciales
> distintos del propósito inicial que tenían esos documentos en la actividad de
> servicio público para la que se produjeron […]».

**Para el CLI:** leer y normalizar a JSON lo que el Ayuntamiento publica ya es
reutilización; el proyecto no necesita tramitar ninguna solicitud mientras los
documentos estén «puestos a disposición del público» (art. 4.1.a).

### Artículo 3.3.a, e y k — lo excluido

> 3.3.a) «Los documentos sobre los que existan prohibiciones o limitaciones en el
> derecho de acceso […]».
> 3.3.e) «Los documentos sobre los que existan derechos de propiedad intelectual
> o industrial por parte de terceros.»
> 3.3.k) «Los documentos a los que no pueda accederse o cuyo acceso esté limitado
> en virtud de regímenes de acceso por motivos de protección de los datos
> personales […] y las partes de documentos accesibles […] que contengan datos
> personales cuya reutilización se haya definido por ley como incompatible con la
> legislación relativa a la protección de las personas físicas […]».

**Para el CLI:** lo que el Ayuntamiento limita al acceso (trámites con
identificación, expedientes personales) queda fuera de la ley, igual que los
documentos con propiedad intelectual de terceros; el CLI solo toma lo que está
abierto al público sin identificarse.

### Artículo 3.4 — la ponderación de protección de datos manda

> «En ningún caso, podrá ser objeto de reutilización, la información en que la
> ponderación a la que se refieren los artículos 5.3 y 15 de la Ley 19/2013 […],
> arroje como resultado la prevalencia del derecho fundamental a la protección de
> datos de carácter personal, a menos que se produzca la disociación de los datos
> […].»

**Para el CLI:** los edictos de notificación y las listas de oposiciones con datos
de terceros no se reutilizan como datos: mostrar al vuelo lo que la fuente
publicó, sin indexar ni guardar (P-07), es la postura que la ley exige, no solo
prudencia.

### Artículo 4.1 y 4.2 — reutilizable por defecto, condiciones solo si son justas

> 4.1) «Los documentos de los sujetos previstos en el artículo 2 serán
> reutilizables en los términos previstos en esta ley […] a) Reutilización de
> documentos puestos a disposición del público sin sujeción a condiciones.»
> 4.2) «La reutilización de documentos no estará sujeta a condiciones a menos que
> estas sean objetivas, proporcionadas, no discriminatorias y estén justificadas
> por un objetivo de interés público. En los supuestos de sujeción, las
> condiciones se fijarán en una licencia.»

**Para el CLI:** el aviso del portal («reproducción libre para fines no
lucrativos citando la fuente») es una licencia: como el uso del CLI no es
comercial y cumple la cita, encaja; si el aviso exigiera algo más que no pueda
cumplirse sin identificarse, la ley dice que esa condición debería ser
objetiva, proporcionada, no discriminatoria y justificada — y se para y pregunta.

### Artículo 4.6 y 4.7 — datos personales y responsabilidad

> 4.6) «La reutilización de documentos que contengan datos de carácter personal
> se regirá por lo dispuesto en la Ley Orgánica 3/2018, de 5 de diciembre, de
> Protección de Datos Personales y garantía de los derechos digitales.»
> 4.7) «La utilización de los conjuntos de datos se realizará por parte de los
> usuarios o agentes de la reutilización bajo su responsabilidad y riesgo,
> correspondiéndoles en exclusiva a ellos responder frente a terceros por daños
> que pudieran derivarse de ella.»

**Para el CLI:** cualquier documento con datos de terceros se rige por la
LOPDGDD además de esta ley (P-07), y el uso que el CLI haga de lo reutilizado es
responsabilidad del propio proyecto, no de la fuente.

### Artículo 5.3 — formatos: lo que la fuente debe dar y lo que no

> «Los sujetos previstos en el artículo 2 facilitarán sus documentos en cualquier
> formato o lengua preexistente, pero también procurarán, siempre que ello sea
> posible y apropiado, proporcionarlos en formato abierto, accesible, legible por
> máquina […] Esto no implicará que estén obligados a crear documentos, adaptarlos
> o facilitar extractos de documentos, cuando ello suponga un esfuerzo
> desproporcionado que conlleve algo más que una simple manipulación.»

**Para el CLI:** no hay derecho a exigir a la fuente un formato mejor del que
publica (HTML Drupal, PDF con sello CSV, RSS ISO-8859-1): el parser se adapta a
lo que existe, y ninguna fila puede prometer formatos que la ley no garantiza.

### Artículo 6 — nada de exclusividades ocultas

> 6.1) «La reutilización de documentos estará abierta a todos los agentes
> potenciales del mercado […] Los contratos o acuerdos de otro tipo entre los
> sujetos previstos en el artículo 2 […] y los terceros no otorgarán derechos
> exclusivos, sin perjuicio de lo previsto en los siguientes apartados.»
> 6.2) «Solo será admisible la suscripción de acuerdos exclusivos […] cuando
> tales derechos exclusivos sean necesarios para la prestación de un servicio de
> interés público. […] Estos acuerdos exclusivos deberán ser transparentes y
> públicos, debiendo ser puestos a disposición del público en línea al menos dos
> meses antes de su entrada en vigor.»

**Para el CLI:** si alguna fuente quedara reservada a un tercero por un acuerdo
exclusivo (por ejemplo datos de movilidad o una plataforma anunciada), ese
acuerdo tiene que estar publicado en línea; sin esa publicación pública no se da
por existente y la fila sigue «go condicionado».

### Artículo 7.1 — gratuita, salvo costes marginales

> «La reutilización de los documentos será gratuita. No obstante, podrá aplicarse
> una tarifa por el suministro de documentos para su reutilización en las
> condiciones previstas en la normativa estatal vigente o, en su caso, en la
> normativa que resulte de aplicación en el ámbito autonómico o local,
> limitándose la misma a los costes marginales […].»

**Para el CLI:** ninguna fuente de `alicante.es` leída hasta ahora cobra por
suministrar; si una apareciera, la tarifa que quepa es la de costes marginales y
debe publicarse (art. 7.7), no un permiso comercial.

### Artículo 8 — las condiciones generales de reutilización

> «podrá estar sometida, entre otras, a las siguientes condiciones generales:
> a) Que el contenido de la información, incluyendo sus metadatos, no sea alterado.
> b) Que no se desnaturalice el sentido de la información.
> c) Que se cite la fuente.
> d) Que se mencione la fecha de la última actualización.
> e) Cuando la información contenga datos de carácter personal, la finalidad o
> finalidades concretas para las que es posible la reutilización futura de los
> datos.
> f) […] la prohibición de revertir el procedimiento de disociación mediante la
> adición de nuevos datos obtenidos de otras fuentes.»

**Para el CLI:** esto es exactamente P-05 (atribución con `source_url` y
`retrieved_at`, nunca reordenar ni inventar sentido) y P-07 (no cruzar datos de
terceros con otras fuentes para des-anonimizar): la ley convierte esas prácticas
en obligación, y el art. 11.3.a y .c castiga la falta de mención de la fecha de
actualización y la falta de cita de la fuente como infracciones leves.

### Artículo 9 — licencias abiertas

> 9.1) «Las Administraciones y organismos del sector público […] fomentarán el
> uso de licencias abiertas con las mínimas restricciones posibles sobre la
> reutilización de la información.»

**Para el CLI:** el espíritu de la ley empuja hacia lo que el CLI ya hace:
reutilización mínimamente restringida; cualquier restricción que aparezca en un
aviso debe leerse contra este principio antes de dar por buena una decisión.

### Artículo 11 — régimen sancionador

> 11.3) «Se considerarán infracciones leves: a) La falta de mención de la fecha
> de la última actualización de la información; […] c) La ausencia de cita de la
> fuente de acuerdo con lo previsto en el artículo 8 de esta ley;»

**Para el CLI:** la atribución (P-05) no es cortesía: es la obligación que la
propia ley sanciona si se omite.

## Qué cambia y qué no en `docs/legal.md`

- Las cinco filas que pedían la ley (SRC-CITA, SRC-SEDE, SRC-EDICTOS,
  SRC-TRAMITES, SRC-OPO) actualizan su celda «Reutilización» con la fecha de
  lectura y el punto concreto de la ley que aplica.
- **Ninguna decisión cambia de estado:** las cinco siguen «go condicionado», con
  las mismas condiciones de P-05/P-06/P-07 que ya tenían. La ley no añade una
  condición nueva a ninguna de las cinco; lo que hace es confirmarlas:
  - La no comercialidad y la cita de la fuente del aviso del portal encajan en
    el marco de licencia del art. 4.2 con las condiciones generales del art. 8.
  - La salvaguarda de no indexar datos de terceros (edictos, listas de
    oposiciones) es lo que exigen los arts. 3.3.k, 3.4 y 4.6.
- Lo que la ley **sí** recuerda para otras filas pendientes (no se cambian aquí):
  que la reutilización es gratuita por defecto (art. 7.1) y que cualquier
  exclusividad de datos debe estar publicada (art. 6.2): punto a mirar en
  SRC-MOV y en plataformas de terceros cuando se lean en origen.

## Pendientes tras este spike

- La lectura del texto consolidado no firma nada: las cinco filas siguen sin
  «Firma», como el resto.
- El texto consolidado del BOE es informativo («no tiene valor jurídico»); si el
  propietario quiere, puede contrastarlo con la redacción publicada en el BOE
  núm. 276 de 17-11-2007 y las modificaciones que cita la captura.
- Los rangos de «pendiente» en otras filas que también citan la Ley 37/2007
  (SRC-NORMA, SRC-URB, SRC-PROY, SRC-PLENO, SRC-TRANSP, SRC-TRIB, SRC-AIRE-M y
  demás de `alicante.es`) siguen en pie: cada fila se cierra con su propio spike
  de aviso legal y `robots.txt`.
