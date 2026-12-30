# `live_get`: evidence and limits

[Module](__research__.md) · [Plan](../../../plans/src/http/live_get.md) · [Source](../../../src/http/live.blood)

## Evidence

- Live run 30 Dec 2026 on `example.com`, plan `plan-example-2`:
  - exit geo: `0.0.0.0 VN UTC`;
  - two visits returned `200 h2`; visit 1 followed 4 same-host pages, visit 2 followed 3;
  - decoded bodies came from gzip, br or zstd via `std.compress` / `brotli`.
- Earlier full run `plan-example-1`: 10/10 `/vi` pages returned `200 h2`.
- Blood `http.H2Socket.connect` requires `http.HostLookup` in `needs`; `std.sys.Host` (inside `http.Client.Host`) supplies `Net`, `Poll`, `Clock`, `Random`, `TlsRoots`.
- Body decoders: `std.compress.gzip.decompress`, `brotli.decompress`, `std.compress.zstd.decompress` (4 MiB cap).

## Limits and trust boundary

- The wire ClientHello is Blood `pkg/tls`, not `src/tls/tls.blood` or `encode_hello`.
- HPACK on the wire is Blood `pkg/http`'s encoder, not `src/h2/hpack.blood` policy encoder (issue #1 remains open on wire proof).
- No CONNECT proxy path: Blood issue #12822 (no public H2Socket over established stream/poller or forward-proxy API) and issue #495 (HTTP/SOCKS proxy support) are open.
- Deflate decoding is not wired; `gzip`, `br`, `zstd` are.
- Certificate verification is Blood `tls.TrustStore.system()` with no bypass flag.
