# Live verification - 30 Dec 2026

Target: `https://example.com/` (Vietnam, `/vi` pages). Owner permission assumed from the task request.

## What ran

- `traffickit fingerprints --synth --count 48` rewrote the local SQLite store with fingerprint templates for 17 countries, including VN (`vi-VN`, `UTC`, `www.google.com.vn`).
- `traffickit plan https://example.com --sitemap https://example.com/sitemap.xml --prefix /vi --country VN --count 10 --hours 1 --brief`
  - Fetched the live sitemap; kept the 10 `/vi` URLs.
  - Read live `robots.txt`: 10 allowed, 0 disallowed.
  - Read live page HTML for all 10 URLs and built search queries from page metadata (h1, og:title, title, description). Example: `Massage & spa tại Đà Nẵng`.
  - Stored plan `plan-example-1` in `data/traffickit.db`.
  - Referer format: `https://www.google.com.vn/search?q=...&sourceid=chrome&ie=UTF-8&hl=vi`; landing has no UTM tags.
- `traffickit crawl latest --live --limit 10`
  - Sent 10 GET requests over the Blood TLS 1.3 + HTTP/2 client (`http.H2Socket`, ALPN `h2`), with browser headers from the profile and per-visit in-memory cookies.
  - Used the Myuri dwell timing from each visit's stored behaviour timeline (5.1 s to 41.9 s).
  - Results: all 10 visits returned HTTP 200 (`h2`), including `https://example.com/vi`.

## Evidence

```
#1 200 h2 https://example.com/vi/treatments/herbal-compress-massage (dwell 5106ms)
#2 200 h2 https://example.com/vi/brand-kit/studio (dwell 33951ms)
#3 200 h2 https://example.com/vi/faq (dwell 12698ms)
#4 200 h2 https://example.com/vi/brand-kit (dwell 24759ms)
#5 200 h2 https://example.com/vi/treatments (dwell 8500ms)
#6 200 h2 https://example.com/vi/dat-lich (dwell 12985ms)
#7 200 h2 https://example.com/vi/treatments/hot-stone-massage (dwell 15901ms)
#8 200 h2 https://example.com/vi/treatments/foot-reflexology (dwell 41899ms)
#9 200 h2 https://example.com/vi (dwell 7918ms)
#10 200 h2 https://example.com/vi/treatments/thai-massage (dwell 21551ms)
sent 10 of 10 visits over HTTP/2 + TLS 1.3; state saved in data/traffickit.db
```

Stored visit state: `ok`, status `200`, note `h2 tls13 dwell=...ms steps=... pages=1 cookies=...`.

## Second live run - plan `plan-example-2` (2 visits)

```
page metadata queries: 10
plan ... seed 42
#1 firefox/windows/desktop/VN -> https://example.com/vi/brand-kit
   query source: metadata
#2 safari/ios/mobile/VN -> https://example.com/vi/treatments/herbal-compress-massage
   query source: metadata
exit geo: 0.0.0.0 VN UTC
#1 200 h2 https://example.com/vi/brand-kit (+4 same-host pages, dwell 21401ms)
#2 200 h2 https://example.com/vi/treatments/herbal-compress-massage (+3 same-host pages, dwell 6304ms)
sent 2 of 2 visits over HTTP/2 + TLS 1.3; state saved in data/traffickit.db
```

This run also verified persistent `sessions`/`cookies`/`session_events`, transport fields
(`http_version`, `transport`, `ip_geo`), query source storage, body decoding (`gzip`/`br`/
`zstd`) with same-host link following, and the exit geo check.

## Not yet live-verified or blocked

- The profile ClientHello (`src/tls/tls.blood`) is still a model, not the handshake on the
  wire; the live path uses Blood `pkg/tls`'s own ClientHello and ALPN `h2`. Blood `pkg/tls`
  keeps `client_hello`/`HelloPlan` private and exposes no custom cipher/extension config.
- The HPACK policy encoder (`src/h2/hpack.blood`) is not on the wire; Blood's HTTP/2 client
  encodes headers itself.
- No CONNECT/sticky proxy. `http.H2Socket.connect` dials its own socket and cannot accept an
  established stream. Blood open issues #12822 (forward-proxy and stream/poller APIs) and
  #495 (HTTP/SOCKS5 proxy support) block this on public APIs.
- `Retry-After` parsing, per-IP rate budget, `plans.robots_rules` storage and follow-up
  robots filtering in `do_crawl` are still open.
- Deflate body decoding is not wired; Myuri timeline is timing only (GET-only, no DOM/JS).
- Blood issue #10767 (move `TrustStore.system()` to `tls.io`) is open; trust roots work here
  through `http.Client.Host` / `std.sys.TlsRoots`.
