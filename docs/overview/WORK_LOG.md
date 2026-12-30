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
| `src/app` | CLI commands, store load/merge, plan write, dry/live crawl |
| `src/generated` | Tool constants that mirror `schema.yaml` |

## Phase 3: CLI, data and schema

- Built `traffickit.exe` and ran `fingerprints` (show/synth/merge), `profile`, `tls`, `pages`,
  `plan`, and dry-run `crawl`. Data files: `data/fingerprints.json`, `data/plan.example.json`,
  `data/sitemap.example.xml`, `data/sources.json`.
- `schema.yaml`: tables, 7 MCP tools, 4 hook events, 5 actions. MCP stdio transport is not
  built yet.
- `crawl --live` sends GETs through Blood `pkg/http` with browser headers. The custom TLS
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

## Still open

- Wire the custom ClientHello, HTTP/2 preface and HPACK blocks into a real socket transport
  (live `crawl --live` still uses Blood `pkg/http` with browser headers only).
- Frame-level header-block split cap and DATA frame caps from the budget set are stored in
  `HpackPolicy` but not yet applied to outgoing frames (they matter when a block or upload
  exceeds one frame; the encoder currently emits one frame).
- HPACK decoding/probing server not built; `hpack-server` can be used as the outside probe.
- HTTP/3 (QPACK), cookie crumbs split into 20-byte pieces, and `proxy-authorization` scope per
  engine are not implemented.
- MCP stdio transport, `robots.txt` check, and a source for live fingerprint updates remain
  gaps as before.
