# hpack-server

A minimal HTTPS/2 server that logs the **raw HPACK header block** before anything
decodes it, and derives an HPACK *policy* fingerprint from what it sees.

RFC 7541 lets an encoder represent the same header several different ways. Which
one it picks is an implementation choice, and the choices differ between browser
engines and between HTTP/2 libraries. Those bytes are normally invisible:

- **MITM proxies decode and re-encode HPACK**, so Charles, mitmproxy and friends
  show you the proxy's representation, not the client's.
- **DevTools sorts headers alphabetically** and shows them decoded.
- HPACK is **per-hop**, so a CDN or corporate middlebox presents its own policy.

The only way to see a client's real representation is to be the TLS endpoint.
That is all this is for.

## What it is not

Not a real HTTP/2 server. No HTTP semantics, no `CONTINUATION` reassembly beyond
measuring where the split happened, no proper flow control beyond enough to let
an upload finish. It exists to make a client send `HEADERS` and to write down
exactly what arrived.

## Quick start

```sh
go build -o hpack-server .
./hpack-server 192.168.1.50          # SAN covers localhost, 127.0.0.1 and this IP
```

Then point a client at `https://<ip>:8443/anything`. Use a **non-root path**,
`:path: /` is an exact static-table match and hides most of the signal.

It generates a self-signed CA-capable cert on first run (`server-ca.crt` /
`server-key.pem`) and reuses it afterwards, so a device only has to trust it once.
Delete both files to regenerate.

### Flags

| flag | effect |
| --- | --- |
| `bigframes` | advertise `SETTINGS_MAX_FRAME_SIZE = 1048576` |
| `bigtable` | advertise `HEADER_TABLE_SIZE = 65536` instead of 8192 |
| `smalltable` | advertise `HEADER_TABLE_SIZE = 2048` |
| `zerotable` | advertise `HEADER_TABLE_SIZE = 0` |
| `sizedance` | after request 2, drop the table to 0 then restore it (RFC 7541 §4.2) |
| `nopri` | advertise `SETTINGS_NO_RFC7540_PRIORITIES = 1` (RFC 9218) |

Anything not recognised is treated as an IP to add to the certificate's SAN.

### Reading a saved capture

```sh
./hpack-server -replay testdata/chromium-159.log   # score it
./hpack-server -dump   testdata/chromium-159.log   # per-field representations
```

`testdata/` holds a capture per client, so you can see the output without running
anything. See `testdata/README.md` for the full set.

```
$ ./hpack-server -replay testdata/gecko-142.log
CONN 1   fp h2e1_llynapy_t  (tier 3)  Gecko
CONN 1   budgets ix=0.50..0.50 tbl=8192/8192 hs=-
CONN 1   Gecko baseline ix=0.50(source) data=16000(wire) hs=16384(wire) cookie=<20(source)

$ ./hpack-server -replay testdata/client1.log
CONN 1   fp h2e1_llynapy_t  (tier 3)  Gecko VECTOR, NOT Gecko -- indexed 10037, over the 0.50 bound of 4096
```

## The fingerprint

Format is `h2e1_<policy vector>_<table size response>`. Positions not observed
stay `-`; the tool never guesses one.

| # | axis | values |
| --- | --- | --- |
| 1 | exact name+value match → indexed? | `i` indexed / `l` literal |
| 2 | name-only fallback with duplicates | `f` first / `l` last |
| 3 | incrementally index `:method`? | `y` / `n` |
| 4 | incrementally index `:path`? | `y` / `n` |
| 5 | Huffman policy | `s` strictly shorter / `e` equal-or-shorter / `a` always |
| 6 | PRIORITY flag on HEADERS | `p` / `n` |
| 7 | Never Indexed for `authorization`? | `y` / `n` |

Axis 1 is deliberately scoped to `:path`. Gecko indexes `:method: GET` but
refuses to index `:path: /`, both of which are exact matches, so a global
reading of axis 1 makes it self-contradictory.

Axis 5 needs care. A tie, a value whose Huffman form is exactly as long as its
raw form, sent **raw** proves strictly-shorter outright. A tie sent
**compressed** is ambiguous between equal-or-shorter and always, so the tool
records `e` tentatively and treats it as compatible with `a` until a value that
Huffman makes *longer* resolves it. `clients/` sends `{}{}{}{}{}{}` for exactly
this reason.

Axis 6 is not an encoder property, there is no priority logic in an HPACK
encoder. It comes from the HTTP/2 session layer and is included because it is
free and it discriminates.

### Tiers

What an observer can fill depends on its access.

| tier | access | fills |
| --- | --- | --- |
| 0 | one sub-path request, passive | 2, 4, 5, 6 |
| 1 | + a root-path request | adds 1 |
| 2 | + your own `SETTINGS` | adds the table-size response |
| 3 | + page control, elicited method | adds 3, 7 |

The tool prints the tier it reached and a ladder of what each tier would have
recorded off the same traffic.

## Probe clients

See [`clients/README.md`](clients/README.md). Browsers are driven through the
page the server serves; libraries get their own small scripts.

## Security notes

- `server-key.pem` is a **private key** and `server-keys.log` holds **TLS session
  secrets** in `SSLKEYLOGFILE` format. Both are gitignored. Anyone holding the
  latter can decrypt every capture taken while it was being written.
- The certificate is self-signed and marked `IsCA` so mobile devices will accept
  it once trusted. Remove that trust when you are done.
- Do not expose this on a public interface. It parses attacker-controlled frames
  with no hardening whatsoever.

## Requirements

Go 1.26+ (`golang.org/x/net v0.65.0` requires it). No cgo.
