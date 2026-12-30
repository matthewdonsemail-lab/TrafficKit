# TrafficKit

**Browser-profile traffic planning in [Blood](https://github.com/anomalyco/blood).**

TrafficKit is a Blood monorepo, laid out like `REPOS/CyberGTM` (one folder per area, types and
constants in their own files, dotted namespaces, `schema.yaml`, `scripts/blood.ps1`), that keeps
a fingerprint store, derives User Agent Profiles (UAPs), builds browser-faithful TLS / HTTP/2 /
header identities, turns a site's pages into a random-order plan with Google referrers, and
spreads the visits over hours with keyed BLAKE3.

It uses **Blood only**: the dependency list is Blood's own `http` package; `vendors/curl_cffi`
is a reference clone of curl_cffi whose browser targets the Blood code mirrors.

## Architecture

The diagrams live in `docs/diagrams/*.mmd`. GitHub does not import `.mmd` files directly, so the
same source is shown here as Mermaid blocks (GitHub renders them).

`docs/diagrams/architecture.mmd`:

```mermaid
flowchart TD
  T[Target site] -->|sitemap.xml or saved HTML| P[crawl: pages, same host, no assets]
  D[(data/fingerprints.json)] -->|scope by country / browser / device| F[fingerprint: pool + counts]
  TPL[fingerprint.catalog: curl_cffi templates] -->|synth seed| D
  GH[GitHub Actions: fingerprints.yml every 5 min] -->|blood run synth + optional merge| D
  P --> TR[traffic.build_plan]
  F --> TR
  U[profile.derive: UAP per visitor] --> TR
  R[referrer: Google search URL + utm markers] --> TR
  PA[pacing: keyed BLAKE3 slots over hours] --> TR
  C[crawl.shuffle: random page order per cycle] --> TR
  TR --> PLAN[Plan JSON: visits with at, page, landing, referer, profile]
  PLAN -->|crawl --live| H[http.browser: headers + TLS/H2 identity]
  H --> NET[Blood pkg/http client: GET same-host pages]
  NET --> V[(visits / runs)]
  TLS[tls: ClientHello + JA3/JA4] --> H
  H2[h2: preface, SETTINGS, PRIORITY, headers] --> H
```

`docs/diagrams/visit-lifecycle.mmd`:

```mermaid
sequenceDiagram
  participant OP as Operator / agent
  participant CLI as traffickit (Blood)
  participant STORE as data/fingerprints.json
  participant HTTP as Target site
  OP->>CLI: traffickit plan https://site --sitemap sitemap.xml --count 60 --hours 24 --country GB
  CLI->>STORE: load + filter fingerprints (country GB)
  CLI->>CLI: pages = sitemap -> same-host URLs
  CLI->>CLI: profile.derive(fp, seed) -> UAP variation
  CLI->>CLI: referrer.keyword + search_url -> Google referer
  CLI->>CLI: pacing.schedule -> 60 times across 24h (BLAKE3 jitter)
  CLI->>OP: summary + Plan JSON (dry run)
  OP->>CLI: traffickit crawl plan.json --live --limit 10
  loop each visit
    CLI->>STORE: fingerprint by id
    CLI->>CLI: browser_headers -> Chrome/Safari/Firefox order + Sec-Fetch + Sec-CH-UA
    CLI->>HTTP: GET landing with Referer = Google search URL
    HTTP-->>CLI: status
  end
  CLI->>OP: sent N of M visits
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
  F --> H[git add data/fingerprints.json]
  G --> H
  H --> I{changed?}
  I -->|yes| J[commit + push to main]
  I -->|no| K[stop]
```

## Parts

| Area | Blood module | What it does |
|---|---|---|
| Fingerprints | `src/fingerprint` | curl_cffi-derived templates, 16-country table, `synth`, `load`/`save`, `filter`, `count_by`, `merged`, `pick` |
| UAP | `src/profile` | Derives per-visitor variation: screen, memory, threads, canvas noise, WebGL, dwell, scroll, session length, bounce |
| TLS | `src/tls` | Browser TLS profiles (chrome154, chrome152_macos, chrome131_android, edge101, safari270, safari270_ios, firefox160), ClientHello builder, JA3 and JA4-style digests |
| HTTP/2 | `src/h2` | Client preface, SETTINGS, WINDOW_UPDATE, PRIORITY, frames, literal HPACK header block |
| Browser headers | `src/http` | Header order, Sec-CH-UA, Sec-Fetch-*, Referer, HTTP/1.1 request text, HTTP/2 header list |
| Crawl | `src/crawl` | Sitemap and HTML link discovery, same-host filter, asset skip, seeded shuffle |
| Referrer | `src/referrer` | Country Google domain, search query, Referer, UTM landing markers |
| Pacing | `src/pacing` | Equal slots over a window of hours with keyed BLAKE3 jitter; gap and span helpers |
| Traffic | `src/traffic` | `build_plan`, `summarize` |
| Random | `src/rng` | BLAKE3 keyed derivation, ranges, indexes, hex |
| App | `src/app` | CLI commands, file and URL merge, plan write, dry/live crawl |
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

# build a plan: pages in random order, Google referrers, paced over hours
.\traffickit.exe plan https://example.com --sitemap data/sitemap.example.xml --count 18 --hours 6 --country GB --seed 3 --out data/plan.example.json

# dry-run a plan (default); add --live to send GETs through the Blood HTTP client
.\traffickit.exe crawl data/plan.example.json
.\traffickit.exe crawl data/plan.example.json --live --limit 5
```

## Fingerprints and the GitHub workflow

`.github/workflows/fingerprints.yml` runs every 5 minutes (GitHub's shortest schedule) and on
demand. It installs Blood, builds the binary, runs
`traffickit fingerprints --synth --seed <run number> --count 24`, optionally merges from the
repository variable `FINGERPRINT_SOURCE_URL`, and commits `data/fingerprints.json` when it
changed.

I searched GitHub for a public store that refreshes browser fingerprints every minute and did
not find one (GitHub Actions cannot schedule faster than 5 minutes; curl_cffi's own fingerprint
updates are the commercial impersonate.pro feed). Details, the search list and how to plug in a
URL when you have one are in `DOCS/fingerprints/SOURCES.md`.

## Status (checked on this machine)

- `blood check`, `blood test` (23 tests, including the schema constants test), and
  `blood build -o traffickit.exe` pass.
- Ran: `fingerprints --synth`, `fingerprints`, `profile`, `tls`, `pages`, `plan`, and dry-run
  `crawl` on `data/plan.example.json`. These produced `data/fingerprints.json` and
  `data/plan.example.json`.
- **Not run:** `crawl --live` (no network request was sent), the GitHub Actions workflow (not
  run on GitHub from here), and the MCP stdio transport (not built yet).
- **Known gap:** live requests use Blood `pkg/http` with browser headers; the custom TLS
  ClientHello / HTTP/2 preface built in `src/tls` and `src/h2` is not yet wired into the socket
  layer. `robots.txt` is not checked. Both are stated in `schema.yaml` and the docs.

## Docs

- `DOCS/overview/WHAT_IS_TRAFFICKIT.md`
- `DOCS/architecture/BLOOD_VARIANT.md`
- `DOCS/fingerprints/SOURCES.md`, `DOCS/fingerprints/COUNTRY_SCOPING.md`
- `DOCS/curl_cffi/PORT_NOTES.md`
- `DOCS/uap/VARIATION.md`
- `DOCS/crawler/PAGES_AND_REFERRERS.md`
- `DOCS/pacing/CRYPTO_PACING.md`
- `DOCS/schema/HOOKS_MCP_TOOLS.md`
- `DOCS/libraries/NON_BLOOD_LIBRARIES.md`
- `DOCS/safety/RULES.md`

## Rules

Use TrafficKit only on sites you own or have permission to test. Live crawl is opt-in, GET only,
same host, and marked in `schema.yaml` as not yet checking `robots.txt`. See
`DOCS/safety/RULES.md`.
