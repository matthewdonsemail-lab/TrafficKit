# Live crawl has one GET per visit, no cookies, no proxy affinity and no behaviour

> **Status, 31 Dec 2026.** Partly out of date. `crawl --live` now keeps cookies per session,
> waits the planned dwell, opens same-host follow-up pages in blood-browser with page
> JavaScript running, and stops on 403/429. Still true: no proxy, and the planned
> cursor/wheel/typing steps are not performed.

## Summary

A planned visit stores a visitor id, dwell time, scroll percentage, pages-in-session and
bounce percentage in the `visits` table. `crawl --live` sends one GET per visit, opens no
cookie jar, keeps no session across visits, uses no proxy, and ignores the dwell, scroll and
follow-up page fields. Sites that score IP reputation, cookies and behaviour see a stream of
single requests with fresh state. That contradicts the plan rows and the common advice in
Scraping Enthusiasts.

## Direct sources (Scraping Enthusiasts)

- Discord message, JWriter20, 28 Nov 2025, `#stealth-issues`,
  [`1444060976369369219`](https://discord.com/channels/737009125862408274/737010875960918058/1444060976369369219):
  > I would recommend first isolating the detection vector: 1. Is it your proxy? ... 2. Are
  > you sending behavioral signals? Are there realistic delays and acceleration patterns in
  > your scrolling and typing?
- Discord message, Driftstack, 17 Dec 2026, `#general`,
  [`1582930249321021453`](https://discord.com/channels/737009125862408274/737009125862408277/1582930249321021453):
  > pass the same proxy you use for the session. reCAPTCHA v2 Enterprise scores by IP
  > reputation and behavior, so a token solved on the solver's datacenter IP and then
  > submitted from your residential IP looks inconsistent.
- Discord message, JWriter20, 14 Oct 2026, `#general`,
  [`1560031643551539313`](https://discord.com/channels/737009125862408274/737009125862408277/1560031643551539313):
  > Just age profiles with an ISP proxy and keep the fingerprint consistent.
- Discord message, greggyNapalm, 28 Oct 2024,
  [`1300378881068372050`](https://discord.com/channels/737009125862408274/965541789186531348/1300378881068372050):
  > 1. Create a sticky proxy session - a proxy URL that will force the proxy to use the same
  > ipaddr. 2. Get cookies ... 3. Make the HTTP requests ... copying cookies, and other headers.
- Discord message, Socks Market, 17 Aug 2026,
  [`1538984457258795149`](https://discord.com/channels/737009125862408274/762540117377286154/1538984457258795149):
  a diagnostic is needed because "just use residential proxies" is wrong most of the time;
  TLS fingerprint, IP type and rate limiting are separate causes.

## What exists now

- `visits` rows hold `session` (same value as `visitor`), `dwell_min_ms`,
  `scroll_pct`, `pages_in_session`, `bounce_pct`, `page`, `landing`, `referer`.
- `src/traffic/traffic.blood` gives every visit its own visitor/session id and one page.
- `src/pacing/pacing.blood` spreads visit times over hours with BLAKE3 jitter; it does not
  pace actions inside one session.
- `do_crawl` loads visits by plan id or `latest`, sends one GET per visit, marks
  `visits.state`, `http_status` and `note`, and records a `runs` row. There are no cookies,
  no redirect following recorded, no second page load, no dwell wait, no proxy, no retry on
  403/429 and no per-IP rate budget.
- The fingerprint row has `country`, `locale` and `timezone`, but the plan has no proxy or
  IP field, so timezone and geo consistency against the exit IP cannot be checked.

## Acceptance

- [ ] One session per visitor id: reuse cookies across its visits and pages, with a cookie
      jar stored per plan/session.
- [ ] A sticky proxy/IP field on the profile and plan, one IP per session, with a CONNECT
      tunnel that preserves TLS and HTTP/2.
- [ ] Honour `dwell_min_ms`, `scroll_pct` and `pages_in_session`: follow same-host links
      for the session, with per-action pacing derived from BLAKE3 slots.
- [ ] Handle 403/429 explicitly: back off, lower the rate for that IP, and do not retry
      immediately with a new proxy.
- [ ] Check the fingerprint's `country`, `locale` and `timezone` against the proxy exit
      before a session starts.
- [ ] Store per-session state and blocked/rate-limited outcomes in SQLite so the next plan
      can avoid burned IPs and profiles.

---

Filed: https://github.com/matthewdonsemail-lab/TrafficKit/issues/3
