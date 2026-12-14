// Package movilidad serves the static GTFS timetable the TRAM operator publishes
// in the open (MOV-02, ARRANQUE §15 wave 6): one ZIP download, the CSV files
// inside read in memory, and the routes, stops, trips and stop times the
// feed carries normalized for the use case.
//
// The operator publishes no GTFS-Realtime feed: what this package serves is
// the published timetable and nothing else (MOV-02 S3, and the same for the
// bus: MOV-01 S9). Its own license is not published (docs/legal.md SRC-MOV);
// the row is annotated and signed by the repository owner.
//
// The bus (MOV-01) reads a second feed of the same shape through the same
// parser: the GTFS of dataset 1392 «Autobuses urbanos de Alicante» of the
// NAP, published by Vectalia / UTE MIA under the MITRAMS attribution rule.
// The NAP flow is two steps (S9): the descarga endpoint of fichero 1607
// with the ApiKey credential header — the token read from ALICANTE_NAP_TOKEN
// at call time, never stored, logged or printed —, and the presigned URL the
// answer names, downloaded without the header and only on the host the
// answer names (the allowlist is derived from the response, never from a
// literal). The feed changes monthly, so the cache window is one week
// (BusTTL): at most two requests per window inside one process (the cache is in memory, so a fresh CLI run repeats the two-step flow), and the credential never
// enters a cache key nor a cache entry.
package movilidad
