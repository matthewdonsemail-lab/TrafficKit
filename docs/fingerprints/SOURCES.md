# Where fingerprints come from

## What I searched

I searched with `gh` (GitHub CLI) on 30 December 2026 for a public store that refreshes browser
fingerprints every minute from GitHub Actions:

- repository and code searches for "fingerprints", "fresh fingerprints", "fingerprints every
  minute", "tls fingerprints", "ja3 ja4", "browser fingerprints", "curl_cffi fingerprints",
  "fingerprint updater", "uap user agent profiles".
- workflow code searches for `cron "* * * * *"` / `"*/1 * * * *"` combined with fingerprint,
  tls, ja3, user-agent, impersonate, fingerprints.json.
- the user's own repos and stars, `lexiforest` (curl_cffi) repos and `apify/fingerprint-suite`.
- `vendors/curl_cffi` docs, including `docs/fingerprints.rst`.

## What I found

- **No public GitHub repository that refreshes browser fingerprints every minute was found.**
- GitHub Actions' shortest schedule is every 5 minutes (`*/5 * * * *`), and scheduled runs are
  often delayed; a minute-cadence store cannot run on GitHub's shared schedule alone.
- curl_cffi's own fingerprint updates are a commercial feed: `impersonate.pro` (weekly updates,
  API key, `curl-cffi update`), documented in `vendors/curl_cffi/docs/fingerprints.rst`.
  Open-source curl_cffi ships the browser targets in `curl_cffi/const.py` and
  `curl_cffi/requests/impersonate.py` (e.g. chrome154, chrome152_macos, chrome131_android,
  edge101, safari270, safari270_ios, firefox160, tor145).
- `apify/fingerprint-suite` generates headers/fingerprints from Bayesian networks in JS; it is
  a generator, not a minute store.
- `lexiforest/imp-tcp` has fingerprint JSON files (`fingerprints/linux.json`, `mac.json`,
  `win.json`) but they are TCP/IP stack captures, not browser UAP records.

## What TrafficKit does instead

1. **Synthesized store (works today).** `fingerprint.catalog` mirrors the curl_cffi targets and a
   16-country table. `traffickit fingerprints --synth --seed N --count 24` makes a fresh store
   in the SQLite table `fingerprints` (`data/traffickit.db`) with new ids and refreshed time.
   The seed comes from the GitHub run number, so each workflow run produces a different set.
2. **Workflow (.github/workflows/fingerprints.yml).** Every 5 minutes (GitHub's minimum) it
   checks out the repo, installs Blood, builds the binary, runs `fingerprints --synth`, and
   commits `data/traffickit.db` when it changed. It holds `contents: write` only.
3. **Upstream merge (ready when a URL is known).** Set the repository variable
   `FINGERPRINT_SOURCE_URL` to a FingerprintStore JSON export URL (same shape as
   `fingerprint.encode_store` output). The workflow then runs
   `traffickit fingerprints --from "$URL"`; records with existing ids are kept once and new ids
   are appended (see `fingerprint.merged`). `data/sources.json` records the current list (empty).

If you know the store name you meant, add its raw JSON URL to `data/sources.json` and set the
repository variable; no Blood code change is needed.

## Fingerprint shape

See `src/fingerprint/types.blood`. A record has: id, browser, version, engine, os, device,
country, locale, accept_language, timezone, user_agent, platform, sec_ch_ua* (Chromium),
viewport, tls_profile (curl_cffi name), ja3, ja4, h2_settings (6 values), h2_window_update,
header_order, source and refreshed_at.
