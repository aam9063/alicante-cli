// Package aire is the only package that knows the air quality readings of
// the Alicante stations (SRC-AIRE-M, ENV-01): the page of the Ayuntamiento
// is descriptive and publishes no readings, so the data comes from the open
// data portal of the Generalitat Valenciana (dadesobertes.gva.es), the CSV
// download of the RVVCCA network of the last 2000 hourly rows. No other
// package may import or interpret its CSV, column names or spellings
// (AGENTS.md §5.1).
//
// The data is one anonymous GET (ENV-01 S3, docs/legal.md: the portal
// declares the CC-BY licence of the dataset): the file is UTF-8, separated
// by «;», one row per parameter and hour, with the reading hour in solar
// time and the data provisional until the Control Centre validates it —
// both facts travel in meta.notice of every answer, never silently.
package aire
