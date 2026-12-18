// Package promociones sirve la lista curada de promociones de vivienda
// pública y protegida de Alicante (SRC-PROMO, VIV-03): el portal no
// publica ficha ni campo de estado por promoción (SPIKE-14), así que la
// lista es curada y versionada en el repositorio (decisión del dueño,
// S8) y cada estado se sostiene en la noticia capturada que lo dice,
// con su URL y su fecha (AGENTS.md §5.1). Este paquete también parsea
// una noticia del portal (cuerpo en field-name-field-noticia-contenido,
// fecha dentro del texto y article:published_time en la cabecera) para
// comprobar la lista contra las capturas y para que la vigilancia de
// noticias de VIV-05 la reutilice.
//
// El paquete nunca concluye si alguien cumple requisitos ni pide o
// guarda ingresos, unidad de convivencia o situación de la persona
// (AGENTS.md §5.1): sirve estados publicados con su evidencia.
package promociones
