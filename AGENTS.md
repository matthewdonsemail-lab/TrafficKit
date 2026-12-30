# TrafficKit

A Blood monorepo for browser-profile traffic planning: it keeps a fingerprint store, derives
User Agent Profiles (UAPs) from it, builds browser-faithful TLS / HTTP/2 / header identities,
turns a target site's pages into a random-order crawl plan with Google referrers, and paces the
visits over hours with keyed BLAKE3. Everything runs in Blood, using only Blood's own packages
and standard library. See `README.md`.

## Where to look

| You want to | Read |
|---|---|
| What TrafficKit is and how the parts fit | `README.md`, `DOCS/overview/WHAT_IS_TRAFFICKIT.md` |
| How the Blood modules are laid out | `DOCS/architecture/BLOOD_VARIANT.md` |
| Where fingerprints come from | `DOCS/fingerprints/SOURCES.md`, `DOCS/fingerprints/COUNTRY_SCOPING.md` |
| What was ported from curl_cffi and what is not wired yet | `DOCS/curl_cffi/PORT_NOTES.md` |
| How UAP variation works | `DOCS/uap/VARIATION.md` |
| Pages, random order, Google referrers | `DOCS/crawler/PAGES_AND_REFERRERS.md` |
| Crypto pacing over hours | `DOCS/pacing/CRYPTO_PACING.md` |
| schema.yaml, hooks, MCP tools, actions | `DOCS/schema/HOOKS_MCP_TOOLS.md` |
| Libraries outside Blood we mirror | `DOCS/libraries/NON_BLOOD_LIBRARIES.md` |
| Safe use | `DOCS/safety/RULES.md` |

## Build and check

```powershell
.\scripts\blood.ps1 test
.\scripts\blood.ps1 check
.\scripts\blood.ps1 build -o traffickit.exe
```

```powershell
.\traffickit.exe fingerprints --synth --seed 1 --count 24
.\traffickit.exe plan https://example.com --sitemap data/sitemap.example.xml --count 18 --hours 6 --country GB --out data/plan.example.json
.\traffickit.exe crawl data/plan.example.json
```

Rules:

- Write Blood only. No Python, TypeScript, shell or other runtime does a job inside the project;
  `vendors/` holds reference copies of outside libraries (curl_cffi) for reading, not for running.
- One folder per area under `src/`; types and constants live in their own files; namespaces are
  dotted (`traffickit.<area>`), the same tree style as REPOS/CyberGTM.
- `schema.yaml` is the source for tables, MCP tools, hooks and actions; `src/generated/tools.blood`
  holds the tool constants and must match it.
- `crawl` is a dry run unless `--live` is passed. Do not crawl a site you do not own or have
  permission to test.
