# What TrafficKit is

TrafficKit is a Blood monorepo for planning and running browser-like visits to a target website.
It is the same kind of project tree as REPOS/CyberGTM (one folder per area, dotted namespaces,
`schema.yaml`, `scripts/blood.ps1`), but its job is traffic planning rather than GTM search.

It does five things, all in Blood:

1. **Keeps a fingerprint store.** The SQLite file `data/traffickit.db` (table `fingerprints`,
   read and written through `sql.Row` Blood structs in `src/store`) holds browser identities: browser,
   engine, OS, device, country/locale/time zone, user agent, client hints, TLS profile name,
   JA3 and JA4-style digests, HTTP/2 settings and header order. Templates come from the
   curl_cffi browser targets vendored in `vendors/curl_cffi`; `fingerprints --synth` makes a
   fresh set and `fingerprints --from URL` merges another store.
2. **Scopes fingerprints by country.** Each fingerprint carries a country; `--country`, `--browser`
   and `--device` filter the pool, and the summary counts how many fingerprints exist per country.
3. **Derives User Agent Profiles (UAPs).** For each visit, a fingerprint is extended with
   per-visitor variation: screen size, memory, CPU threads, touch points, canvas noise, WebGL
   strings, dwell time, scroll depth, pages per session and bounce chance.
4. **Turns a site into pages and a plan.** `pages` reads a sitemap or saved HTML and keeps
   same-host page links. `plan` puts the pages in random order per cycle, assigns one profile per
   visit, builds a country-matched Google search referrer, adds
   `utm_source=google&utm_medium=organic&utm_campaign=organic` to the landing URL, and spreads
   the visits over a number of hours using keyed BLAKE3 jitter.
5. **Runs a plan.** `crawl` is a dry run by default. With `--live` it sends each visit as a GET
   with browser-ordered headers, the Google Referer and the matching User-Agent through Blood's
   own HTTP client (`pkg/http`). It only visits same-host pages from the plan.

The Blood variant of curl_cffi lives under `src/tls` and `src/h2`: a TLS 1.3 ClientHello builder
with per-browser cipher/extension order and GREASE, JA3 and JA4-style digests, an HTTP/2 client
connection preface (SETTINGS, WINDOW_UPDATE) and a policy-aware HPACK header encoder that
follows each engine's representation choices (Chromium, Gecko, WebKit, nghttp2/curl_cffi),
with RFC 7541 Huffman coding and the h2e1 policy fingerprint. The browser header layer is
`src/http/browser.blood`. Research: `DOCS/research/SCRAPING_ENTHUSIASTS.md`.

## What is real today and what is not

| Part | State |
|---|---|
| Fingerprint store, synth, merge, country scope | Works, covered by tests |
| UAP derivation | Works, covered by tests |
| TLS ClientHello + JA3/JA4 digest builder | Works, covered by tests |
| HTTP/2 preface + header block builder | Works, covered by tests |
| Browser header builder and request text | Works, covered by tests |
| Sitemap/HTML page discovery and shuffle | Works, covered by tests |
| Google referrer and UTM landing | Works, covered by tests |
| Keyed BLAKE3 pacing over hours | Works, covered by tests |
| Plan build + summary + dry-run crawl | Works, run from the CLI |
| Live crawl | Uses Blood `pkg/http` with browser headers. The custom ClientHello is **not yet wired into the socket layer**; live requests do not send the custom TLS fingerprint. |
| GitHub Actions fingerprint refresh | Workflow written; runs Blood on a Ubuntu runner and commits the store. Not yet run on GitHub from this machine. |
| MCP server transport | `schema.yaml` defines the MCP tools and their CLI commands. No separate MCP stdio server is built yet. |
| Hooks | Hook definitions are in `schema.yaml` (same event shape as log's hooks); the host plugin that fires them is not in this repo. |
| Fresh external fingerprint store | Not found yet. See `DOCS/fingerprints/SOURCES.md`. |

## Safe use

Only plan or crawl sites you own or have explicit permission to test. `crawl` is dry-run unless
`--live` is given, it only sends GET requests to pages of one host from the plan, and it sends no
forms, cookies or credentials. It does not yet read `robots.txt`, and a Referer/UTM marker is
metadata, not proof that a visit came from Google. See `DOCS/safety/RULES.md`.
