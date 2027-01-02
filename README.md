# TrafficKit

**Drives browser traffic to a website, written in [Blood](https://github.com/anomalyco/blood).**

TrafficKit drives traffic to a website. `crawl` opens the site's pages in blood-browser
under made-up browser profiles, with a Google search page as `Referer`, runs the page's
JavaScript so the site's analytics counts each visit, and spaces the visits out over hours. The
site's analytics reports them as Google organic visitors; nothing marks them as TrafficKit and
none of them is a person. See `docs/overview/WHAT_IS_TRAFFICKIT.md` for exactly what is sent.

It is a Blood monorepo, laid out like `REPOS/CyberGTM` (one folder per area, types and
constants in their own files, dotted namespaces, `schema.yaml`, `scripts/blood.ps1`). It keeps
a fingerprint store, derives User Agent Profiles (UAPs), builds TLS / HTTP/2 / header
identities, turns a site's pages into a random-order plan with Google referrers, and paces the
visits.

It uses **Blood only**: the dependency list is Blood's own `http` and `sql` / `sql.sqlite`
packages; `vendors/curl_cffi` and `vendors/browserforge` are reference clones whose browser
targets and header rules the Blood code mirrors. State lives in three split SQLite stores backed
by `schema.yaml`: `data/pool.db` (fingerprints, derived UAP profiles, proxies, and idempotent
`pool_claims`), `data/persona.db` (personas, 1–5 star reviews, and `draft | success | failed | error`
statuses linked to `data/pool.db` by `idempotency_key`), and `data/traffickit.db` (plans, pages,
referrers, visits, sessions, cookies, events, and runs), read and written through `sql.Row` Blood
structs (`src/store`).

## Current status

- Blood-only monorepo on Blood 0.0.26; `blood test --engine vm` passes 50 of 52 tests (2 need native host effects).
- Fingerprint store, plan builder, live crawl in blood-browser with page JavaScript running, session and cookie storage, and PDD plans are in place.
- Proxy pools: `crawl --proxy-url URL` or `--proxy-file FILE` assigns one deterministic, country-matched sticky proxy per session, checks exit geo through that proxy, stores only `url_ref` metadata (never credentials), and cools a proxy down on 403/429 or proxy transport errors. Without either flag crawl pulls the pool stored in the `proxies` table (`env:NAME` references only) so sessions keep their sticky proxy across runs; `traffickit proxies FILE` stores a pool without sending traffic. With nothing stored the crawl stays direct. `traffickit proxies-import FILE --provider 2captcha --out pool.txt` converts a provider export (dashboard URLs, vendor-style `host:port:user:pass` or whitelist `ip:port` lines) into a pool file, tagging the country from 2Captcha's `region-<cc>` username part; credentials go to the pool file only, never to stdout.
- Open items: HPACK wire proof (issue #1), proxy CONNECT support in TrafficKit's own Blood HTTP/2 client (crawl delegates proxying to blood-browser), and a public ClientHello hook.
- Target-site references and live-run data were removed; `data/traffickit.db` is now ignored and the workflow commits only fingerprint data.
- History was rewritten to remove the old database and target-site data. To publish, re-add the remote and force-push.

## Architecture

The diagrams live in `docs/diagrams/*.mmd`. GitHub does not import `.mmd` files directly, so the
same source is shown here as Mermaid blocks (GitHub renders them).

`docs/diagrams/architecture.mmd`:

```mermaid
flowchart TD
  T[Target site] -->|sitemap.xml or saved HTML| P[crawl: pages, same host, no assets]
  D[(data/traffickit.db: SQLite)] -->|sql.Row structs: scope by country / browser / device| F[fingerprint: pool + counts]
  TPL[fingerprint.catalog: curl_cffi templates] -->|synth seed| D
  GH[GitHub Actions: fingerprints.yml every 5 min] -->|blood run synth + optional merge| D
  P --> TR[traffic.build_plan]
  F --> TR
  U[profile.derive: UAP per visitor] --> TR
  R[referrer: Google search URL + utm markers] --> TR
  PA[pacing: keyed BLAKE3 slots over hours] --> TR
  C[crawl.shuffle: random page order per cycle] --> TR
  TR --> PLAN[SQLite rows: plans, pages, referrers, visits, profiles, runs]
  PLAN -->|crawl plan id or latest| H[http.browser: headers + TLS/H2 identity]
  H --> NET[Blood pkg/http client: GET same-host pages]
  NET --> V[(visits / runs updated in data/traffickit.db)]
  TLS[tls: ClientHello + JA3/JA4] --> H
  H2[h2: preface, SETTINGS, HPACK policy encoder] --> H
```

`docs/diagrams/visit-lifecycle.mmd`:

```mermaid
sequenceDiagram
  participant OP as Operator / agent
  participant CLI as traffickit (Blood)
  participant STORE as data/traffickit.db (SQLite)
  participant HTTP as Target site
  OP->>CLI: traffickit plan https://site --sitemap sitemap.xml --count 60 --hours 24 --country GB
  CLI->>STORE: load + filter fingerprints (country GB) via sql.Row structs
  CLI->>CLI: pages = sitemap -> same-host URLs
  CLI->>CLI: profile.derive(fp, seed) -> UAP variation
  CLI->>CLI: referrer.keyword + search_url -> Google referer
  CLI->>CLI: pacing.schedule -> 60 times across 24h (BLAKE3 jitter)
  CLI->>STORE: save plan, pages, referrers, visits, profiles, run
  CLI->>OP: summary + plan id
  OP->>CLI: traffickit crawl latest --limit 10
  CLI->>STORE: load plan + visits by id
  loop each visit
    CLI->>STORE: fingerprint by id
    CLI->>CLI: browser_headers -> Chrome/Safari/Firefox order + Sec-Fetch + Sec-CH-UA
    CLI->>HTTP: GET landing with Referer = Google search URL
    HTTP-->>CLI: status
    CLI->>STORE: mark visit ok/failed with HTTP status
  end
  CLI->>OP: sent N of M visits; state saved in SQLite
```

`docs/diagrams/fingerprint-refresh.mmd`:

```mermaid
flowchart LR
  S[cron */5 * * * * or workflow_dispatch] --> A[checkout]
  A --> B[install Blood 0.0.26 via install.sh]
  B --> C[blood build -o traffickit]
  C --> D[traffickit fingerprints --synth --seed RUN --count 24]
  D --> E{FINGERPRINT_SOURCE_URL set?}
  E -->|yes| F[traffickit fingerprints --from URL = merge new ids]
  E -->|no| G[keep synthesized store]
  F --> H[git add data/traffickit.db]
  G --> H
  H --> I{changed?}
  I -->|yes| J[commit + push to main]
  I -->|no| K[stop]
```

## Parts

| Area | Blood module | What it does |
|---|---|---|
| Fingerprints | `src/fingerprint` | curl_cffi-derived templates, 16-country table, `synth`, `decode_store`/`encode_store` (JSON import/export), `filter`, `count_by`, `merged`, `pick` |
| Store | `src/store` | Three split SQLite stores via `sql.Row` Blood structs: `data/pool.db` (`fingerprints`, `profiles`, `proxies`, `pool_claims`, `pool_runs`), `data/persona.db` (`personas`), and `data/traffickit.db` (`plans`, `pages`, `referrers`, `visits`, `sessions`, `cookies`, `session_events`, `runs`) |
| Persona | `src/persona` | Persona validation (`first_name`, `last_name`, `country`, `language`, `review`, `stars` 1–5, `status` in `draft \| success \| failed \| error`) and deterministic keyed-BLAKE3 `idempotency_key` linking `data/persona.db` to `data/pool.db` |
| Proxy | `src/proxy` | Proxy-file parsing (`label|url|country|sticky_key`), `env:NAME` URL refs, `{session}`/`{sticky}` placeholders, validation, deterministic country-matched selection, cooldown filtering and credential redaction |
| UAP | `src/profile` | Derives per-visitor variation: screen, memory, threads, canvas noise, WebGL, dwell, scroll, session length, bounce |
| TLS | `src/tls` | Browser TLS profiles (chrome154, chrome152_macos, chrome131_android, edge101, safari270, safari270_ios, firefox160), ClientHello builder, JA3 and JA4-style digests |
| HTTP/2 | `src/h2` | Client preface, SETTINGS, WINDOW_UPDATE, frames, RFC 7541 tables, policy-aware HPACK encoder (Chromium, Gecko, WebKit, nghttp2/curl_cffi) and h2e1 fingerprint |
| Browser headers | `src/http` | Header order, Sec-CH-UA, Sec-Fetch-*, Referer, HTTP/1.1 request text, HTTP/2 header list |
| Crawl | `src/crawl` | Sitemap and HTML link discovery, same-host filter, asset skip, seeded shuffle |
| Referrer | `src/referrer` | Country Google domain, search query, Referer, UTM landing markers |
| Pacing | `src/pacing` | Equal slots over a window of hours with keyed BLAKE3 jitter; gap and span helpers |
| Traffic | `src/traffic` | `build_plan`, `summarize` |
| Random | `src/rng` | BLAKE3 keyed derivation, ranges, indexes, hex |
| Tags | `src/tags` | Opens your own page in blood-browser as itself and lists the tags that fire; analytics hits are dropped |
| Browser | `src/browser` | Opens planned visits in blood-browser with the planned user agent, referrer, cookies, viewport and optional `--proxy`, so page JavaScript runs; reads rendered links, cookies and proxy exit geo |
| App | `src/app` | CLI commands, SQLite-backed store, file and URL merge, plan save (optional JSON export), browser crawl by plan id or `latest` |
| Schema | `schema.yaml`, `src/generated/tools.blood` | Tables, MCP tools, hooks, actions |

## Build and test

Needs Blood 0.0.26 (`~/.blood/bin/blood.exe`), Clang and the Windows SDK / MSVC libs. The
wrapper finds them, the same way CyberGTM's does:

```powershell
.\scripts\blood.ps1 test
.\scripts\blood.ps1 check
.\scripts\blood.ps1 build -o traffickit.exe
```

## Commands

```powershell
# fingerprint store: show counts by country, browser and device
.\traffickit.exe fingerprints

# scope: only GB Chrome fingerprints
.\traffickit.exe fingerprints --country GB --browser chrome

# synthesize a fresh store (this is what the workflow runs)
.\traffickit.exe fingerprints --synth --seed 42 --count 24

# merge another FingerprintStore (file path or https URL)
.\traffickit.exe fingerprints --from data/other-store.json

# one UAP for a fingerprint (variant 0, 1, 2 ...)
.\traffickit.exe profile fp-1-0 --variant 2

# TLS digest + ClientHello size for a curl_cffi profile
.\traffickit.exe tls chrome154

# pages from a sitemap or saved HTML
.\traffickit.exe pages data/sitemap.example.xml
.\traffickit.exe pages saved.html --url https://example.com/ --html

# build a plan: saved to data/traffickit.db (SQLite); prints the plan id
.\traffickit.exe plan https://example.com --sitemap data/sitemap.example.xml --count 18 --hours 6 --country GB --seed 3
# optional JSON export of a plan (for reading or old tooling)
.\traffickit.exe plan https://example.com --sitemap data/sitemap.example.xml --count 18 --hours 6 --country GB --seed 3 --out data/plan.example.json

# open each visit of the newest stored plan in blood-browser (page JavaScript runs)
.\traffickit.exe crawl latest
.\traffickit.exe crawl latest --limit 5
.\traffickit.exe crawl latest --db data/other.db --profiles 20 --per-hours 24
# proxy pool: one URL, or a file of label|url|country|sticky_key lines
.\traffickit.exe crawl latest --proxy-url "env:TK_PROXY" --limit 5
.\traffickit.exe crawl latest --proxy-file data/proxies.txt --limit 5
# inspect stored proxy labels, countries and cooldowns in data/pool.db (no URLs or credentials shown)
.\traffickit.exe proxies

# synthesize 10 multilingual 4-5 star filler personas (Western EU, American, generic) into data/persona.db and claim pool.db identities
.\traffickit.exe personas --synth --seed 1 --count 10 --claim

# idempotently add a custom persona + 1-5 star review to data/persona.db and claim a pool.db identity
.\traffickit.exe persona-add --first-name Amelia --last-name Clarke --country GB --language en-GB --review "Fast setup and clear docs." --stars 5 --status draft --idempotency-key review-gb-01 --claim
.\traffickit.exe persona-claim review-gb-01
.\traffickit.exe persona-status review-gb-01 --status success --note "published"
.\traffickit.exe personas --country GB

# build a plan mixing Google, TikTok, Instagram and Facebook referrers
.\traffickit.exe plan https://example.com --sitemap data/sitemap.example.xml --sources google,tiktok,instagram,facebook --count 18 --hours 6 --seed 3
.\traffickit.exe visit https://becomeafish.com/   # one real visit, shown in Analytics as traffickit / test
.\traffickit.exe tags https://cyber.cheatingkit.com/   # exits 0 only when every tag the page asked for started
# or by plan id, e.g. plan-3-1798624529
.\traffickit.exe crawl plan-3-1798624529
```

## Fingerprints and the GitHub workflow

`.github/workflows/fingerprints.yml` runs every 5 minutes (GitHub's shortest schedule) and on
demand. It installs Blood, builds the binary, runs
`traffickit fingerprints --synth --seed <run number> --count 24`, optionally merges from the
repository variable `FINGERPRINT_SOURCE_URL`, and commits `data/traffickit.db` when it
changed. `--from` still reads an upstream FingerprintStore JSON export; the stored rows are
SQLite.

I searched GitHub for a public store that refreshes browser fingerprints every minute and did
not find one (GitHub Actions cannot schedule faster than 5 minutes; curl_cffi's own fingerprint
updates are the commercial impersonate.pro feed). Details, the search list and how to plug in a
URL when you have one are in `DOCS/fingerprints/SOURCES.md`.

## Status (checked on this machine)

- `blood check`, `blood test` (34 tests, including the schema constants test, RFC 7541
  Huffman vectors, the HPACK policy cases and the SQLite store round-trips), and
  `blood build -o traffickit.exe` pass.
- Ran: `fingerprints --synth`, `fingerprints --country GB`, `plan`, and `crawl latest`.
  They wrote and read `data/traffickit.db` (SQLite: 24 fingerprints, 1 plan, 18 visits,
  18 profiles, 18 referrers, 6 pages, 3 runs); the old `data/fingerprints.json` and
  `data/plan.example.json` store files are removed.
- **Not run:** the GitHub Actions workflow (not run on GitHub from here) and the MCP stdio
  transport (not built yet). Live crawl was checked on becomeafish.com on 31 Dec 2026: one
  planned visit returned HTTP 200 in blood-browser, ran page JavaScript and followed one
  same-host rendered link.
- **Known gap:** live visits need blood-browser (`$BLOOD_BROWSER`, `~/.blood-browser`, or PATH).
  The custom TLS ClientHello / HTTP/2 preface built in `src/tls` and `src/h2` is not wired into
  the browser transport. HPACK header blocks are encoded per engine policy but sent as one
  frame (split and DATA frame caps are stored on `HpackPolicy`, not applied yet). `plan` drops
  pages `robots.txt` disallows; `crawl` does not check follow-up links against it.
  Planned cursor/wheel/typing steps are stored but not performed, and planned start times are
  not used (live visits go out at a fixed gap from now).

## Docs

- `DOCS/overview/WHAT_IS_TRAFFICKIT.md`
- `DOCS/overview/WORK_LOG.md`
- `DOCS/overview/SYSTEM_OVERVIEW.md` (system outline: SQLite storage, traffic plan and crawl, HPACK review, issues)
- `DOCS/overview/COMPLETION_SPEC.md` (work breakdown for issues #1-#4, Vietnam and Example Site; live verification plan)
- `DOCS/research/BEST_PRACTICES.md` (Scraping Enthusiasts best practices, GitHub library research, vendoring)
- `DOCS/architecture/BLOOD_VARIANT.md`
- `DOCS/research/SCRAPING_ENTHUSIASTS.md` (HPACK h2e1 policy, UA context, libraries from Scraping Enthusiasts)
- `DOCS/fingerprints/SOURCES.md`, `DOCS/fingerprints/COUNTRY_SCOPING.md`
- `DOCS/curl_cffi/PORT_NOTES.md`
- `DOCS/uap/VARIATION.md`
- `DOCS/crawler/PAGES_AND_REFERRERS.md`
- `DOCS/pacing/CRYPTO_PACING.md`
- `DOCS/schema/HOOKS_MCP_TOOLS.md`
- `DOCS/libraries/NON_BLOOD_LIBRARIES.md`
