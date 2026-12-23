# Fallos de v0.2.1 · review

Cambio: `cursos`/`natacion` siguen los enlaces de la web, `zbe --label` añade el casco
antiguo, `--help` lista las opciones y BDNS distingue un fallo pasajero de un cambio.
Spec: `odd/tasks/fallos-v0.2.1.md` (S1-S4).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial (`jd-judge-a`), una
ronda. No ejecutó nada: leyó código, tests y capturas.

## Veredicto

Apto tras una ronda de correcciones. Los siete hallazgos se aceptaron y están corregidos,
con test salvo el 2, que se resolvió quitando la rama que lo causaba.
No hubo segunda ronda de revisión.

## Hallazgos

1. **CRITICAL** · un fallo pasajero de un calendario hacía que la vigilancia `sports-course`
   avisara de un cambio falso. Ahora un catálogo incompleto es un error de la vigilancia, que
   conserva su estado.
2. **WARNING** · una cancelación podía devolver un catálogo vacío sin error. El caso
   desaparece: todo error que no sea «documento ausente» se propaga.
3. **WARNING** · un bloqueo o un límite de peticiones en un calendario quedaba oculto. Ahora
   conserva su código de salida y no se pide ningún documento más.
4. **WARNING** · con un solo calendario legible, el JSON no decía de qué cuatrimestre eran los
   precios. `meta.notice` lo dice siempre.
5. **SUGGESTION** · el reparto por columnas dependía solo del orden. Si el precio acuático no es
   mayor que el de «seco», la tabla no se sirve.
6. **WARNING** (anterior al cambio) · la página de error de BDNS se guardaba 6 h en la caché de
   un proceso largo, como el servidor MCP. Ya no se guarda.
7. **SUGGESTION** · con `--offline`, faltar el primer calendario descartaba el segundo aunque
   estuviera en caché. Ahora se sirve.
