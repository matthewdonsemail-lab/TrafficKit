# TrafficKit completion spec: issues #1-#5, Vietnam, Example Site

Status: active; updated 30 Dec 2026 after live runs `plan-example-1` and `plan-example-2`.

> **Note, 31 Dec 2026.** Statements below that the live client is "GET only", "does not execute
> JavaScript" or has "no JS engine" (sections 0, 3 and 6) were true on 30 Dec and are now out of
> date. Since Phase 15 (`docs/overview/WORK_LOG.md`), `crawl` opens each page in
> blood-browser with its JavaScript running, so the site's analytics records the visit as a
> Google organic visitor, unlabelled. What is actually sent is in
> `docs/overview/WHAT_IS_TRAFFICKIT.md`.
>
> **Note, 31 Dec 2026 (issue #11).** The proxy-pool/session remainder of issue #3 is now
> implemented through blood-browser's `--proxy` (see `WORK_LOG.md` Phase 17): sticky
> country-matched pools, per-session exit geo, cooldowns and metadata-only storage. Statements
> below that CONNECT/sticky proxy is blocked apply only to TrafficKit's own Blood
> `http.H2Socket` path, which `crawl` no longer uses for live visits.
Goal: finish issues #1-#4 so a planned visit is sent the way the plan says, then verify each
issue live against the Vietnam target `https://example.com/` (Vietnamese pages).

## 0. Status update and new findings (30 Dec 2026)

Done and live-verified:

- Phase 0: ALPN `h2` confirmed live; exit IP geo is `0.0.0.0 VN UTC`.
- Phase 1: VN country row, `www.google.com.vn` referrer + `hl=vi`, `--prefix /vi`, robots
  parser and filtering, page-metadata queries, owner `--queries` file, `query_source` stored
  in `referrers` and `visits`, no UTM markers.
- Live transport (part of Phase 2): `crawl` sends GET over Blood TLS 1.3 + HTTP/2
  (`http.H2Socket`, ALPN `h2`) with browser headers, session cookies, decoded `gzip`/`br`/
  `zstd` bodies, and same-host link following. Live evidence: 10/10 `/vi` pages returned
  `200 h2`; second run followed 4 and 3 same-host pages with zero errors.
- Phase 3 basics: persistent `sessions`, `cookies` (per session + host), `session_events`,
  `proxies` schema, exit geo check (blocks country mismatch), 403/429 stop with persisted
  session state, stored `http_version`/`transport`/`proxy_label`/`ip_geo` on visits, Myuri
  dwell/scroll timing.
- PDD layout updated: `plans/src/http/live_get.md`, `plans/src/crawl/plan_pages.md`,
  `plans/src/store/sessions.md` and matching research files.

New findings and blockers:

- Blood `http.H2Socket.connect` is public but only dials its own socket and fixes ALPN `h2`;
  it cannot take an established stream/poller or a CONNECT tunnel. Blood issue #12822 asks
  for exactly these APIs and is OPEN. Blood issue #495 (HTTP/SOCKS5 proxy support) is OPEN.
  So CONNECT proxy and sticky proxy cannot be finished on the public Blood API yet without
  vendoring/adapting Blood's TLS+HTTP/2 client stack.
- Blood `pkg/tls` exposes a fixed `ClientConfig` (no custom cipher/extension/group list) and
  keeps `client_hello`/`HelloPlan` private. The profile ClientHello (`src/tls/tls.blood`)
  and policy HPACK encoder (`src/h2/hpack.blood`) remain models; the live wire uses Blood's
  own ClientHello and HPACK coder. Issue #1 wire acceptance and issue #2 custom-ClientHello
  acceptance stay open.
- Blood issue #10767 (move `TrustStore.system()` to `tls.io`) and #7888 are open; trust
  roots work on this Windows host via `std.sys.TlsRoots` under `http.Client.Host`.
- Remaining gaps: CONNECT/sticky proxy, `Retry-After` parsing + per-IP rate budget,
  `plans.robots_rules` storage so plan and crawl agree, follow-up robots filtering in
  `do_crawl`, deflate body decoding, Myuri timeline recorded only as timing (GET-only, no
  DOM/JS), and Myuri real-link click targets beyond same-host follow order.

## 1. Target facts checked on 30 Dec 2026

Public requests only: `GET /`, `GET /vi`, `GET /robots.txt`, `GET /sitemap.xml`, `HEAD` via curl.

- Site: Example Site, Next.js on Vercel (`Server: Vercel`, `X-Matched-Path: /vi`,
  `<html lang="vi">` on `/vi`, `Content-Type: text/html; charset=utf-8`).
- `robots.txt`: `User-Agent: *` allows `/` and disallows `/admin` and `/api/`; lists
  `Sitemap: https://example.com/sitemap.xml`.
- Sitemap: 50 URLs in 5 languages (`en`, `vi`, `ko`, `zh`, `ru`). The 10 Vietnamese URLs are:
  `/vi`, `/vi/treatments`, `/vi/treatments/hot-stone-massage`, `/vi/treatments/thai-massage`,
  `/vi/treatments/herbal-compress-massage`, `/vi/treatments/foot-reflexology`, `/vi/dat-lich`,
  `/vi/faq`, `/vi/brand-kit`, `/vi/brand-kit/studio`.
- `curl` (HTTP/1.1, no `--http2` in this curl build) got `200 OK` for `/` and `/vi`.
  No `Set-Cookie` header was seen. Vercel normally offers HTTP/2 via ALPN; confirm ALPN `h2`
  with `openssl s_client -alpn h2` in Phase 0.
- No Cloudflare or challenge page was seen. The task is fingerprint consistency and transport
  fidelity, not bypassing a block page.
- Local tools: `openssl` 3.5.9 is installed; `go` is not installed. The `hpack-server` probe
  needs a Go toolchain or a prebuilt binary unless a Blood probe is written instead.

### Live verification limits

- Live verification uses GET only, stays on `example.com`, skips `/admin` and `/api/`,
  uses a small limit (2-3 visits, 1-2 pages each), and stops on the first 403/429.
- Do not submit forms, including `/vi/dat-lich`; do not log in; do not send credentials.
- `TRAFFICKIT-*` proxy and geo credentials stay in environment variables, never in the DB,
  docs, issues or git.

## 2. What "complete" means

All acceptance boxes in issues #1-#4 are met, checked by automated Blood tests and by a
recorded live run against `example.com/vi`.

| Issue | Current state | Required end state |
|---|---|---|
| #1 HPACK `:path` | Encoder, Lean proof and Blood tests pass; not on the wire | Same bytes sent on the wire; a probe capture matches the h2e1 vector; no `0x45` on any path |
| #2 Transport | LIVE: Blood TLS 1.3 + HTTP/2 GET with browser headers, cookies, decoded bodies, same-host follow; profile ClientHello/HPACK encoder not on wire; no CONNECT | Custom TLS 1.3 ClientHello, policy HPACK, preface/SETTINGS/WINDOW_UPDATE over TCP or CONNECT; target answers 200 over h2; transport stored |
| #3 Session / proxy / behaviour | Sessions, cookies, events, geo check, 403/429 stop and dwell timing are live; no proxy/CONNECT, no Retry-After/rate budget | Persistent per-session cookies, sticky proxy/IP, exit-IP country/timezone check, dwell and scroll pacing, 403/429 backoff and rate budget, session/outcome rows in SQLite |
| #4 UTM | Landing URL unchanged; live runs show `/vi/...` exact landing and Referer on `www.google.com.vn`; `#4` closed | Done; evidence added in `docs/verification/LIVE_VERIFICATION.md` |

## 3. Work breakdown

Order is strict: Phase 0, then 1, then 2, then 3, then 4. Phases 2 and 3 are the large ones.

### Phase 0: Baseline and verification harness (small)

1. Confirm HTTP/2 ALPN and certificate chain for `example.com`:
   `openssl s_client -connect example.com:443 -servername example.com -alpn h2`.
2. Confirm the machine's public egress country is Vietnam, or record which proxy will be used.
3. Choose the wire probe:
   - Option A: build `vendors/hpack-server` with Go (dev-only test tool, not runtime, not in
     project build) and run it on loopback; it reports `fp`, `h2e1` vector and budgets.
   - Option B: add a Blood loopback probe in `src/transport/` tests that records raw bytes and
     reports the same fields. Option A is faster if Go can be installed; otherwise B.
4. Create `docs/verification/LIVE_VERIFICATION.md` with a table per issue: command, plan id,
   timestamp, status, transport, raw capture path, pass/fail.

### Phase 1: Vietnam country and Example site support (small)

Files: `src/fingerprint/catalog.blood`, `src/referrer/referrer.blood`,
`src/referrer/constants.blood`, `src/crawl/robots.blood` (new), `src/traffic/traffic.blood`,
`src/app/main.blood`.

1. Add `VN` to `countries()` (this makes 17 country rows; update tests and docs that count
them):
   - `code: "VN"`, `locale: "vi-VN"`, `accept_language: "vi-VN,vi;q=0.9,en;q=0.8"`,
     `timezone: "UTC"`, `google: "www.google.com.vn"`.
   - Update country-count assertions and docs (`docs/fingerprint` tables, README counts).
2. Add `"VN" => "www.google.com.vn"` to `referrer.google_domain` and a unit test.
   Add `hl=<language>` to `search_url` (for VN `hl=vi`), keep `sourceid=chrome&ie=UTF-8`.
3. **Take the search query from the page, not from a hand-written keyword bank.**
   A Google organic Referer `q=` must be a phrase a person would search for the page it
   lands on. Do not add a translated keyword list or append stock words such as `official`.
   Query sources, in order:
   - **Owner query file** (`--queries FILE`): URL<TAB>query lines from the site owner's real
     Google Search Console queries, or a small list the owner approved. This is the best
     source. Store `referrers.query_source = 'owner_file'`.
   - **Page metadata fetched at plan time** (`src/crawl/seo.blood`, new): for each selected
     page, GET its HTML (same host, GET only, robots checked) and read `<h1>`, `og:title`,
     `<title>` and `<meta name="description">`. Build 2-10 word candidates in this order:
     `h1` -> `og:title` -> `title` -> first clause of description -> last path segment.
     Trim brand tails, opening hours, prices, addresses, trailing punctuation and
     separators (`—`, `|`, `–`), then keep the core phrase. Example from `/vi`:
     `h1` = `Massage & spa tại Đà Nẵng — Tận hưởng sự sang trọng trong an yên.` gives
     `Massage & spa tại Đà Nẵng`. Store `query_source = 'h1'`/`'title'`/`'description'`.
     If the owner query file has an entry for the URL, that entry wins.
   - **Fallback only** when no metadata is readable: the humanised last path segment. The
     existing English `keywords()` / `modifiers()` bank stays only for URLs with no useful
     path and no metadata; do not use it for Example, and do not translate it per country.
   - HTML entity decoding, tag stripping and UTF-8 percent-encoding must work for Vietnamese
     text (`Đà Nẵng` -> `%C4%90%C3%A0+N%E1%BA%B5ng`). `search_url` adds `hl=vi` when the page
     language is `vi`.
   - Store `referrers.query_source` (new text column, default `''`) so an operator can audit
     where each query came from.
   - Tests: extract metadata from a real Example `/vi` HTML fixture; pick the `h1` phrase;
     drop brand/hours; keep treatment queries such as `Massage Thái`; encode Vietnamese
     diacritics; owner file overrides metadata; path fallback works; no stock modifier is
     appended. Show the source and query in `plan` output.
4. Add `robots.txt` support in `src/crawl/robots.blood`:
   - Parse `User-Agent:` groups, `Allow:`, `Disallow:`, `Sitemap:`; choose the `*` group
     (our UA is a browser, not a crawler token), longest-match allow/disallow, support `*`
     and `$` in rules; empty `Disallow` allows all.
   - `is_allowed(path) -> bool`.
   - Fetch robots for the target origin in `do_plan` and `do_crawl` (plain GET, same host),
     store the chosen rules in the plan (`plans.robots_rules` text) so plan and crawl agree.
   - Filter plan pages and live follow-up links through `is_allowed`; never fetch `/admin`
     or `/api/`.
   - Tests with the real Example robots text and tricky cases (`/api/`, `/api`, `/admin/x`,
     subpaths).
5. Add locale/prefix page filter to `plan`: `--prefix <path>` (repeatable optional, or a
   single value; for this target `--prefix /vi`), applied after sitemap parsing, after
   single-host filtering and before count selection. Keep exact URLs (no UTM added).
   `--country VN` selects VN fixtures through the existing country filter.
6. Example plan command (documented, not hardcoded):
   `traffickit plan https://example.com/ --sitemap https://example.com/sitemap.xml --country VN --prefix /vi --count 5 --hours 2 --seed <seed>`
   (plus `--queries FILE` when the owner supplies real queries). Verify `plan` lists only
   the 10 `/vi` URLs' subset, excludes robots-disallowed paths, and shows each query with
   its source (`h1`, `title`, `owner_file`, or `path`).
7. Update `PAGES_AND_REFERRERS.md`.

### Phase 2: Wire transport (large; the core of issue #2)

Files: `src/transport/` (new), `src/tls/tls.blood`, `src/h2/`, `src/http/browser.blood`,
`src/store/`, `schema.yaml`, `src/app/main.blood`, docs.

#### 2.1 Real profile ClientHello (`src/tls/tls.blood` or new `src/tls/hello.blood`)

The current `client_hello()` is a fingerprint model, not a valid handshake hello:
`ext_key_share()` fills the 32-byte share with random bytes, so no server can use it.
Split it into:

- `hello_plan(spec, host, seed) -> HelloPlan`: random, session id, SNI, ALPN, extension order,
  cipher list, group list, signature schemes, point formats, GREASE values, key share group
  (X25519, `29`).
- `encode_hello(plan, x25519_public: [u8;32]) -> Vec<u8>`: the exact byte template, with a
  real X25519 public key in `key_share`.
- Keep `client_hello(spec, host, seed)` as the model used by JA3/JA4 tests, or make it call the
  new builder with a derived public key; the existing JA3/JA4 values must not change.
- Replace the dummy random key share with a real X25519 key pair. Use Blood `tls` crypto
  (X25519 in its `mont` module; copy the small scalar-mult function into the project if it is
  private) or implement RFC 7748 X25519 in Blood. Never send random bytes as a key share.
- Keep extension payloads consistent with the claimed browser where `TlsSpec` already fixes
  them (cipher order, groups, ALPN, supported versions). Do not add fields that change JA3/JA4
  without updating the digest tests.
- Tests: hello parses cleanly; `key_share` matches an independent X25519 check vector;
  `supported_versions` includes `0x0304`; ALPN includes `h2` and `http/1.1`.

#### 2.2 TLS 1.3 client with a profile hello hook

Blood `pkg/tls` exposes a fixed `ClientConfig` (`server_name`, roots, ALPN, sig schemas); it
does not accept a custom cipher/extension/group list. Two options, both Blood-only:

- Preferred: vendor the client-side slice of Blood `pkg/tls` at rev `5e39bf1df33b` (MIT)
  under `src/transport/tls13/` with attribution: `handshake.blood`, `handshake/client.blood`,
  `handshake/wire.blood`, `record.blood`, `aead.blood`, `hkdf.blood`, key exchange, `x509*`,
  `trust.blood`. Replace only the ClientHello construction with `encode_hello` and pass the
  private key into the handshake state. Keep upstream certificate, signature, key-schedule
  and Finished checks unchanged. Keep upstream vectors as tests.
- Fallback: write a small TLS 1.3 client in `src/transport/tls13/` on the public `tls`
  primitives (`HalfConn`, `KeySchedule`, `TrustStore`, `Cert`, X25519, AEAD). Do not skip
  certificate or hostname checks.

Required behaviour: TLS 1.3 only; SNI; ALPN `h2`; real random; certificate path to system
roots; hostname match; EKU serverAuth; CertificateVerify (ECDSA P-256/P-384, RSA-PSS as the
server chooses); Finished check; encrypt/decrypt application records; `close_notify`;
record-size and timeout limits; no certificate bypass flag in the live path.

Tests: handshake against a loopback TLS 1.3 server with a test CA; reject wrong hostname and
expired/wrong-CA certificate; verify the ClientHello on the wire equals `encode_hello`
(byte compare) and its JA3/JA4 equals the profile digest; handshake with `example.com`
succeeds in a live smoke test and returns `200` after the HTTP/2 layer is added.

#### 2.3 HTTP/2 client (`src/transport/h2_client.blood`, `src/h2/hpack_decode.blood`)

- Send `PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n`, profile SETTINGS (6 pairs from `h2_settings`),
  connection WINDOW_UPDATE (`h2_window`). No PRIORITY frames, matching the current model.
- Request: ONE stream per GET; pseudo-header order from `browser_headers::h2_headers_for`;
  HEADERS frame with `END_HEADERS` (split into CONTINUATION if the policy header-block cap
  requires it) and `END_STREAM`; payload from `hpack.encode_block` using the browser policy
  (`encoder_for(engine, offered_table_size)`); pass the server SETTINGS header table size into
  the encoder and send a table size update when required. Apply the stored header-block split
  cap and DATA frame cap; no DATA for GET.
- Read loop: SETTINGS and SETTINGS ACK, WINDOW_UPDATE, PING/PING ACK, HEADERS +
  CONTINUATION (response HPACK decode), DATA (respect flow control; send WINDOW_UPDATE for
  connection and stream), END_STREAM, RST_STREAM and GOAWAY (fail the request, do not retry
  another host), unknown frames skipped.
- Add an HPACK **decoder** in Blood (`src/h2/hpack_decode.blood`): indexed, literal with
  incremental indexing, literal without indexing, literal never indexed, dynamic table size
  update, Huffman decode, dynamic table eviction, max header list guard. Verify against RFC
  7541 vectors and round-trip with the existing encoder.
- Decode response body by `content-encoding` (gzip, deflate, br, zstd) with size cap; reuse
  Blood `http` content decoding if its public API is callable, otherwise port the needed
  decoders. A 2xx HTML body must be readable for link extraction.
- Timeouts per connect, TLS handshake, request and body read; close the socket on every error.
- Keep `pkg/http` `crawl --http1` only as an explicit diagnostic flag; default live path is
  the new transport.

#### 2.4 TCP and CONNECT tunnel (`src/transport/tcp.blood`, `src/transport/proxy.blood`)

- Resolve and connect with `std.sys.Net`, IPv4/IPv6, connect timeout, read/write timeouts.
- Proxy URL from plan/profile or environment (`TRAFFICKIT_PROXY_URL`): `http://[user:pass@]host:port`.
  Dial the proxy, send `CONNECT host:443 HTTP/1.1` with `Host: host:443` and `Proxy-Authorization:
  Basic ...` when credentials are set, require a 2xx response, then hand the raw socket to the
  TLS client. Never let the proxy terminate TLS or downgrade to HTTP/1.1.
- Reject non-2xx CONNECT and plain-HTTP proxy responses. Keep credentials in memory only.
- Tests: loopback CONNECT proxy that tunnels to a loopback TLS/H2 server; assert the
  ClientHello and HTTP/2 frames arrive unchanged through the tunnel; proxy 407 fails cleanly.

#### 2.5 Store transport results and wire into `crawl`

- `schema.yaml` and `src/store/types.blood`: add to `visits`: `http_version` (text, default
  `''`), `transport` (text, default `''`, values `tcp`/`connect`), `proxy_label` (text,
  default `''`), `ip_geo` (text, default `''`). Add `runs.note` summary (already exists) with
  transport counts. Provide schema setup for existing DBs (drop/recreate dev DB is allowed;
  no production data exists yet, confirm before changing `data/traffickit.db`).
- `do_crawl` uses the new transport: build the request from the fingerprint (`h2_headers_for`,
  policy encoder, `accept-encoding` by version), follow only same-host same-scheme redirects
  (max 3, recorded), and write `http_version`/`transport`/status/note to `visits`.
- Dry run prints the transport plan (TLS profile, h2, proxy label) without network access.

#### 2.6 Wire verification for issue #2

1. Loopback probe: capture ClientHello and H2 first flight; compare with `encode_hello` and
   `h2.connection_preface` + policy HEADERS byte-for-byte; JA3/JA4 equal profile; SETTINGS
   equal profile; HPACK vector matches `h2e1_ifnnspn_t` (Chrome), `h2e1_llynapy_t` (Firefox),
   `h2e1_ifynsny_c` (WebKit).
2. hpack-server replay: feed the captured HPACK block and check `fp`/budget fields match the
   claimed engine and no `0x45` path byte appears.
3. Live target: `crawl --limit 2` on the VN plan; expect `200`, `http_version = h2`,
   `transport = tcp` (direct) and then `connect` through the test proxy; body contains
   Vietnamese page HTML; certificate verification on.
4. Comment evidence on issue #2 and close it when all boxes are checked.

### Phase 3: Session, proxy affinity and behaviour (medium; issue #3)

Files: `schema.yaml`, `src/store/`, `src/transport/`, `src/app/main.blood`,
`src/pacing/pacing.blood`, `src/traffic/traffic.blood`, docs.

1. **Persistent sessions.**
   - New `sessions` table: `id` (visitor/session), `plan_id`, `created_at`, `last_at`,
     `fingerprint_id`, `profile_id`, `proxy_id`, `exit_ip`, `country`, `timezone`,
     `state` (`active`/`blocked`/`rate_limited`/`burned`), `blocked_until`, `note`.
   - New `cookies` table: `session_id`, `name`, `value`, `domain`, `path`, `expires`,
     `http_only`, `secure`, `same_site`; scoped to the target host; never exported.
   - New `session_events` table (or `visits` fields): `session_id`, `at`, `url`, `kind`
     (`page`/`dwell`/`scroll`/`redirect`/`403`/`429`/`geo_reject`), `value`, `note`.
   - Reuse the session row and its cookie jar across visits with the same `visitor` id in a
     plan; a `--limit` run resumes saved cookies; do not send cookies to other hosts.
   - `waterfall`: Set-Cookie from response updates the jar and DB; Cookie request header is
     built from the jar per page.
2. **Sticky proxy and exit IP.**
   - `proxies` table: `id`/label, `url_ref` (env var name, never the secret), `country`,
     `sticky_key` (configured session suffix), `state`, `last_used_at`, `blocked_until`.
     CLI: `--proxy-url` (or env), `--proxy-file` (one URL per line, supports `{session}`
     placeholder for sticky identity), `--proxy-country VN`.
   - Pin one proxy to one visitor/session for the whole session; store `proxy_id` on
     `sessions` and `visits`; if a proxy is burned, do not silently switch an active session
     to a fresh proxy. Plan can list one IP per session.
   - Direct connection is allowed when no proxy is configured (the operator's own Vietnam
     egress); then the geo check uses the direct exit IP.
3. **Exit geo/timezone check before a session starts.**
   - `src/transport/geo.blood`: fetch `TRAFFICKIT_GEO_URL` (default `https://ipinfo.io/json`,
     override for tests) through the same session tunnel; parse `ip`, `country`, `timezone`.
   - Require `country == fingerprint.country` and `timezone == fingerprint.timezone` (VN:
     `VN` / `UTC`); on mismatch record `geo_reject` and do not contact the target.
   - Cache the result per exit IP for the run; tests use a loopback geo endpoint with VN and
     mismatch fixtures.
4. **Dwell, scroll and pages.**
   - Session page path: landing, then same-host same-language links (respect plan prefix/
     robots) up to `pages_in_session`.
   - Delay before each page = BLAKE3-derived slot in `[dwell_min_ms, dwell_max_ms]` (per
     profile); split the dwell into scroll steps based on `scroll_pct` (for example one step
     per 10 percent) with smaller BLAKE3 jitter between steps and a final read pause. The
     client sends GET only and does not execute JavaScript, so scroll is a timing input, not
     DOM scrolling; document this limit in the issue comment.
   - Action timestamps and planned/actual dwell are stored in `session_events`/`visits`;
     `--limit` respects them; no busy-wait.
5. **403/429 handling and rate budget.**
   - Per-IP/plan rate budget (visits and pages per minute) derived from pacing; on 403 or 429:
     stop the session, set `sessions.state` to `blocked`/`rate_limited`, set backoff from
     `Retry-After` or exponential cap, lower that IP's rate for later sessions, record the
     event, and do not retry immediately with a new proxy. Never retry a 403 on the target more
     than once in a verification run.
   - On the next plan, skip proxies with `blocked_until` in the future and skip burned
     profiles; store outcomes so the operator can inspect them.
   - Tests with a loopback server returning 403 then 429 then 200, asserting backoff and state;
     no such test hits the target.
6. **Live verification for issue #3.**
   - On a VN plan with 2 visits of 2 pages each and small limits: same session id, cookie jar
     and proxy per visit; pages sent match plan; waits and statuses logged; SQLite rows
     inspectable with `sqlite3`/CLI output; only 200s from Example; stop before any 403/429.
   - Proxy/geo/403 tests use loopback fixtures; one live proxy run only if the owner provides
     a proxy URL.
   - Comment evidence on issue #3 and close it when all boxes are checked.

### Phase 4: Documentation, probe and final checks (small)

1. Update `docs/overview/SYSTEM_OVERVIEW.md`,
   `docs/architecture/BLOOD_VARIANT.md`, `docs/curl_cffi/PORT_NOTES.md`,
   `docs/overview/WORK_LOG.md`, `README.md`, `AGENTS.md`, and `vendors/README.md` (hpack-server
   is a dev probe; Go is needed or use the Blood probe).
2. Record the live verification output in `docs/verification/LIVE_VERIFICATION.md` with
   timestamps, plan id, statuses, transport, capture results and the VN target pages. No
   secrets, no cookies, no proxy credentials.
3. Post a final verification comment on each issue (#4 gets a live-check note too); close
   #1-#3 only when every box is checked and evidence is linked.
4. Final checks: `blood check`, `blood test`, `blood build -o traffickit.exe`, Lean model check,
   and the PDD plan check after the work is committed (commit-pinned links need a commit; do
   not commit unless the owner asks).
5. Show the latest plan (`plan` output or the stored plan); then one limited live crawl.

### Phase 5: Myuri behaviour plans (issue #5)

Files: `src/behaviour/` (`rng`, `profile`, `wheel`, `cursor`, `keyboard`, `plan`), `src/traffic/`,
`src/store/`, `schema.yaml`, `src/app/main.blood`, docs and issue 5.

1. Vendor `JWriter20/Myuri` under `vendors/myuri` (commit `59d3fc9`, LGPL-3.0).
2. Port the pure planning models to Blood: seeded Mulberry32 and Gaussian, seed traits,
   notched/macOS wheel path, click timing, cursor stroke with overshoot/correction, typing
   rhythm. Exact Myuri vectors cover RNG, traits, wheel and click; the recorded `cursory`
   trajectories and full Markov typer are follow-ups.
3. Attach `VisitBehaviour` to every planned visit: viewport moves, wheel scroll events to
   the planned `scroll_pct`, a link click, dwell and total milliseconds. Store it as JSON in
   `visits.behaviour` (schema and migration fallback), and include it in the plan summary.
4. Read the real HTML for selected pages at plan time (`src/crawl/seo.blood`): extract title,
   description and same-host links with their viewport boxes. Use those links as cursor
   and click targets instead of the static page list alone.
5. Execute the timeline during `crawl`: sleep the step gaps, scroll to the target,
   click a real internal link, record actual steps/scroll/dwell in SQLite; keep the timeline
   driver-agnostic (`move`, `click`, `wheel`, `press`, `evaluate`) for a future browser driver.
6. Verify on the Example `/vi` plan: each visit has move/scroll/click/dwell steps covering
   `scroll_pct`, targets are real internal `/vi` links, and the plan summary shows the timeline.

Status: steps 1-3 are done in this pass (issue 5); steps 4-6 remain open and overlap with
Phase 2 transport work.

## 4. Open inputs and risks

- **Proxy**: a real Vietnam proxy URL (or proxy file) is needed for the sticky-proxy live
  check; direct egress in Vietnam covers the no-proxy path. Proxy credentials stay in env.
- **Go toolchain**: not installed. Install Go to build `vendors/hpack-server` (dev-only) or
  use the Blood probe in Phase 0.
- **TLS scope**: vendoring the Blood TLS client slice is the main effort; it must keep strict
  certificate verification. Blood's TLS code is marked early pre-alpha/unaudited by upstream;
  do not relax checks to make a live request pass.
- **HTTP/2 assumptions**: current curl build has no `--http2`; confirm ALPN `h2` with openssl.
  If Vercel negotiates h2 as expected, record `http_version = h2`; if not, record the actual
  negotiated protocol and do not fake it.
- **No JS engine**: `scroll_pct` and JS-rendered content are timing/HTML-only limits. State
  this clearly in the verification report.
- **Vercel caching**: responses may come from `X-Vercel-Cache`; that is normal and not a
  fingerprint failure.

## 5. Suggested order of implementation

1. Phase 0 (probe + ALPN).
2. Phase 1 (VN row, referrer, robots, prefix filter, Example plan build).
3. Phase 2.1 + 2.2 (real ClientHello + TLS 1.3 client) with loopback tests.
4. Phase 2.3 + 2.4 (HTTP/2 client + CONNECT) with probe and target smoke test.
5. Phase 2.5 + 2.6 (store, live crawl wiring, issue #2 verification).
6. Phase 3 (sessions, proxy, geo, pacing, 403/429, issue #3 verification).
7. Phase 4 (docs, issue comments, final checks). Issue #1 closes after the wire HPACK check;
   #4 gets a live-check note.
