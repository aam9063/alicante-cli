Sede electrónica falsa de `testdata/tramitar/`.

Estas páginas son **fixtures sintéticos escritos a mano** para el test
end-to-end del navegador (`make browser-e2e`, build tag `browser` en
`internal/browser/`). NO son una captura de la sede del Ayuntamiento de
Alicante ni de ninguna otra web real: el HTML, los textos y los datos son
inventados para el repositorio.

- No hay datos personales: nada de DNI, NIE, teléfonos ni correos
  (lo comprueba `scripts/scan_pii.sh` en `make check`).
- No llevan fila en `docs/legal.md` ni fecha de captura, porque no se
  capturó nada: aquí no se copia la forma de ninguna fuente real.
- El servidor de pruebas es `httptest` en `127.0.0.1`; la sede falsa se
  declara en el test con `SedeDomains: []string{"127.0.0.1"}`.

Páginas:

| Archivo | Camino simulado | Qué simula |
|---|---|---|
| `pagina.html` | `/` | Página de la sede sin formulario ni botones |
| `form.html` | `/form` | Formulario ordinario con botón que presenta («Presentar») |
| `identificacion.html` | `/afirma` | Pantalla de identificación (camino que nombra AutoFirma) |
| `firma.html` | `/firma` | Página de firma con botón de firma («Firmar») |
| `justificante.html` | `/justificante` | Justificante de presentación |

El formulario lleva también un campo de contraseña a propósito: es el caso
con el que el test comprueba que la guarda de la política (P-13, regla 2)
rechaza escribirlo, en vez de fingir que no existe.
