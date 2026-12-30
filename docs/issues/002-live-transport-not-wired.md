# Live crawl sends HTTP/1.1 headers only; TLS, HTTP/2 and HPACK are not on the wire

## Summary

`traffickit crawl --live` loads visits from SQLite, builds browser headers, and calls
`http.Client.get(v.landing, http.RequestOptions { headers })`. It does not use the TLS
ClientHello models (`src/tls`), the HTTP/2 preface, SETTINGS and HPACK block
(`src/h2`, `src/http/browser.blood::build_request`) or the per-browser request object. The
transport is whatever the Blood HTTP client opens, so the fingerprint layers TrafficKit
models are not sent to the target site. This is the largest gap between the plan in the
database and the traffic the site sees.

## Direct sources (Scraping Enthusiasts)

- Discord message, Akintouch, 3 Jul 2026,
  [`1522676480860094636`](https://discord.com/channels/737009125862408274/830411981961691136/1522676480860094636):
  > the http/1.1 thing is what's actually killing you. akamai wants http/2 and your proxy's
  > dropping it down to 1.1, so you're flagged before your fingerprint even gets looked at.
  > you want a proxy that connect-tunnels so the browser keeps its own tls + http...
- Discord message, Akintouch, 3 Jul 2026,
  [`1522744300910415912`](https://discord.com/channels/737009125862408274/830411981961691136/1522744300910415912):
  > patchright just patches the automation stuff, it doesn't touch the tls/http2 or engine
  > fingerprint that akamai's actually reading.
- Discord message, roach, 19 Nov 2026,
  [`1572788167856361597`](https://discord.com/channels/737009125862408274/830411981961691136/1572788167856361597):
  "Most of them stop at the TLS fingerprint and leave the rest to you." The request profile
  must supply TLS hello, header order, cookies, redirects, HTTP/2 and HTTP/3 together.
- Discord message, R. Hendrvxx, 20 Dec 2026,
  [`1584010608586793023`](https://discord.com/channels/737009125862408274/830411981961691136/1584010608586793023):
  TLS and HTTP/2 hashes all matched Chrome and the request still got 403 until the HPACK
  layer matched.

## What is missing in the code

1. `src/app/main.blood::do_crawl` calls `http.Client.get`; `build_request` is only used by
   unit tests and is never passed to a socket.
2. The TLS ClientHello model (`src/tls`), JA3/JA4 digest and ALPN are generated for `tls`
   CLI output only. No socket uses them.
3. `h2_headers_for` in `src/http/browser.blood` copies every browser header into the HTTP/2
   header list, including `connection: keep-alive`. RFC 9113 §8.2.2 forbids connection-specific
   fields in HTTP/2; `te` is the only exception (with value `trailers`). The builder needs a
   filter before a real encoder is wired.
4. `accept-encoding` is fixed to `gzip, deflate, br, zstd` for every browser profile, including
   profiles whose browser version may not advertise zstd.
5. No proxy layer. A proxy that terminates or downshifts HTTP/2 defeats the identity; use a
   CONNECT tunnel that forwards bytes and keeps the connection fingerprint.

## Acceptance

- [ ] A Blood transport that sends the policy-specific TLS ClientHello, HTTP/2 preface,
      SETTINGS, WINDOW_UPDATE and HPACK block for the visit's fingerprint.
- [ ] A CONNECT-tunnel proxy path that does not rewrite HTTP/2 to HTTP/1.1.
- [ ] Strip connection-specific headers from H2 header lists (`connection`, keep-alive
      fields, `transfer-encoding`, `upgrade`, `proxy-connection`, `host` handled as
      `:authority`) and keep pseudo-header order per engine.
- [ ] Per-browser `accept-encoding` and header sets that match the fingerprint version.
- [ ] Replay a generated block with `REGeneral/hpack-server` and compare the h2e1 vector.
- [ ] Live crawl records whether the request was sent over HTTP/1.1 or HTTP/2 and stores the
      transport in `visits`/`runs`.

---

Filed: https://github.com/matthewdonsemail-lab/TrafficKit/issues/2
