# How TrafficKit works: storage and traffic

This page describes the system as built in December 2026: what is stored in SQLite, how a
plan becomes traffic, which parts reach the wire and which parts are models and tests only.
For the coding conventions see [BLOOD_VARIANT.md](../architecture/BLOOD_VARIANT.md). For the
research and the open issues see [BEST_PRACTICES.md](../research/BEST_PRACTICES.md).

## 1. System map

```text
                 fingerprints.yml (every 5 min) ──┐
                                                   ▼
  curl_cffi templates ──synth──► data/traffickit.db ◄──merge── upstream JSON export (--from)
  (src/fingerprint)                (SQLite, src/store)
                                          │
  sitemap / saved HTML ──pages──► plan command (src/app/main.blood)
  (src/crawl)                    │  scope fingerprints by country/browser/device
                                 │  src/profile  -> UserAgentProfile per visit
                                 │  src/referrer -> Google query, Referer, landing URL
                                 │  src/pacing   -> BLAKE3 visit times over hours
                                 ▼
                       plans, pages, referrers, visits, profiles, runs
                                 │  crawl latest | crawl <plan-id> | crawl old.json
                                 ▼
                 blood-browser.load(landing, planned profile, cookies)
                 -> follow rendered same-host links -> mark visits row
                                 │
                                 ▼
                       target website (same-host pages)
```

Two planes are separate:

- **Store plane:** SQLite file `data/traffickit.db`, opened through Blood `sql` and
  `sql.sqlite` (`pkg/bsqlite`). Every table has a Blood `@derive(sql.Row)` struct in
  `src/store/types.blood`; the DDL in `src/store/constants.blood` mirrors `schema.yaml`.
  JSON is import/export only (`--from`, `--json`, `--out`, legacy plan files).
- **Request plane:** `src/http/browser.blood` builds browser headers, an HTTP/1.1 request
  text and an HTTP/2 request object (`build_request`: preface + pseudo-header order + HPACK
  block). `src/tls` models curl_cffi TLS profiles and computes JA3/JA4. `crawl` opens pages in
  blood-browser with the planned user agent, language, viewport, client hints, referrer and
  cookies; the custom header/TLS/H2 stack is still a model. See issue 2.

## 2. Storage: tables and rows in `data/traffickit.db`

The database has seven tables and four indexes. Foreign keys are declared in `schema.yaml`;
SQLite runs with WAL and foreign keys on while a command has the file open (`sql.sqlite.Open` in
`src/app/main.blood`), and the file is left in rollback mode when it closes (`traffickit.store.rest`).

On Windows Blood's SQLite keeps an exclusive lock for as long as a writer has the file open. So `crawl`
opens the database only around each save (`src/store/live.blood`), and other commands and programs can
use it meanwhile. A lock file beside the database, `.traffickit.db.crawl.lock`, allows one crawl at a time.

| Table | Row struct | Holds | Key columns |
|---|---|---|---|
| `fingerprints` | `FingerprintRow` | Browser identity pool. Replaced as a whole by `fingerprints --synth` or a merge; queried by scope. | `id` PK; browser, version, engine, os, device, country, locale, accept_language, timezone, user_agent, platform, `sec_ch_ua*`, viewport; tls_profile, ja3, ja4; `h2_settings` (comma-separated ids 1..6), `h2_window_update`, `header_order` (comma-separated names); source, refreshed_at, state |
| `profiles` | `ProfileRow` | One derived User Agent Profile per visit: screen, memory, cores, touch, canvas noise, WebGL, dwell/scroll/pages/bounce ranges, referrer style. | `id` PK; `fingerprint_id` -> fingerprints.id; ranges and style fields |
| `plans` | `PlanRow` | One plan header. | `id` PK (`plan-<seed>-<now>`); target, host, generated_at, start, window_secs, seed, country, browser, visits count, state (`planned`) |
| `pages` | `PageRow` | Distinct landing pages of a plan in order of first use. | `id` autoincrement; `plan_id` -> plans.id; ord, url, path |
| `referrers` | `ReferrerRow` | One referrer row per visit (not deduplicated). | `id` autoincrement; `plan_id`; country, google_domain, query, referer, landing |
| `visits` | `VisitRow` | One planned or sent visit. Denormalised: carries a snapshot of the fingerprint and profile fields so a plan can be replayed without joining. | `seq` autoincrement PK; `plan_id` + `n`; at; session, visitor; page, landing, referer, query, source; fingerprint_id, profile_id, country; state, http_status, note; browser, os, device, user_agent, tls_profile, ja3, ja4; viewport/screen, touch_points, canvas_noise; dwell_min_ms, dwell_max_ms, scroll_pct, pages_in_session, bounce_pct |
| `runs` | `RunRow` | Audit log of store and crawl work. | `id` autoincrement; kind (`fingerprints.refresh`, `plan.create`, `crawl.live`, `crawl.geo_reject`); seed, started_at, ended_at, state, note (plan id or source) |

Indexes: `fingerprints_country(country, browser)`, `visits_plan(plan_id, at)`,
`visits_fingerprint(fingerprint_id)`, `referrers_plan(plan_id)`.

Store operations in `src/store/store.blood`:

- `ensure_schema`, `is_empty`, `count_fingerprints`, `table_count`
- `save_fingerprints` (delete + insert all rows + `runs` row, one transaction) and
  `load_fingerprints` (rows ordered by rowid; source/refreshed_at read from the latest
  `fingerprints%` run)
- `save_plan` (one transaction: replace plan; delete and insert visits, referrers, pages;
  upsert profiles; insert `plan.create` run) and `load_plan(plan_id)` (plan + visits by `n` +
  profiles referenced by its visits)
- `latest_plan_id`, `mark_visit(plan_id, n, state, http_status, note)`, `record_run`

`load_fingerprints` is used by `plan`, `profile`, `fingerprints` (show/export/merge) and
`crawl` (to resolve a visit's `fingerprint_id`). If the table is empty, the CLI seeds 24
synthetic fingerprints first.

## 3. How a plan is built (`plan`)

`do_plan` in `src/app/main.blood` calls `traffic.build_plan` with the target, pages, scope,
count, start, window, seed and current time.

1. **Pages.** Pages come from `--pages FILE` (one URL per line) and/or `--sitemap FILE`
   (`crawl.parse_sitemap`, or HTML links with `--html`/`.html` via `crawl.extract_links`).
   `clean_pages` strips fragments, keeps only same-host URLs, drops duplicates, and falls
   back to the target origin `/` when none remain.
2. **Fingerprint pool.** `fingerprint.filter` applies the country/browser/device scope;
   `shuffled_pool` deterministically shuffles it with keyed BLAKE3 (`src/rng`, salt
   `traffic.pool`). Visit `i` uses `pool[i % pool.len()]`, so every fingerprint is reused in
   a fixed rotation.
3. **Pacing.** `pacing.schedule(count, start, window_secs, seed)` gives each visit its own
   equal slot `window_secs / count`; the offset inside the slot is `rng.range(seed,
   JITTER_SALT, i, 0, slot - 1)`. Visits are strictly increasing, at least one second apart.
   If `count` exceeds the number of seconds, visits start one per second. Times are unix
   seconds; `start` defaults to the current hour floor.
4. **Page order and query.** For each cycle of `pages.len()` visits, pages are shuffled with
   seed `seed + cycle * 7919` (`crawl.shuffle`). Visit `i` takes `ordered[i % len]`.
   `referrer.keyword` turns the path segment or a keyword-bank pair plus a modifier into a
   search phrase; `referrer.search_url` builds `https://<country google domain>/search?q=...&sourceid=chrome&ie=UTF-8`.
   `referrer.organic_landing` keeps the page URL unchanged (issue 4 fixed: Google organic
   results do not add `utm_*` tags; the Referer and query carry the Google signal).
5. **Profile.** `profile.derive(fp, seed + i * 104729)` creates the `UserAgentProfile`:
   viewport, screen, memory, cores, touch points, canvas noise, WebGL strings, dwell range,
   scroll range, pages range, bounce percentage, referrer style. It is stored in `profiles`
   and copied into the `Visit` snapshot.
6. **Visit row.** Each `Visit` gets `n = i + 1`, `at = times[i]`, a visitor/session id
   (`v-` + 12 hex chars from BLAKE3), page, landing, referer, query, source `google`,
   fingerprint id, profile id, country, browser/os/device/user_agent/tls/ja3/ja4 snapshot,
   viewport/screen/touch/canvas snapshot, sampled `dwell_min_ms` and `scroll_pct`, sampled
   `pages_in_session`, and `bounce_pct`.
7. **Save.** `store.save_plan` writes all rows in one transaction. `--out FILE` writes an
   optional JSON export of the same `Plan`; it is not the store. The CLI prints the summary
   and the plan id, for example `plan-3-1798624529`.

Planning is deterministic for `(seed, store rows, pages, start, window_secs, now)`; `now`
enters the plan id and export only.

## 4. How traffic is sent (`crawl`)

`do_crawl(plan_path, proxy_url, proxy_file, limit, profiles, per_hours, db)`:

1. Resolve the plan: `latest` -> `store.latest_plan_id()` + `load_plan`; a value ending in
   `.json` -> legacy read-only decode; anything else -> `load_plan(plan_id)`.
2. Load and validate any `--proxy-url` / `--proxy-file` pool before any target request. With
   no pool and a plan country, look up the machine's exit IP (`http.geo_lookup`); on a country
   mismatch record `crawl.geo_reject` and send nothing. With a pool, exit geo is checked per
   session through the chosen proxy instead.
3. For each of the first `limit` visits (0 = all):
   - in plan order, wait until `gap_ms(profiles, per_hours)`
     has passed since the previous visit started (the planned `visits.at` times are not used);
   - find the fingerprint by `v.fingerprint_id` and the exact profile with
     `traffic.profile_for`; a missing profile marks the visit an error and skips it;
   - with a proxy pool, reuse the session's bound `proxy_id` or deterministically select a
     country-compatible available proxy, check exit geo via `browser.proxy_geo` through that
     proxy, skip visibly on mismatch/cooling/unavailable (no direct fallback), and bind
     `proxy_id`/`exit_ip`/country/timezone on the session;
   - `ensure_session` and load the session's stored cookies for the plan host;
   - `browser.load(v.landing, fp, uap, v.referer, cookie, jar, proxy_url)`: runs
     `blood-browser eval --json` with `--proxy` when a proxy is bound, `--user-agent` (the
     profile's), `--language`, `--viewport`, `Referer:` (the Google search URL), `Sec-CH-UA*`
     headers and the cookies. The page's JavaScript runs, so its analytics tags fire. The
     browser reports status, title and rendered links;
   - save the jar's cookies for the session; on 403/429 mark the session `blocked`/
     `rate_limited` for an hour, cool the bound proxy down and stop the whole run; on status 0
     mark an error (and for a proxied visit cool the proxy down briefly and record a distinct
     `proxy_error` event);
   - sleep `behaviour.dwell_ms` and record the measured wait;
   - if `pages_in_session > 1` and the landing answered 2xx, shuffle the rendered same-host
     links and open up to `pages_in_session - 1` of them the same way, with the previous page
     as `Referer` and the session's cookies, sleeping `behaviour.scroll_ms` after each;
   - mark the visit `ok`/`http_error` with a note such as
     `browser js waited=…ms steps=N (planned, not performed) pages=N cookies=true`.
   After the loop, insert a `crawl.live` run row (`done` or `blocked`).

With `--proxy-url` or `--proxy-file`, `do_crawl` loads and validates the proxy pool, binds
one deterministic country-compatible proxy to each session, checks exit geo through that proxy
in blood-browser, passes `--proxy URL` on the landing page and every same-host follow-up, and
stores only `url_ref` metadata in `proxies` (never credentials). A 403/429 or proxy transport
failure cools the proxy down (`state`/`blocked_until`) so later runs skip it; a configured pool
never falls back to direct and a session never rotates mid-run.

Not done by `do_crawl` today: passing screen size, memory, CPU, touch points, canvas noise,
WebGL strings or time zone to the browser; performing the cursor/wheel/typing steps; using the
planned start times; sending the custom TLS ClientHello, HTTP/2 SETTINGS or HPACK policy (the
browser uses its own); proxy CONNECT in TrafficKit's own Blood HTTP/2 path; `Retry-After`
handling; robots checks on follow-up links. Nothing in a live visit identifies it as
TrafficKit to the site or its analytics.

## 5. The browser identity stack

| Layer | Where | What it models | On the wire today? |
|---|---|---|---|
| Fingerprint | `src/fingerprint` | Browser identity from curl_cffi templates and a 16-country table; header order, `sec-ch-ua*`, TLS profile, JA3/JA4, H2 SETTINGS/window, timezone, locale | Pool stored in SQLite and read at plan/crawl time |
| UAP | `src/profile` | Per-visit variation: screen, viewport, device memory, cores, touch, canvas noise, WebGL, dwell/scroll/pages ranges | Stored in `profiles` and `visits`; not sent or executed |
| Headers | `src/http/browser.blood` | `browser_headers`: order from `fp.header_order`, `sec-fetch-*`, `accept`, `accept-language`, version-matched `accept-encoding`, `referer`, `priority`, `connection`; `browser_headers_follow` uses `sec-fetch-site: same-origin`; `h2_headers_for` adds pseudo-headers in engine order (`m,a,s,p` Chromium, `m,p,a,s` Gecko, `m,s,a,p` WebKit) and drops connection-specific fields | `crawl` passes user agent, language, viewport, `Sec-CH-UA*`, referrer and cookies to blood-browser; the full header builder is not on the wire |
| HTTP/2 frames | `src/h2/h2.blood` | Preface magic, SETTINGS ids 1..6, WINDOW_UPDATE, optional PRIORITY, HEADERS frame | Only via `build_request` / tests; not wired |
| HPACK | `src/h2/hpack.blood` | Policy-aware encoder: static/Huffman tables, dynamic table, per-engine representation choices | Built by `build_request`; not wired |
| TLS | `src/tls` | curl_cffi profile spec, ClientHello bytes, JA3/JA4 strings and digest, ALPN, H2 settings | `tls` CLI output only; no socket uses it |
| Pacing | `src/pacing` | BLAKE3 slots across hours | Plan times in SQLite; live crawl ignores `v.at` and sends immediately |
| Referrer | `src/referrer` | Country Google domain, search query, search URL; landing stays the page URL (issue 4 fixed) | Referer header passed on live requests |

## 6. Review of the HPACK work (the earlier issue)

The Scraping Enthusiasts thread (Hendrvxx, 20-27 Dec 2026) showed that fhttp/tls-client
encoded `:path` as incremental indexing at name index 5 (`0x45`) on every request while
Chrome used literal-without-indexing at index 4 (`0x04`). JA3, JA4, peetprint and the Akamai
hash all matched; the site still returned 403. The follow-up corrected that Firefox uses name
index 5 on sub-paths, and defined the seven-axis `h2e1` policy vector plus budget axes.

What TrafficKit has:

- `HpackPolicy` (`src/h2/types.blood`) holds the seven choices plus table response, cookie
  threshold, indexing bound permille, DATA frame cap and header block cap.
- `chromium`, `gecko`, `webkit`, `nghttp2` policies produce vectors
  `h2e1_ifnnspn_t`, `h2e1_llynapy_t`, `h2e1_ifynsny_c`, `h2e1_ifynspy_c`.
- `encode_header` handles the `:path` rule per policy:
  - Chromium/WebKit/nghttp2 exact `/`: indexed static 4 (`0x84`);
  - Gecko exact `/`: literal without indexing, index 4 (`0x04`);
  - Chromium/WebKit/nghttp2 sub-path: literal without indexing, first static name index 4
    (`0x04`);
  - Gecko sub-path: literal without indexing, last duplicate static name index 5 (`0x05`);
  - `index_path` is false for every policy, so `:path` never enters the dynamic table and
    `0x45` is never emitted.
- `encode_block` writes the table-size update on the first block when the effective size
  differs from 4096 and the policy signals (Gecko takes a larger server offer; WebKit and
  nghttp2 cap at 4096).
- Blood tests cover RFC 7541 Huffman/static tables, the `:path` bytes above, `:method`
  dynamic indexing for Gecko, authorization/cookie never-indexed rules, table offer response,
  indexing size bounds and policy vector strings.

Limits of the present implementation:

- The encoder is not connected to a socket. `crawl` does not send it (issue 2).
- `data_frame_cap` and `header_block_cap` are recorded in the policy but `encode_block` does
  not split HEADERS or DATA frames yet; header-block splitting to 16374/16384 is not
  implemented.
- `build_request` creates a fresh encoder for every request, so dynamic table references do
  not carry across requests on one connection. A real HTTP/2 connection needs one encoder
  per connection.
- Table-size-zero behaviour, eviction ordering under pressure and non-minimal integer
  encoding from Part II are not modelled.
- No private API to reuse one encoder across several requests exists in `crawl`.

The formal check is a Lean model beside the code:
`src/h2/HpackPath.model/HpackPath.lean`, specified in `plans/src/h2/encode_header.md` and
`research/src/h2/encode_header.md`. It proves the first byte of `:path` for `/` and
sub-paths on Chromium and Gecko and that `0x45` is unreachable for every modelled engine and
path. This is a proof about the model; the Blood encoder is tied to it by byte-level tests,
not by a machine-checked refinement.

## 7. Open issues and sources

- [Issue 1](https://github.com/matthewdonsemail-lab/TrafficKit/issues/1): HPACK `:path`
  representation tell and proof. Policy encoder, Blood tests and Lean model are in place;
  the wire transport is issue 2. Vendored references: `python-hpack`, `hpack-server` (no
  licence file), plus `curl_cffi`/`tls-client` for the fhttp bug.
- [Issue 2](https://github.com/matthewdonsemail-lab/TrafficKit/issues/2): live transport does
  not send TLS/HTTP/2/HPACK. Converted so far: H2 header filter for connection-specific
  fields and version-matched `accept-encoding` with Blood tests. Wire transport remains open.
- [Issue 3](https://github.com/matthewdonsemail-lab/TrafficKit/issues/3): session and proxy
  gap. Closed after the live-crawl work; the proxy-pool/session remainder is superseded by
  issue #11 (sticky country-matched proxy pools, per-session geo, cooldowns and
  metadata-only storage).
- [Issue 4](https://github.com/matthewdonsemail-lab/TrafficKit/issues/4): synthetic UTM
  markers on Google organic landing URLs. Fixed: `organic_landing` keeps the page URL, with
  updated Blood tests and docs; issue closed.

Vendored libraries and commits are listed in
`vendors/README.md`; the Blood mapping is in
[libraries/NON_BLOOD_LIBRARIES.md](../libraries/NON_BLOOD_LIBRARIES.md).

Sources: [SCRAPING_ENTHUSIASTS.md](../research/SCRAPING_ENTHUSIASTS.md) (HPACK h2e1 articles
and Discord thread), [BEST_PRACTICES.md](../research/BEST_PRACTICES.md) (second Discord pass
and gap analysis), [WORK_LOG.md](WORK_LOG.md) (history of each phase).
