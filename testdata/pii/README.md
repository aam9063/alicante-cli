# Testdata PII fixtures (QA-01)

Synthetic, invented data only: these files prove that `scripts/scan_pii.sh`
catches real-shaped DNI/NIE/phone/email values and stays silent on the scrubbed
placeholders. They must never contain a real document, name or address.

- `bad/`: valid-shaped but invented values; the scanner must fire on each.
- `scrubbed/`: the placeholder shapes `make fixtures-scrub` writes
  (`[[DNI_OCULTO]]`, `[[NIE_OCULTO]]`, `[[TELEFONO_OCULTO]]`,
  `[[CORREO_OCULTO]]`, `XXXXXXXX`, `000000000`); the scanner must stay silent.

The default scan excludes this directory; `scripts/scan_pii.sh --self-test`
scans it on purpose.
