# e164

CLI engine for working with E.164 telephone numbers: normalizing messy
input (spaces, dots, dashes, parentheses, optional leading `+`) into canonical
`+<digits>` form, identifying the country from the dial code, and rendering
the number as E.164, an RFC 3966 `tel:` URI, or a grouped national format.

Accepts 7-15 digits after the `+` (E.164 maximum). Offline, pure standard
library, no network calls. The embedded country table is a small illustrative
subset and is not a complete ITU assignment.

## Build

```text
go build ./...
```

## Test

```text
go test ./...
```
