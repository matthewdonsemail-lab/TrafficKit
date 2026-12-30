# The curl_cffi variant written in Blood

Goal: a browser-impersonation client in Blood, following the logic in `vendors/curl_cffi`, with
no C curl, no Python binding, no OpenSSL call. What exists now:

| Piece | File | Notes |
|---|---|---|
| TLS profiles | `src/tls/tls.blood` | Cipher suites, extensions, groups, point formats, ALPN, HTTP/2 SETTINGS and window per target: chrome154, chrome152_macos, chrome131_android, edge101, safari270, safari270_ios, firefox160. Chromium profiles set GREASE. |
| ClientHello builder | `src/tls/tls.blood` `client_hello` | Builds a TLS 1.3 ClientHello handshake message: version, random and session id from keyed BLAKE3, cipher list, SNI, supported groups, point formats, signature algorithms, ALPN, status request, SCT, EMS, renegotiation info, key share (x25519, derived from seed), psk modes, supported versions, compress_certificate, ALPN settings, padding, unknown/GREASE extensions in profile order. |
| JA3 | `src/tls/tls.blood` | JA3 string and MD5 hex digest, GREASE excluded, same format as curl_cffi / Salesforce JA3. |
| JA4-style | `src/tls/tls.blood` | `t13d<ciphers><exts><alpn>_<cipher hash>_<ext hash>` shape following FoxIO JA4. It hashes this builder's own sorted lists, so it is a **TrafficKit variant**, not byte-identical to JA4+. |
| HTTP/2 preface | `src/h2/h2.blood` | `PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n`, SETTINGS frame with 6 pairs, WINDOW_UPDATE, optional PRIORITY frames (helper only; `build_request` sends none, as modern browsers do), plus generic frame helpers. |
| HPACK tables | `src/h2/hpack_tables.blood` | RFC 7541 static table (61 entries) and Huffman code (257 symbols), generated from the RFC text. |
| HPACK policy encoder | `src/h2/hpack.blood`, `src/h2/types.blood` | Per-engine policies from the h2e1 research (`DOCS/research/SCRAPING_ENTHUSIASTS.md`): Chromium `ifnnspn`, Gecko `llynapy`, WebKit `ifynsny`, nghttp2/curl_cffi `ifynspy`. Exact-match handling, first/last duplicate static names, `:method` dynamic index walk, Huffman tie rule (strictly shorter vs always), never-indexed `authorization` and cookies under 20 bytes, indexing size bound, table offer response and size update, dynamic table eviction. Header order is preserved; `encode_headers` uses Chromium. |
| Header order + hints | `src/http/browser.blood` | Per-browser header order from the fingerprint, Sec-CH-UA client hints for Chromium, Sec-Fetch-* and Referer, full HTTP/1.1 request text/bytes, HTTP/2 header list with per-engine pseudo-header order (`m,a,s,p` / `m,p,a,s` / `m,s,a,p`), HPACK block hex and `hpack_fingerprint`. |

## What is not wired yet

- **Socket transport.** Live `crawl --live` uses Blood's `pkg/http` (`http.Client.get`) with
  the browser headers. It does not yet send the custom ClientHello bytes from `client_hello`
  over a socket, so the TLS fingerprint of a live request is `pkg/http`'s, not the profile's.
  Wiring it needs a raw TCP connect (`std.sys.Net`) + a TLS 1.3 handshake built on `std.crypto`
  (HKDF, AES-GCM/ChaCha20-Poly1305, X25519), which Blood's `pkg/tls` already implements in Blood;
  the next step is a profile-aware ClientHello config in that layer.
- HTTP/2 transport: the preface and header block are built and tested, but live requests go
  through `pkg/http`'s HTTP/1.1 fetch path. Header blocks are emitted in one HEADERS frame, so
  the policy's header-block split cap and DATA frame cap are stored but not applied yet.
- HTTP/3/QUIC, certificate verification variations, cookie jars, redirects and retries per
  profile are not ported.
- Real TLS handshakes also need TLS 1.3 certificate verification and key schedule work; that is
  a large next step, not a small patch.

## Honest safety note

Blood's documentation marks its TLS and cryptography as early pre-alpha and unaudited. This
builder is for testing and planning; do not treat it as production-grade security software.
