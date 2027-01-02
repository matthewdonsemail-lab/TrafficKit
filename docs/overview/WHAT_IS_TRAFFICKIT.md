# What TrafficKit is

TrafficKit drives traffic to a website. It opens the site's pages in a real browser engine
(blood-browser), each visit under a made-up browser profile and with a Google search page as
the `Referer`, lets the page's own JavaScript run so the site's analytics records the visit, and
spreads the visits over hours. To the site and its analytics these visits look like visitors who
clicked a Google organic result. Nothing in the request marks them as TrafficKit, and none of
them is a person.

It is a Blood monorepo laid out like REPOS/CyberGTM (one folder per area, dotted namespaces,
`schema.yaml`, `scripts/blood.ps1`).

## What each command does

1. **`fingerprints` keeps a fingerprint store.** The SQLite file `data/traffickit.db` (table
   `fingerprints`, read and written through `sql.Row` structs in `src/store`) holds browser
   identities: browser, engine, OS, device, country/locale/time zone, user agent, client hints,
   TLS profile name, JA3 and JA4-style digests, HTTP/2 settings and header order. They are
   generated from the curl_cffi browser templates in `vendors/curl_cffi`
   (`fingerprints --synth`), or merged from another store (`fingerprints --from URL`). They are
   not captured from real users.
2. **Country scoping.** `--country`, `--browser` and `--device` pick which fingerprints a plan
   uses.
3. **User Agent Profiles (UAPs).** Each visit gets a profile derived from one fingerprint, with
   per-visitor variation: screen size, viewport, memory, CPU threads, touch points, canvas
   noise, WebGL strings, dwell time, scroll depth, pages per session and bounce chance.
4. **`plan` builds the visits.** It reads the site's sitemap (or saved HTML), drops pages that
   `robots.txt` disallows, takes search queries from each page's title/headings/meta (or from an
   owner `--queries` file), and puts the pages in random order. Each visit gets its own visitor
   and session id, one profile, a country Google search URL for its query as `Referer` (for
   example `https://www.google.com.vn/search?q=...&hl=vi`), the page URL unchanged as landing
   (no `utm_*`), and a start time spread over `--hours` with keyed BLAKE3 jitter. Every visit
   is written to the `visits` table.
5. **`crawl` sends the visits.** For each visit it:
   - loads an optional proxy pool from `--proxy-url URL` and/or `--proxy-file FILE`
     (`label|url|country|sticky_key`, blank lines and `#` comments ignored; `url` may be an
     `env:NAME` reference and may contain `{session}`/`{sticky}` placeholders). Every entry is
     validated before any target request; raw URLs and credentials stay in memory or the
     environment and are never written to SQLite, stdout or logs;
   - without a pool, checks the machine's exit IP country against the plan country and stops
     before any request if they differ;
   - with a pool, binds one deterministic country-compatible proxy to the session on first
     use (reusing `sessions.proxy_id` on later visits), checks exit geo through that proxy via
     blood-browser, and skips the visit visibly on country mismatch, a cooling-down proxy or
     an unavailable proxy — there is no silent direct fallback and no mid-session rotation;
   - opens the landing page in blood-browser with the profile's user agent, `Accept-Language`,
     viewport and `Sec-CH-UA*` client hints, the Google search `Referer`, the session's stored
     cookies, and `--proxy URL` when a proxy is bound;
   - lets the page's JavaScript run, so its analytics tags fire as for a normal visitor;
   - waits the planned dwell time;
   - if the plan gives the visit more than one page, opens up to `pages_in_session - 1`
     same-host links taken from the rendered page, each with the previous page as `Referer`,
     the same cookies, the same session proxy, and the planned scroll time as a wait between
     pages;
   - saves cookies, session events, `proxy_id`/`exit_ip`, visit `proxy_label`/`ip_geo` and
     proxy `last_used_at`/`blocked_until` in SQLite;
   - stops the whole run on the first 403 or 429, marking the session and its proxy cooling
     down so later runs skip that proxy.
   Visits start `--per-hours * 3600 / --profiles` seconds apart (60 an hour unless set); the
   cap holds within one run, not across runs started side by side.
6. **`visit` and `tags` are separate.** `visit` opens one of your pages once, as blood-browser
   itself, with no referrer, and labels it `utm_source=traffickit&utm_medium=test`. `tags`
   checks that a page's analytics tags fire and drops the hits. Neither uses plans or profiles.

## What the crawl does not do

- The planned start times (`visits.at`) are not used. `crawl` sends the visits in plan order,
  one every `--per-hours * 3600 / --profiles` seconds, starting now.

- The planned screen size, memory, CPU, touch points, canvas noise, WebGL strings and time zone
  are stored but not passed to the browser. Only user agent, language, viewport and client
  hints are.
- The planned cursor, wheel, click and typing steps (`visits.behaviour`) are stored but not
  performed. The visit note says `(planned, not performed)`.
- The custom TLS ClientHello and HTTP/2/HPACK encoder in `src/tls` and `src/h2` are not used on
  the wire; blood-browser's own TLS and HTTP/2 are.
- Default egress is direct (the machine's own IP) unless `--proxy-url`, `--proxy-file` or a
  stored `proxies` pool is given; without the flags crawl pulls the pool stored in the
  `proxies` table (`env:NAME` references only) so sticky session proxies survive across runs,
  and `traffickit proxies FILE` stores a pool without sending traffic. A configured pool never
  silently falls back to direct: a visit with no compatible, available proxy is skipped and
  recorded as an error. Proxy rotation happens only between
  sessions (a session stays bound to its chosen proxy), and a blocked proxy is cooled down
  rather than replaced mid-session.
- Proxy credentials are never stored or printed; `proxies.url_ref` keeps only `env:NAME` or
  `runtime:<label>` metadata, and `traffickit proxies` lists labels/states without URLs.
- Follow-up links are not checked against `robots.txt`; only `plan` filters pages by it.

## What is built today

| Part | State |
|---|---|
| Fingerprint store, synth, merge, country scope | Works, covered by tests |
| UAP derivation | Works, covered by tests |
| TLS ClientHello + JA3/JA4 digest builder | Works and tested; not used on the wire |
| HTTP/2 preface + HPACK header block builder | Works and tested; not used on the wire |
| Browser header builder | Works, covered by tests |
| Sitemap/HTML page discovery, robots filtering, page-metadata queries, shuffle | Works, covered by tests |
| Google search referrer (no UTM on the landing) | Works, covered by tests |
| Keyed BLAKE3 pacing over hours | Works, covered by tests |
| Plan build and summary | Works, run from the CLI |
| Crawl | Works in blood-browser: page JavaScript runs, cookies per session, dwell wait, same-host follow-up pages, stop on 403/429, per-session proxy assignment and exit-IP geo check |
| Proxy pools | Works: pool parsing/validation/env refs, sticky deterministic country matching, per-proxy cooling, metadata-only storage; loopback proxy integration test |
| Behaviour timeline (cursor, wheel, typing) | Planned and stored; not performed |
| GitHub Actions fingerprint refresh | Workflow written; refreshes the store on GitHub |
| MCP server transport | Tools defined in `schema.yaml`; no stdio server built |
| Hooks | Defined in `schema.yaml`; the host plugin that fires them is not in this repo |

## What the visits do to a site's numbers

A crawl adds visits to the site's analytics that it reports as Google organic visitors,
with made-up devices and countries. They cannot be filtered out afterwards, because nothing
marks them. The site's traffic reports include these visits.
