# Outside libraries and their Blood counterparts

TrafficKit uses only Blood. These are libraries that already exist outside Blood and the part of
the job they would do; each is mirrored in Blood rather than imported.

| Outside library | Language | What it does | Blood counterpart here |
|---|---|---|---|
| curl_cffi (vendored in `vendors/curl_cffi`) | Python + C | Browser TLS/HTTP2 impersonation, header order, browser targets | `src/tls`, `src/h2`, `src/http/browser.blood`; targets mirrored from `requests/impersonate.py` |
| curl-impersonate | C patches | TLS ClientHello / ALPN / HTTP2 settings per browser | `src/tls/tls.blood`, `src/h2/h2.blood` |
| browserforge / apify fingerprint-suite | TypeScript | Generates browser headers and fingerprints from Bayesian networks | `src/fingerprint/catalog.blood` templates + `src/profile` variation |
| intoli/user-agents or UA datasets | JSON/JS | Large lists of user agents | `fingerprint` store + `--from` merge |
| tls-client (bogdanfinn) | Go | JA3 presets | `src/tls` profiles + JA3/JA4 digests |
| robots.txt parsers | many | Crawl permission | Not implemented yet; listed as a gap in `schema.yaml` |
| HPACK libraries (nghttp2) | C | Header compression | Minimal literal HPACK in `src/h2/h2.blood` (no Huffman) |
| net/http clients | Go / Python | Socket + TLS + HTTP | Blood `pkg/http` for live fetch; custom ClientHello wiring is still a gap |

Where the Blood code differs on purpose (JA4 hashing input, no Huffman, simplified HTTP/1.1
live path), the difference is named in the relevant doc rather than hidden.
