# UAP variation

A fingerprint fixes the browser identity. A User Agent Profile (UAP) adds what changes between
two real visitors with the same browser: window vs screen size, memory, CPU threads, touch
points, canvas noise, WebGL vendor/renderer, dwell time, scroll depth, session length and
bounce chance. `profile.derive(fp, seed)` in `src/profile/profile.blood` builds one; the same
inputs always give the same profile and a new seed changes it.

| Field | How it is derived |
|---|---|
| viewport | From the fingerprint template (e.g. Chrome Windows 1536x864, iPhone 393x852) |
| screen | Desktop: viewport + 240..420 wide and 80..200 high. Touch: equal to viewport |
| device_memory_gb | Desktop [4, 8, 16], touch [4, 6, 8], chosen by keyed index |
| hardware_concurrency | [4, 8, 12, 16] |
| touch_points | 5 on mobile/tablet, 0 on desktop |
| canvas_noise | 1..999983 |
| webgl_vendor / renderer | By OS and browser (Apple, Qualcomm, Google/NVIDIA ANGLE, Mozilla) |
| dwell_min_ms / dwell_max_ms | Desktop base 7s..38s; mobile 3s..18s, widened by seed |
| scroll_min_pct / scroll_max_pct | 25..45 min, 60..98 max |
| pages_min / pages_max | 2..4 min, +2..6 max |
| bounce_pct | 12..42 |
| referrer_style | `google_organic` |

`profile.variants(fp, count, seed)` makes many UAPs for one fingerprint. `build_plan` derives a
different UAP for every visit and writes per-visit dwell, scroll and pages into the plan using
the UAP's ranges, so two visits never share a full profile id.

Inspect one: `traffickit profile fp-1-0` or `traffickit profile fp-1-0 --variant 3`.
