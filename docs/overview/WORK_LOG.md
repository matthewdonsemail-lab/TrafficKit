# Work log: what we have been doing

This is the running outline of the TrafficKit work, newest phase last. Each phase lists
what was made, where it lives and how it was checked.

## Phase 1: Foundation (project shape)

- Chose the CyberGTM-style layout: one folder per area under `src/`, types and constants in
  their own files, dotted namespaces (`traffickit.<area>`), `schema.yaml` as the source for
  tables/tools/hooks/actions, `scripts/blood.ps1` to run Blood with the Windows C toolchain.
- Rule set in `AGENTS.md`: Blood only. `vendors/` holds read-only reference clones of outside
  libraries for reading, not for running.
- Created the GitHub repo `matthewdonsemail-lab/TrafficKit` (private) and pushed `main`
  at commit `99399d7`.

## Phase 2: Blood modules

| Module | What it does |
|---|---|
| `src/rng` | Keyed BLAKE3 derivation, ranges, picks, hex |
| `src/tls` | 7 curl_cffi browser profiles, TLS 1.3 ClientHello builder, JA3 and JA4-style digests |
| `src/h2` | HTTP/2 preface, SETTINGS, WINDOW_UPDATE, PRIORITY frames, frame helpers, HPACK |
| `src/fingerprint` | Fingerprint store, curl_cffi-derived catalog, 16-country table, synth/filter/merge/pick |
| `src/profile` | User Agent Profile variation (screen, memory, canvas/WebGL noise, dwell, scroll, bounce) |
| `src/crawl` | Sitemap and HTML link discovery, same-host filter, asset skip, seeded shuffle |
| `src/referrer` | Country Google domain, search query, Referer, UTM landing markers |
| `src/pacing` | Equal visit slots over hours with keyed BLAKE3 jitter |
| `src/http` | Browser header order, Sec-CH-UA, Sec-Fetch-*, Referer, HTTP/1.1 text, HTTP/2 headers |
| `src/traffic` | `build_plan`, `summarize` |
| `src/app` | CLI commands, store load/merge, plan write, browser crawl |
| `src/generated` | Tool constants that mirror `schema.yaml` |

## Phase 3: CLI, data and schema

- Built `traffickit.exe` and ran `fingerprints` (show/synth/merge), `profile`, `tls`, `pages`,
  `plan`, and dry-run `crawl`. Data files: `data/fingerprints.json`, `data/plan.example.json`,
  `data/sitemap.example.xml`, `data/sources.json`.
- `schema.yaml`: tables, 7 MCP tools, 4 hook events, 5 actions. MCP stdio transport is not
  built yet.
- `crawl` sends GETs through Blood `pkg/http` with browser headers. The custom TLS
  ClientHello and HTTP/2 framing are built and tested but not wired to the socket layer.

## Phase 4: Docs, workflow, first vendor

- Wrote 10 docs under `DOCS/` (overview, architecture, fingerprints, curl_cffi port notes, UAP,
  crawler, pacing, schema, libraries, safety), three Mermaid diagram sources in
  `DOCS/diagrams/`, and `README.md` with the diagrams embedded.
- `.github/workflows/fingerprints.yml` refreshes the store every 5 minutes (GitHub schedule
  minimum): `fingerprints --synth --seed <run> --count 24`, optional merge from the
  `FINGERPRINT_SOURCE_URL` repo variable. No public minute-by-minute fingerprint store was found.
- Vendored `curl_cffi` (`vendors/curl_cffi`, commit `2526739`) as the reference for browser
  targets, header order and impersonation profiles.
- Validation at the end of this phase: `blood check` clean, 23/23 tests, `blood build` works.

## Phase 5: Research from Scraping Enthusiasts, the h2e1 articles and their sources

Prompt: use the `log` CLI to search the Scraping Enthusiasts Discord for UA, HPACK and
fingerprinting implementation context; read `fingerprinting-the-encoder-part-ii` and the
pages it cites; find libraries worth vendoring and adapting to Blood.

What was done:

- Found the server `Scraping Enthusiasts` (id `737009125862408274`) and the relevant channel
  `#non-js-scraping` (id `830411981961691136`) with `log discord chats`.
- Used `log discord search --account sourcedandsoldtothehighestbidder --server
  "Scraping Enthusiasts" --query "<term>" --json` for `HPACK`, `hpack`, `http2`, `fhttp`,
  `user agent`, `client hints`, `sec-ch-ua`, `UA`, `JA3`, `tls-client`, `curl-impersonate`,
  `curl_cffi`, `peetprint`, `browserforge`, `camoufox`, `mimicry`, `httpcloak`, `Fortress`,
  `header order`, `hpack-server`.
- The blog was live at the time of the Discord posts but now returns 404. Fetched the three
  posts from the Wayback Machine and saved the extracted text under `DOCS/research/SOURCE_*.txt`.
- Read the follow-on sources: `kernel/fhttp` PR #16, `REGeneral/hpack-server`
  (README, `docs/SPEC.md`, file tree) and the linked libraries.
- Wrote `DOCS/research/SCRAPING_ENTHUSIASTS.md` with the threads, claims, measurements and
  library recommendations. Updated `DOCS/libraries/NON_BLOOD_LIBRARIES.md` and
  `vendors/README.md`.

## Phase 6: HPACK policy encoder in Blood (adaptation of the research)

The articles show that a client can match JA3/JA4, peetprint and the Akamai HTTP/2 hash and
still be caught by its HPACK representation choices. TrafficKit's old `src/h2` used one
literal-only encoder for every browser. That is now replaced:

- `src/h2/hpack_tables.blood`: the 61-entry RFC 7541 static table and the RFC 7541 Huffman
  code (257 symbols), generated from the RFC text.
- `src/h2/types.blood`: `HpackPolicy`, `HpackEntry`, `HpackEncoder`.
- `src/h2/hpack.blood`: policy presets for Chromium, Gecko, WebKit and nghttp2 (curl_cffi),
  dynamic table with eviction and indexing size bounds, Huffman coding, never-indexed rules
  for `authorization` and cookies under 20 bytes, table-size update on an 8192 offer, and
  `h2e1` fingerprint strings. Static duplicate names resolve first or last per policy.
- `src/h2/h2.blood`: `encode_headers` now uses the Chromium policy encoder.
- `src/http/browser.blood`: pseudo-header order per engine (`m,a,s,p`, `m,p,a,s`, `m,s,a,p`);
  `build_request` now fills `http2_headers_hex` and `hpack_fingerprint`, and sends no
  PRIORITY frames (modern browsers do not).
- Vendored `browserforge` (`vendors/browserforge`, commit `e94928b`, MIT) as the reference for
  header/client-hint generation. `REGeneral/hpack-server` is not vendored because the repo
  has no license file; it is cited as a reference only.
- Checks: `blood check` clean, `blood test` 32/32 passing (was 23), including RFC Huffman test
  vectors, per-engine `:path`/`:method`/authorization/cookie cases, the dynamic index walk,
  table offer response and indexing bound.

## Phase 7: SQLite store replaces the JSON store

The JSON files (`data/fingerprints.json`, `data/plan.example.json`) were the wrong shape:
they duplicated the schema, did not use the tables declared in `schema.yaml`, and made plans a
file the CLI had to decode rather than rows a database could query. The store is now SQLite:

- `package.blood`: added Blood's `sql` and `sql.sqlite` dependencies and the `bsqlite` grant
  (`data/traffickit.db`, WAL, foreign keys on).
- `src/store/types.blood`: one `@derive(sql.Row)` struct per `schema.yaml` table
  (`FingerprintRow`, `ProfileRow`, `PlanRow`, `PageRow`, `ReferrerRow`, `VisitRow`, `RunRow`).
- `src/store/constants.blood`: `DB_PATH = data/traffickit.db` and the `CREATE TABLE` / index
  statements that mirror `schema.yaml`. `visits` gained a snapshot of visitor fields so a
  stored plan replays without joining.
- `src/store/store.blood`: `ensure_schema`, `save_fingerprints`/`load_fingerprints`,
  `save_plan`/`load_plan` (plans, pages, referrers, visits, profiles and a run row in one
  transaction), `latest_plan_id`, `mark_visit`, `record_run`, `table_count`.
- `src/traffic`: `Plan` now has an `id` (`plan-<seed>-<now>`) and the derived `profiles`, so
  profiles persist in their own table.
- `src/app`: `fingerprints`, `profile`, `plan` and `crawl` use the SQLite store. `crawl` takes
  a plan id, `latest`, or a legacy plan JSON export; live requests update `visits.state`,
  `http_status` and `runs`. `--from` still reads an upstream JSON export, `--json` prints an
  export, and `--out` writes an optional JSON export of a plan; none of these is the store.
- Removed `data/fingerprints.json` and `data/plan.example.json`; added the generated
  `data/traffickit.db`. The GitHub workflow now commits the database file.
- Checks: `blood check` clean, `blood test` 34/34 (adds SQLite round-trip tests for
  fingerprints and a plan), `blood build` passes. Ran `fingerprints --synth`, `fingerprints
  --country GB`, `plan` and `crawl latest` against the database and checked the rows with
  Python `sqlite3`: 24 fingerprints, 1 plan, 18 visits, 18 profiles, 18 referrers, 6 pages,
  3 runs.

## Phase 8: issue research, vendoring and Blood conversions

- Wrote `DOCS/overview/SYSTEM_OVERVIEW.md` (storage and traffic outline, HPACK review) and
  `DOCS/research/BEST_PRACTICES.md` (second Scraping Enthusiasts pass, gap analysis, GitHub
  library research).
- Filed GitHub issues #1-#4 and added research/vendor updates to each:
  - #1 HPACK `:path` representation tell + proof (open: wire transport);
  - #2 live transport not wired (partial fix: H2 connection-header filter, version-matched
    `accept-encoding`);
  - #3 session/proxy/behaviour gap (partial fix: per-visit cookie jar, same-host follow-up
    pages);
  - #4 organic UTM markers (fixed in Blood, issue closed).
- Vendored reference clones under `vendors/`: `python-hpack`, `hpack-server` (no licence
  file, kept as reference at owner request), `hrequests`, `azuretls-client`, `mimicry`,
  `httpcloak`, `fortress`, `tls-client`. `vendors/README.md` lists source, commit, licence
  and Blood mapping; `DOCS/libraries/NON_BLOOD_LIBRARIES.md` is updated.
- Blood changes: `accept_encoding_for`, `h2_forbidden` filter in `src/http/browser.blood`,
  `browser_headers_follow`; per-visit `http.CookieJar` and follow-up pages in
  `do_crawl`; `organic_landing` keeps the page URL. Added chained Lean model comments;
  `blood test` 35 passed, `blood check` clean, build passes.
- PDD plan check still exits 1 on this uncommitted tree (commit-pinned permalinks and
  two shape items); recorded in `research/src/h2/encode_header.md`.

## Phase 9: Myuri behaviour port and plan timelines

- Vendored `JWriter20/Myuri` at `vendors/myuri` (commit `59d3fc9`, LGPL-3.0).
- Ported to `src/behaviour/`: exact Mulberry32 RNG and Gaussian, exact seed-trait
  profile, exact notched and macOS wheel models, exact click timings, an analytic cursor
  stroke with overshoot/correction, and a simplified ASCII typing rhythm. The recorded
  `cursory` trajectories and full Markov typer stay out of this pass (issue 5).
- Each planned visit now carries a `VisitBehaviour` timeline (`move`, `scroll`, `click`)
  built from OS, viewport, scroll depth and dwell. Stored in `visits.behaviour` (schema,
  SQLite migration fallback for old files) and printed in dry run.
- Tests: Myuri vectors for RNG, traits, notched/macOS wheel, click; cursor overshoot;
  typing; save/load round-trip. `blood test` 49 passed, `blood check` clean.
- Opened issue 5 with the outline to completion: plan-time HTML link extraction, real link
  targets, live execution of the timeline, optional cursory/full typer, driver seam.

## Phase 10: Blood packages instead of hand-written helpers

- Removed `src/script/` (a hand-written DOM over `web_js`, plus string patches to Google's
  `gtm.js`), `h2_post`, and the `web_js` dependency. `crawl` was GET only and same host
  again at this point. Phase 15 replaced that: live crawl now runs page JavaScript.
- URLs: `src/crawl` parses and resolves through `std.url` (WHATWG), so `../`, `?query` links,
  default ports and host case are handled.
- Sitemaps: Blood's `xml` scanner (new first-party dependency, no capabilities) decodes entities
  and CDATA, and skips comments and `<image:loc>`.
- Bodies: `http.decode_content` for gzip, zstd and deflate; `brotli` for br.
- Geo reply: `std.json.decode`. Hex: `std.enc.hex_str`. Lowercase: `std.text.ascii_lower_str`.
- A response with no `:status` is recorded as a transport error; it used to be stored as 200.
- Still hand-written: HTML link and metadata scanning in `src/crawl`. Blood's `html` package
  builds HTML and does not parse it, so this waits for the vendored browser engine.

## Phase 11: tag check, database option, profile cap

- `tags URL` opens a page in `blood-browser` as itself and lists its containers, `dataLayer`
  events and the analytics hits it tried to send. Hits are dropped in the page, and every host but
  the page's and `www.googletagmanager.com` goes to a dead local proxy.
- Checked on 2026-12-31 against a local build of cyber.cheatingkit.com: `GTM-MMNN898K` and
  `G-S8LVCQKZZ3` start, and one `page_view` is caught. The live site answered 530, so the live
  page is not checked yet.
- `--db FILE` on `fingerprints`, `profile`, `plan` and `crawl`; a named file has to exist.
- `crawl --profiles N --per-hours H` caps visits. Checked by dry run and unit test, not live.
- `crawl` waits `dwell_ms` and `scroll_ms` as nanoseconds, so dwell times stored before Phase 12
  are planned values, not real waits.

## Phase 12: reports that cannot claim more than was seen

- `tags` used to exit 0 when it had checked nothing, and printed "tags started: none" for a page
  that was unfinished or whose tag script never loaded. It now gives one of six verdicts and exits
  0 only when every tag the page asked for started.
- The rule is `judge` in `src/tags/tags.blood`. `src/tags/TagVerdict.model/TagVerdict.lean` proves
  it for every status; a test runs the Blood function on all 16,000 inputs with status 0 to 999.
- Checked in blood-browser on 2026-12-31: tags start, tag script blocked, page without tags, 404,
  page that stalls. The live site still answers 530, which now reads "not checked".
- `tags` holds back every request that sends data, not only Google's: becomeafish.com also runs
  Vercel's analytics from its own address, which the first version did not recognise.
- `tags` and `version` no longer open `data/traffickit.db`; parallel checks used to fail on it.
- `crawl` stores the wait it measured beside the planned one, and marks timeline steps as
  planned. The waits themselves are still close to zero. This change is typechecked, not run live.

## Phase 13: one labelled visit

- `visit URL` opens a page once in blood-browser and lets Google Analytics count it, as source
  `traffickit`, medium `test`. Run once on becomeafish.com on 2026-12-31 at 16:24 (UTC+7): the page
  tried to send its hits. Whether Google recorded them has to be read in Google Analytics.

## Phase 14: crawl replays the planned profile

- `crawl` now resolves each visit's `profile_id` in the plan's stored `profiles` instead
  of calling `profile.derive(fp, i)` with the loop index. A visit whose profile is missing is
  marked an error and skipped; it is not silently given an unrelated profile.
- `profiles` rows now keep the identity fields (browser, os, device, user agent, platform,
  locale, timezone, viewport) so a saved plan round-trips the complete `UserAgentProfile`.
  Existing rows are backfilled from their visits and fingerprints on first open.
- `visit` keeps its label (`utm_source=traffickit&utm_medium=test&utm_campaign=delivery_check`)
  and its single-visit restriction; the label logic now has a test.

## Phase 15: live crawl runs page JavaScript

- `crawl` now opens each planned visit (and same-host follow-up) in blood-browser instead
  of sending a raw `http.H2Socket` GET. The planned user agent, viewport, Accept-Language,
  Sec-CH-UA headers, referrer and session cookies are passed to the browser; page scripts run.
- Rendered `document.links` drive same-host follow-ups, and the browser cookie jar updates the
  session cookie rows after each page. HTTP status, 403/429 stop handling, dwell waits and visit
  state are kept.
- Checked with `plan https://becomeafish.com --count 1` and `crawl latest --live --limit 1`:
  HTTP 200, page JavaScript executed, one same-host page followed, state saved.
- `src/browser` holds the argument builder, JSON answer reader and jar helpers with unit tests.
  A live crawl now needs blood-browser (same lookup as `tags` and `visit`).
- Effect: because page scripts run, the site's analytics records each live crawl visit as a
  Google organic visitor with the planned device and country. The visits carry no label.
  Screen, memory, CPU, canvas, WebGL and time zone from the profile are not passed to the
  browser, the behaviour steps are not performed, and planned start times are not used.

## Phase 16: crawl is always live

- Removed the dry-run branch and the `--live` flag. `crawl` always opens the planned visits in
  blood-browser; there is no print-only mode and no `crawl.dry` run row.
- Removed the dry-run `PreToolUse` hook so an MCP `trafficCrawl` call cannot trigger an
  unexpected live run through the hook. Updated CLI help, `schema.yaml`, generated hook
  constants, README, AGENTS and the docs to drop the flag and dry-run wording.

## Phase 17: proxy pools for crawl (issue #11)

- Added `src/proxy/`: `label|url|country|sticky_key` pool parsing (bare URL lines and `#`
  comments too), `env:NAME` URL references, `{session}`/`{sticky}` placeholders, validation of
  http(s)/socks5 URLs before any target request, deterministic country-matched session
  selection, cooldown filtering and credential redaction/scrubbing.
- `proxies` rows keep only `url_ref` (`env:NAME` or `runtime:<label>`), country, sticky key,
  state, `last_used_at` and `blocked_until`; raw URLs and credentials are never stored.
  `sessions` records bound `proxy_id`, `exit_ip`, country and timezone; visits record
  `proxy_label`/`ip_geo` and `transport=blood-browser+proxy`.
- `crawl` gained `--proxy-url` and `--proxy-file`. With a pool it binds one deterministic
  compatible proxy per session, checks exit geo through that proxy in blood-browser, skips
  mismatched/unavailable/cooling proxies visibly (no direct fallback, no mid-session rotation),
  passes `--proxy URL` to landing and all same-host follow-ups, and cools a proxy down on
  403/429 or proxy transport failure. Direct egress remains the default when no pool is given.
- Added `traffickit proxies` to list stored proxy labels/states/cooldowns without URLs, plus
  unit tests for pool parsing/validation, country matching, sticky selection, redaction,
  store persistence/cooldowns and a loopback TCP proxy integration test.
- Updated `schema.yaml` (`trafficCrawl` proxy props, `proxiesList`, `crawlPlan` constraints),
  `src/generated/tools.blood`, README and docs.

## Still open

- Wire the custom ClientHello, HTTP/2 preface and HPACK blocks into a real socket transport
  (`crawl` goes through blood-browser; the custom transport is still not wired).
- Frame-level header-block split cap and DATA frame caps from the budget set are stored in
  `HpackPolicy` but not yet applied to outgoing frames (they matter when a block or upload
  exceeds one frame; the encoder currently emits one frame).
- HPACK decoding/probing server not built; `hpack-server` can be used as the outside probe.
- HTTP/3 (QPACK), cookie crumbs split into 20-byte pieces, and `proxy-authorization` scope per
  engine are not implemented.
- MCP stdio transport, a `robots.txt` check on the links `crawl` follows (`plan` already
  filters by it), and a source for live fingerprint updates remain gaps.
