# Testdata PII fixtures (QA-01)

Synthetic, invented data only: these files prove that `scripts/scan_pii.sh`
catches real-shaped DNI/NIE/phone/email values and stays silent on the scrubbed
placeholders. They must never contain a real document, name or address.

- `bad/`: valid-shaped but invented values; the scanner must fire on each.
  Besides the plain DNI, NIE, phone and email fixtures, `dni-separators.txt`
  covers the tolerated separator shapes (digit groups joined by dots, dashes
  or a space before the check letter) and `phone-groups.txt` covers phone
  groups of one, two and three digits. `latin1.txt` carries ISO-8859-1 bytes
  (accents plus a valid-shaped DNI and phone) and `utf8.txt` the same
  document in UTF-8: both must be scanned byte-wise, whatever their encoding.
  `binary-nul.txt` has a NUL byte, so the scan must skip it as binary.
- `scrubbed/`: the placeholder shapes `make fixtures-scrub` writes (bracketed
  tokens like `[[DNI_OCULTO]]` and zero placeholders); the scanner must stay
  silent.

The default scan excludes exactly `bad/` and `scrubbed/`; every other file
under `testdata/pii/` — this README included — is scanned by the gate, so it
must not quote real-shaped values. `scripts/scan_pii.sh --self-test` fails
when an unexpected file appears here, and scans the two fixture directories
on purpose.
