# Captura del GTFS del bus urbano · MOV-01 (2026-12-15)

Conjunto **NAP 1392** «Autobuses urbanos de Alicante», publicado por
Vectalia / UTE MIA, capturado por el dueño el 2026-12-15 con su credencial.
El ZIP queda aquí **tal cual se bajó** (captura en crudo); ningún fichero
extraído del ZIP se versiona (ver «PII» abajo).

- **Conjunto:** https://nap.transportes.gob.es/ConjuntoDato/1392 (fichero 1607).
- **Flujo de dos pasos (S9):**
  1. `GET https://nap.transportes.gob.es/api/v2/fichero/1607/descarga` con la
     cabecera `ApiKey` → `{"success":true,"data":{"enlaceDescarga":"…"}}`.
  2. Esa URL prefirmada de S3 se baja **sin** la cabecera.
- **Credenciales:** la clave viaja solo por `ALICANTE_NAP_TOKEN` y no se
  guarda nunca; la URL prefirmada lleva su propia firma en la query
  (`X-Amz-Signature`), es decir, **es en sí una credencial**, y no se imprimió
  ni se guardó — de la captura solo queda el ZIP.
- **Fecha de captura:** 2026-12-15. **Fecha propia del feed:** los ficheros
  del ZIP llevan sello 2026-12-13 13:39 y `calendar_dates.txt` arranca en
  `20261213`; la agencia es `UTE MIA`
  (`https://alicante.vectalia.es/`, `Europe/Madrid`).
- **Tamaño:** ZIP 1 908 265 bytes; 6 146 133 bytes desempaquetados.
- **sha256 del ZIP:** `468e621fb6418dbc3515fccfed5dc55c834359fc30df6ec2d13b336a81f5eaa1`.

## Los 7 miembros del ZIP

| Fichero | Bytes |
|---|---|
| `agency.txt` | 197 |
| `calendar_dates.txt` | 78 456 |
| `routes.txt` | 1 743 |
| `shapes.txt` | 725 285 |
| `stops.txt` | 29 735 |
| `stop_times.txt` | 5 102 883 |
| `trips.txt` | 207 834 |

## Lo que trae

29 líneas (`routes.txt`), 657 paradas (`stops.txt`), 5 915 viajes
(`trips.txt`), 151 624 pasos (`stop_times.txt`), 4 613 filas de excepciones
(`calendar_dates.txt`, solo tipo 1, sin `calendar.txt`: el día de servicio se
sabe por excepciones) y 19 298 puntos de 71 trazados (`shapes.txt`). Todas
las cabeceras llevan BOM UTF-8; hay pasos con hora de horario 24 o más
(viajes que cruzan medianoche). `route_type` es siempre `3` y no hay
GTFS-Realtime: `bus` sirve paradas y **horarios programados**.

Filas concretas que el test fija: parada `2501` «MAISONNAVE-PORTUGAL»
(38.3434, -0.491749, 151 pasos) y línea `001` «01 · SAN GABRIEL - CIUDAD
ELEGIDA» (colores 5494CF / FFFFFF).

## PII y escáner

El ZIP es binario y `scripts/scan_pii.sh` lo salta por extensión, pero
`agency.txt` dentro lleva el teléfono y el correo del operador. Por eso
**no se versiona ninguna copia extraída en texto** (ni un `agency.txt`
recortado ni un GTFS pequeño para tests): el test lee el ZIP directamente
(`internal/source/movilidad/bus_capture_test.go`). Si algún día se versiona
una copia extraída, esos dos campos han de ir como `[[TELEFONO_OCULTO]]` y
`[[CORREO_OCULTO]]` antes de commit.

## Licencia y atribución

LDA del NAP: reutilización con la atribución «Powered by MITRAMS» y enlace al
conjunto (https://nap.transportes.gob.es/ConjuntoDato/1392); las condiciones
propias de Vectalia no están publicadas. Fila SRC-MOV de `docs/legal.md`.
