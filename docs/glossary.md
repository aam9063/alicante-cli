# Glosario (`docs/glossary.md`)

Los términos del proyecto, con la definición que el repositorio y las fuentes legales ya dicen.
Cuando el repositorio no define el término, se da el significado estándar público y se dice que
es definición estándar, no afirmación del repo.

## Edicto

Anuncio oficial publicado en el tablón de anuncios de la sede electrónica. En este proyecto es la
fuente SRC-EDICTOS: el feed `https://sedeelectronica.alicante.es/rss/rss20/edictos.rss` (RSS 2.0 en
ISO-8859-1, 85 items observados en SPIKE-02). Los edictos de notificación llevan datos de terceros:
se muestran al vuelo y **no se indexan ni se guardan** (P-07).

## OEP

Oferta de Empleo Público. Término del vocabulario de oposiciones (SRC-OPO): las convocatorias de
empleo público del Ayuntamiento se sirven de `w3.alicante.es/rrhh/oposiciones/` con la clave de
convocatoria `(anyo, nconv, idconv)`. El repositorio no lo desarrolla más allá de nombrarlo (los
spikes hablan del «año o los años del OEP de origen de la plaza»); la expansión es el significado
estándar público.

## Turno libre

Turno de acceso a las convocatorias de empleo público reservado a quienes no pertenecen ya al
cuerpo o escala. En este repo aparece en el vocabulario real de la fuente: los turnos de las
convocatorias van compuestos, como `libre_diversidad_funcional` (SPIKE-04). Definición de
conjunto: la estándar pública; el repo no la define por separado.

## Promoción interna

Turno de acceso reservado a funcionarios de carrera de la misma Administración para ascender de
grupo o subgrupo. En el vocabulario de la fuente de oposiciones aparece como turno propio:
«Promoción Interadministrativa» es un turno más en el listado de SRC-OPO (SPIKE-04). Definición
general: estándar público.

## Estabilización

Proceso de consolidación del empleo temporal (personal laboral interino que desempeña plazas
estructurales) mediante convocatorias propias de estabilización. En la fuente de oposiciones
aparece como turno compuesto, p. ej. `estabilizacion_diversidad_funcional` (SPIKE-04). El repo no
da una definición formal; la descripción es el significado estándar público.

## BOP

Boletín Oficial de la Provincia de Alicante, editado por la Diputación. En este proyecto: el
listado del BOP está **vetado** (robots del 20-04-2021 que prohíben todo el árbol del BOP en
`www.dip-alicante.es`, 403 sin identificación y aviso legal de la Diputación que prohíbe
sistemas de recuperación: SPIKE-05), así que `bulletin bop` sirve las **referencias al BOP que
publica el propio Ayuntamiento** (número y fecha dentro de los PDF de normativa, SPIKE-03 §3; en
oposiciones, solo se clasifican los enlaces que la ficha ya publica). En el ZBE la ordenanza se
cita por su BOP (nº 5 de 9-1-2025).

## DOGV

Diari Oficial de la Generalitat Valenciana, el boletín oficial de la Comunitat Valenciana. Fuente
EXT-DOGV: API del portal `https://dogv.gva.es/dogv-portal/dogv?date=YYYY-MM-DD&lang=es`, leída en
origen el 10-12-2026 (SPIKE-05); sirve el número del día, y en un día sin publicación lo dice sin
error. Sus PDF están detrás de `Disallow: /datos/` en su `robots.txt`.

## PLACSP

Plataforma de Contratación del Sector Público (contrataciondelestado.es), el punto único de
publicación de la contratación pública. Fuente EXT-PLACSP: feed de sindicación ATOM/CODICE
(`licitacionesPerfilesContratanteCompleto3.atom`), con el criterio de emisor por **DIR3**
(`L01030149`) y ficheros de 500 entradas encadenados con `rel="next"` (el comando lee solo la
primera página). Su `robots.txt` lleva `Disallow: /` y hay rechazos del WAF registrados.

## BDNS

Base de Datos Nacional de Subvenciones (infosubvenciones.es), el registro estatal de convocatorias
de subvenciones. Fuente EXT-BDNS: API REST JSON (`/bdnstrans/api/convocatorias/busqueda?vpd=GE`),
consultada por API porque la web es una SPA; se usa con el filtro de emisor por Ayuntamiento
(`nivel2 = ALICANTE`) y en vivienda se acota por el título publicado (VIV-04). El Bono Alquiler
Joven municipal está en BDNS con el código 904546 (SPIKE-14).

## DIR3

Código de la Dirección General de Administración Digital (Common Directory) que identifica a cada
órgano de las administraciones en los intercambios de datos. Aquí: **L01030149** es el código
DIR3 del Ayuntamiento de Alicante ([V], aparece en el identificador de los documentos firmados del
Pleno, `ES_L01030149_2026_…`; ARRANQUE). Sirve para filtrar PLACSP, BDNS y boletines, y en el feed
de PLACSP es el criterio de emisor (`cac:LocatedContractingParty/cac:Party`).

## Cl@ve

Sistema de identificación electrónica de las administraciones españolas. En este proyecto es
siempre **handoff**: la identificación con Cl@ve la hace la persona, nunca el CLI ni el agente
(P-10). Aparece en la carpeta ciudadana de la sede (handoff vía SAML, SRC-SEDE), en la
presentación de trámites del censo de vivienda (`bpmpmv.alicante.es/OAC/TramitadorExt.jsp…` con
identificación Cl@ve, SPIKE-14) y en el modo `tramitar`: en dominios de identificación no se lee,
no se escribe ni se captura (AGENTS 5.1). Nunca se piden ni guardan contraseñas, PIN ni códigos.

## Handoff

Entrega: el CLI devuelve a la persona los datos exactos para completar ella misma la acción
(enlace, teléfono, canal) sin actuar por ella. El repo lo define así en ARRANQUE §1.1: «Sin
navegador, devuelve el enlace exacto (handoff)». Ejemplos: pago y recibos tributarios (SRC-TRIB),
solicitud de enseres, avisos de incidencias, cita de extranjería (EXT-EXTR), identificación Cl@ve
y la plataforma de gestiones deportivas `w2.alicante.es`.

## Día inhábil

Día en que no hay plazo ni servicio administrativo: fines de semana, festivos y los días
inhábiles que la propia sede publica. Fuente en el repo: `/inhabiles.php` de la sede electrónica
(SRC-SEDE, namespace `sede-inhabiles`, caché de 7 días), usada por `internal/deadline` para el
cómputo de plazos (PLZ-01). La regla de traslado al hábil siguiente aparece en el calendario del
contribuyente como nota publicada: el cómputo lo hace el repo.

## JGL

Junta de Gobierno Local, órgano delegado del Alcalde. En este repo aparece como órgano aprobador
de las bases del Bono Alquiler Joven: «bases-aprobadas-jgl-28-04-2026.pdf» (JGL 28-04-2026,
SPIKE-14 / SRC-BONO). En el ARRANQUE figura como «Pleno y Junta de Gobierno (convocatorias, orden
del día)» (SRC-PLENO). Definición orgánica: estándar público (art. 21 de la Ley 7/1985; el repo no
la cita).

## ROP

Reglamento Orgánico del Pleno (norma orgánica municipal que regula el funcionamiento del Pleno).
En este repo es el punto de partida del listado de SRC-PROY: las 65 iniciativas de
`w3.alicante.es/ayuntamiento/iniciativas-normativas/` se cuentan «desde el ROP vigente»
(SPIKE-URB-PROY: sección «Normas Municipales aprobadas › Reglamentos Orgánicos», 1 entrada). El
repo no lo define más allá del nombre; la expansión es el significado estándar.

## ITA

Indicadores del portal de gobierno abierto municipal (SRC-TRANSP): en el ARRANQUE §2 la fila de
SRC-TRANSP lista «Indicadores ITA» entre lo que publica el portal; en SPIKE-URB-PROY se observa
que la única cadena «consulta» de la portada de gobierno abierto es el botón de los indicadores
ITA. El repo no expande el acrónimo ni documenta su formato: **no registrado**.
