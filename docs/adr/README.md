# Índice de ADRs

Un ADR por decisión de la tabla de decisiones de `docs/ARRANQUE.md` §16
«Decisiones abiertas». Cada ADR tiene Estado (aceptada), Contexto, Decisión
(el texto de la tabla, sin adornos) y Consecuencias verificables en el
repositorio.

| Número | ID | Título | ADR |
|---|---|---|---|
| 0001 | D-01 | Comandos en inglés con alias en español, salida en español | [0001-d-01-comandos-en-ingles-alias-espanol.md](0001-d-01-comandos-en-ingles-alias-espanol.md) |
| 0002 | D-02 | Nombre del binario y del repo: `alicante` y `aam9063/alicante-cli` | [0002-d-02-nombre-binario-y-repo.md](0002-d-02-nombre-binario-y-repo.md) |
| 0003 | D-03 | Lenguaje: Go | [0003-d-03-lenguaje-go.md](0003-d-03-lenguaje-go.md) |
| 0004 | D-04 | Licencia: MIT | [0004-d-04-licencia-mit.md](0004-d-04-licencia-mit.md) |
| 0005 | D-05 | Reservar cita desde MCP: no en la v1 | [0005-d-05-reserva-de-cita-fuera-de-mcp.md](0005-d-05-reserva-de-cita-fuera-de-mcp.md) |
| 0006 | D-06 | Perfiles para citas: sí, opcionales, `0600`, borrables | [0006-d-06-perfiles-de-cita-opcionales.md](0006-d-06-perfiles-de-cita-opcionales.md) |
| 0007 | D-07 | Modo tramitar con navegador: sí, con las salvaguardas de 5.5 como código | [0007-d-07-tramitar-con-navegador.md](0007-d-07-tramitar-con-navegador.md) |
| 0008 | D-08 | Motor de plazos: reutilizar el motor de tramites-cli | [0008-d-08-motor-de-plazos.md](0008-d-08-motor-de-plazos.md) |
| 0009 | D-09 | Salida en valenciano: `--lang va` en la v1.1 | [0009-d-09-salida-en-valenciano.md](0009-d-09-salida-en-valenciano.md) |
| 0010 | D-10 | Parser HTML: `x/net/html` + helpers, `goquery` solo si SPIKE-02 lo justifica | [0010-d-10-parser-html.md](0010-d-10-parser-html.md) |
| 0011 | D-11 | MCP remoto: sí, transporte HTTP copiado de trafico-cli | [0011-d-11-mcp-remoto-http.md](0011-d-11-mcp-remoto-http.md) |
| 0012 | D-12 | No ampliar a otros municipios: el foco es Alicante | [0012-d-12-foco-en-alicante.md](0012-d-12-foco-en-alicante.md) |
| 0013 | D-13 | Modelos del implementador y del revisor: distintos, decididos con la tasa de hallazgos aceptados | [0013-d-13-modelos-implementador-y-revisor.md](0013-d-13-modelos-implementador-y-revisor.md) |
| 0014 | D-14 | Motor de navegador: chromedp | [0014-d-14-motor-de-navegador-chromedp.md](0014-d-14-motor-de-navegador-chromedp.md) |
| 0015 | D-15 | Motivo del banner: mosaico de la Explanada y Benacantil de noche, dibujo propio | [0015-d-15-motivo-del-banner.md](0015-d-15-motivo-del-banner.md) |
| 0016 | D-16 | Tramitar en MCP: solo con `--allow-tramitar` y elicitation para presentar | [0016-d-16-tramitar-en-mcp-con-allow-tramitar.md](0016-d-16-tramitar-en-mcp-con-allow-tramitar.md) |
| 0017 | D-17 | Nombre del subcomando: `procedures do` con alias `tramitar` | [0017-d-17-nombre-del-subcomando-tramitar.md](0017-d-17-nombre-del-subcomando-tramitar.md) |
| 0018 | D-18 | Farmacias de guardia: sí, con fila legal propia y salvaguardas de frescura; sin go, enlace y teléfono | [0018-d-18-farmacias-de-guardia.md](0018-d-18-farmacias-de-guardia.md) |
| 0019 | D-19 | Solicitar recogida de enseres o avisar de incidencias: no, handoff | [0019-d-19-enseres-e-incidencias-como-handoff.md](0019-d-19-enseres-e-incidencias-como-handoff.md) |
| 0020 | D-20 | Comprobador de requisitos de vivienda («¿cumplo?»): no | [0020-d-20-sin-comprobador-de-vivienda.md](0020-d-20-sin-comprobador-de-vivienda.md) |
| 0021 | D-21 | Reservar pistas e inscribir en cursos: solo con `tramitar` y el navegador | [0021-d-21-reservas-deportivas-solo-con-tramitar.md](0021-d-21-reservas-deportivas-solo-con-tramitar.md) |
| 0022 | D-22 | Nombres de deportistas del Deporte Escolar: no, equipos, centros y categorías | [0022-d-22-sin-nombres-en-deporte-escolar.md](0022-d-22-sin-nombres-en-deporte-escolar.md) |
| 0023 | D-23 | Paridad total CLI ↔ MCP, también citas y vigilancias, con elicitation (supera D-05) | [0023-d-23-paridad-cli-mcp-con-elicitation.md](0023-d-23-paridad-cli-mcp-con-elicitation.md) |
