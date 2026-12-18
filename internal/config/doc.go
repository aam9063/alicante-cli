// Package config is the single place that decides where alicante-cli stores
// its files and how it reads and writes them (docs/ARRANQUE.md §7).
//
// The storage locations follow the XDG base directory specification on Linux,
// with the macOS equivalents under the home directory and the Windows
// %AppData%/%LocalAppData% locations, the same rules trafico-cli applies. No
// other package reads the environment for paths: everything goes through
// ResolvePaths.
//
// The config file and the profiles file are written atomically (temporary
// file in the same directory plus rename) with permission 0600, because both
// hold personal data (P-07). Profiles for appointments live in their own
// profiles.toml next to config.toml, not in the SQLite store: they are the
// only personal data the CLI keeps, they are not encrypted, and they can be
// deleted with `alicante profile rm` (docs/ARRANQUE.md §7.3, D-06).
package config
