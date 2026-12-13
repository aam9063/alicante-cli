// Package movilidad serves the static GTFS timetable the TRAM operator publishes
// in the open (MOV-02, ARRANQUE §15 wave 6): one ZIP download, the CSV files
// inside read in memory, and the routes, stops, trips and stop times the
// feed carries normalized for the use case.
//
// The operator publishes no GTFS-Realtime feed: what this package serves is
// the published timetable and nothing else (MOV-02 S3). Its own license is
// not published (docs/legal.md SRC-MOV); the row is annotated and signed by
// the repository owner.
package movilidad
