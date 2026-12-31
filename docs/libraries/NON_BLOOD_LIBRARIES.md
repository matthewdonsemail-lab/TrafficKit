# Outside libraries and their Blood counterparts

TrafficKit uses only Blood. These are libraries that already exist outside Blood and the part of
the job they would do; each is mirrored in Blood rather than imported. Research notes, Discord
threads and licences are in `docs/research/SCRAPING_ENTHUSIASTS.md`; vendored reference clones
and commits are listed in `vendors/README.md`.

| Outside library | Language | Vendored | What it does | Blood counterpart here |
|---|---|---|---|---|
| curl_cffi | Python + C | `vendors/curl_cffi` | Browser TLS/HTTP2 impersonation, header order, browser targets | `src/tls`, `src/h2`, `src/http/browser.blood`; targets mirrored from `requests/impersonate.py`; its nghttp2 HPACK policy is `nghttp2()` in `src/h2/hpack.blood` |
| curl-impersonate | C patches | no (reference only) | TLS ClientHello / ALPN / HTTP2 settings per browser | `src/tls/tls.blood`, `src/h2/h2.blood` |
| browserforge | Python + TypeScript | `vendors/browserforge` | Generates browser headers, client hints and fingerprints from Bayesian networks | `src/fingerprint/catalog.blood` templates + `src/profile` variation; `src/http/browser.blood` header and `sec-ch-ua*` values |
| apify/fingerprint-suite | TypeScript | no | Same family of header/fingerprint generation | same as browserforge |
| python-hpack | Python | `vendors/python-hpack` | Pure-Python HPACK encoder/decoder with RFC 7541 test vectors | `src/h2/hpack_tables.blood`, `src/h2/hpack.blood`; issue 1 policy proofs and `HpackPath.model` |
| hpack-server (`REGeneral/hpack-server`) | Go | `vendors/hpack-server` (no licence file; reference only) | Minimal HTTPS/2 server that logs raw HPACK blocks and prints the h2e1 policy fingerprint, budgets and mimic warnings | Spec and measurements adapted into `src/h2/hpack.blood`, `src/h2/hpack_tables.blood`, `src/h2/types.blood`; `docs/SPEC.md` and `testdata/` are the reference for issue 1 |
| nghttp2 / Python `h2` / Go `x/net` HPACK | C / Python / Go | no | Header compression; each has its own indexing policy | `src/h2/hpack_tables.blood` (RFC 7541 static + Huffman tables) and `src/h2/hpack.blood` (Chromium, Gecko, WebKit, nghttp2 policies; dynamic table; 20-byte cookie threshold; indexing bounds; table offer response) |
| mimicry (`roachadam/mimicry`) | Go, Python, Node | `vendors/mimicry` (MIT) | Browser-grade HTTP client: TLS hello, header order, `sec-fetch-*`, cookies, HTTP/2 and HTTP/3, 21 profiles from real browser captures, request-kind selector (page load, fetch, XHR, image), saved sessions, proxies | `src/http/browser.blood` (header order, Sec-Fetch, Referer, same-origin follow-up headers, H2 connection-header filter, version-matched `accept-encoding`), `src/app/main.blood` (per-visit cookie jar, same-host follow-up pages), `src/tls`, `src/h2`; request-kind templates, proxy layer and client-hint store remain open (issues 2, 3) |
| httpcloak (`sardanioss/httpcloak`) | Go (+ bindings) | `vendors/httpcloak` (MIT) | HTTP client with browser TLS/HTTP2 fingerprint and wire-level modification | Not ported; request-first reference for issue 2 (TLS + H2 transport) |
| tls-client (`bogdanfinn/tls-client`) | Go | `vendors/tls-client` (BSD-3-Clause) | JA3 presets and browser profiles on fhttp | `src/tls` profiles + JA3/JA4 digests. Its fhttp base carries the `:path` HPACK mismatch (index 5, incremental indexing) that h2e1 detects; issue 1 |
| fhttp (bogdanfinn / kernel fork) | Go | via `vendors/tls-client` | Low-level HTTP client with header order | Reference for the `:path` bug and the PR fixes (`IndexingPolicy`, `MaxDataFrameSize`); no Go in TrafficKit |
| fortress (`tiliondev/fortress`) | Python + Chromium | `vendors/fortress` (custom licence) | Recompiled Chromium stealth engine | Reference for the browser path and TLS/H2 coherence in issue 2; no Blood counterpart yet |
| hrequests (`daijro/hrequests`) | Python | `vendors/hrequests` (MIT) | Sessions, cookie jar, proxy mixin, TLS client wrapper | `src/app/main.blood` uses Blood `http.Client.Cookies` with one jar per visit; proxy affinity and persisted session state remain open (issue 3) |
| azuretls-client (`Noooste/azuretls-client`) | Go | `vendors/azuretls-client` (MIT) | Ordered headers, pseudo-header defaults, cookie jar, proxy/session setup, TLS/H2 presets | Ordered headers in `src/http/browser.blood`; `http.Client.Cookies` jar and follow-up pages in `src/app/main.blood`; TLS/H2 transport and proxy setup remain open (issues 2, 3) |
| refraction-networking/utls | Go | no | Low-level ClientHello control for mimicry | Reference for the TLS ClientHello model in `src/tls`; not ported to a socket yet (issue 2) |
| Myuri (`JWriter20/Myuri`) | Python + TypeScript | `vendors/myuri` (LGPL-3.0) | Driver-agnostic human-like browser behaviour: recorded cursor paths (cursory), clicks, notched/macOS wheel scrolling, Markov typing, seeded behavioural profile | `src/behaviour/` ports the seeded RNG, trait profile, click timings, wheel model (exact Myuri vectors), analytic cursor stroke and a simplified typing rhythm; each planned visit stores the timeline in `visits.behaviour` (issue 5). Full recorded trajectories (`cursory`) and the full Markov typer remain open. |
| intoli/user-agents or UA datasets | JSON/JS | no | Large lists of user agents | `fingerprint` store + `--from` merge |
| robots.txt parsers | many | no | Crawl permission | Hand-written in `src/crawl/crawl.blood` (`robots_allows`); `plan` uses it, `crawl --live` follow-ups do not |
| net/http clients | Go / Python | no | Socket + TLS + HTTP | Blood `pkg/http` for live fetch; custom ClientHello wiring is still a gap |

Where the Blood code differs on purpose (JA4 hashing input, simplified HTTP/1.1 live path,
no frame-level header block splitting yet), the difference is named in the relevant doc
rather than hidden.
