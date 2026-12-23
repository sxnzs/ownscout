# Differences from the Go reference

The port reproduces both trace corpora and replays clean under
`spec/parity/fuzz.py`. These differences are known and deliberate:

- **Arguments that are not valid UTF-8 are refused.** The program prints
  `error: arguments must be valid UTF-8` and exits 2. Go accepts any bytes. A
  Blood `str` is always valid UTF-8, and replacing the bad bytes could name a
  different file.
- **`context` and `collect` do not run.** They appear in the help text and parse
  their flags, then exit 2 with `command is not available in this port`. They
  are outside the port contract (`ports/README.md`).

Symbolic links whose target is not valid UTF-8 are read with the bad bytes
replaced, so such a path fails to resolve where Go would follow it.

## Build and test

```bash
cd ports/blood
blood build -o out/ownscout
blood test
```
