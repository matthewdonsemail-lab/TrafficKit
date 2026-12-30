# Layout and Blood conventions

The tree follows REPOS/CyberGTM:

```
src/
  app/        main.blood (CLI), types.blood (Cmd), constants.blood
  fingerprint/ types.blood, constants.blood, catalog.blood (templates + countries), fingerprint.blood
  profile/    types.blood, constants.blood, profile.blood
  tls/        types.blood, tls.blood
  h2/         types.blood, h2.blood
  http/       types.blood, browser.blood
  crawl/      types.blood, constants.blood, crawl.blood
  referrer/   constants.blood, referrer.blood
  pacing/     constants.blood, pacing.blood, extra.blood
  traffic/    types.blood, traffic.blood
  rng/        rng.blood
  generated/  tools.blood (constants from schema.yaml)
```

- One folder per area; types and constants sit in their own files.
- Namespaces are dotted after the package name: `traffickit.fingerprint`, `traffickit.tls`,
  `traffickit.crawl`, and so on. The root app namespace is `traffickit` (entry `traffickit.main`).
- Functions declare `needs` (services) and `fails` (errors), the same style as CyberGTM.
- All randomness is deterministic and comes from `traffickit.rng`: BLAKE3 keyed derivation over
  `(seed, counter)` with a domain salt. Plans can be rebuilt byte for byte from their seed.
- There is no Python, TypeScript, Bun or shell job in the build or runtime. `vendors/curl_cffi`
  is a read-only reference clone. The only dependency in `package.blood` is Blood's own `http`.

## Data flow

1. `fingerprint.catalog` holds curl_cffi-derived templates and a 16-country table.
   `fingerprint.synth(seed, count, now)` pairs templates with countries; `fingerprint.load/save`
   read and write `data/fingerprints.json`; `filter` / `count_by` scope the store.
2. `profile.derive(fp, seed)` builds a UAP for one visit.
3. `crawl.parse_sitemap` / `extract_links` / `shuffle` turn site pages into a random-order list.
4. `referrer.keyword` + `search_url` produce a Google search referrer per country;
   `organic_landing` adds the Google organic markers to the target URL.
5. `pacing.schedule` places each visit in its own equal slot across the window with keyed jitter.
6. `traffic.build_plan` joins all of the above into `Plan` (JSON), with `Visit` rows.
7. `http.build_request` / `browser_headers` and `h2` produce the browser request for a visit.
8. `app.main` exposes this as CLI commands and wraps `schema.yaml`'s MCP tools and actions.

## Build

```powershell
.\scripts\blood.ps1 test
.\scripts\blood.ps1 check
.\scripts\blood.ps1 build -o traffickit.exe
```

`scripts/blood.ps1` is the same wrapper CyberGTM uses: it finds Blood, Clang and the MSVC/Windows
SDK libraries so native tests and builds run on Windows.
