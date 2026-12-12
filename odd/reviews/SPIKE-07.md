# SPIKE-07 · review

Informe de review del spike de playas (rama `al/spike-07-playas`).

Revisor: el coordinador, sobre las lecturas acotadas que produjeron
`docs/spikes/SPIKE-07-playas.md`, más una comprobación propia del endpoint con
una sola petición.

## Veredicto

**Aprobado.** El spike responde la pregunta que lo motivaba —dónde está el
estado diario de las playas y de quién es el dato— con las URLs exactas, el
método, la forma de la respuesta y los límites de lo publicado. No hay código
ni capturas en el repositorio: solo el documento y las lecturas fechadas.

## Hallazgos

- **El acceso no es el problema.** `GET
  https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES`
  devuelve, en una sola petición anónima, un `FeatureCollection` doblemente
  codificado con las nueve playas y su última publicación. Comprobado por el
  coordinador el 2026-12-12 (200, ~54 KB, `application/json`).
- **Lo que la fuente no publica queda dicho**: la bandera de baño (`Banyo`) llega
  `null` en todas las playas fuera de temporada, la ocupación no aparece y el pH
  es siempre `null`. El spike no las inventa: describe el hueco.
- **La titularidad es de un tercero.** El dato lo publica la concesionaria del
  agua en una plataforma comercial; el Ayuntamiento solo enlaza. El spike lo
  dice sin adornos y remite a la fila `SRC-PLAYAS` de `docs/legal.md`, que ya
  está firmada por el responsable y a la que le falta la lectura en origen (P-12)
  que este spike aporta.
- **Nada de `internal/source/playas/` en este PR**: la condición del gate legal y
  de P-12 se cumple antes de escribir el paquete, en su propia tarea (ENV-02).
