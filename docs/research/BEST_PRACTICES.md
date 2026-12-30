# Scraping Enthusiasts: aggregated best practices (December 2026)

Notes from a second pass through the Scraping Enthusiasts Discord server (id
`737009125862408274`), read with the `log` CLI. This page aggregates what people working
on scraping and anti-bot bypass say goes wrong, links each point to the message, and maps it
to what TrafficKit has today.

## How this was gathered

Account: `sourcedandsoldtothehighestbidder`. Server search hits every channel, thread and
forum post at once:

```sh
log discord search --account sourcedandsoldtothehighestbidder \
  --server "Scraping Enthusiasts" --query "HPACK" --limit 6 --json
```

Queries run in this pass: `HPACK`, `fingerprint consistency`, `header order`, `client hints`,
`http2 fingerprint`, `TLS fingerprint`, `JA4`, `403`, `akamai`, `cloudflare`, `rate limit`,
`warm up`, `residential proxy`, `proxy session`, `referer`. The server search then hit the
hourly command cap (`governorBlocked`), so queries such as `utm`, `sec-fetch`, `zstd`,
`robots.txt` and `timezone` returned nothing in this pass. The earlier pass and the three
sources in `docs/research/SOURCE_*.txt` cover the HPACK thread in full.

Discord message links use
`https://discord.com/channels/737009125862408274/<channel_id>/<message_id>`.
Channel ids seen: `#general` `737009125862408277`, `#non-js-scraping` `830411981961691136`,
`#stealth-issues` `737010875960918058`.

## Aggregated findings

| # | Practice | What the server says | Direct source | TrafficKit today |
|---|---|---|---|---|
| 1 | Match every layer of the request, not only TLS | "Most of them stop at the TLS fingerprint and leave the rest to you." A usable profile supplies TLS hello, header order, `sec-fetch-*`, Origin, Referer, cookies, redirects, HTTP/2 and HTTP/3 from real browser captures. | roach, 19 Nov 2026, `#non-js-scraping`, [1572788167856361597](https://discord.com/channels/737009125862408274/830411981961691136/1572788167856361597) | Models exist for TLS (`src/tls`), header order (`src/http`) and HTTP/2/HPACK (`src/h2`). `crawl --live` only passes header pairs to `http.Client.get`. Tracked in issue 2. |
| 2 | HTTP/2 is the baseline; HTTP/1.1 is flagged early | "akamai wants http/2 and your proxy's dropping it down to 1.1, so you're flagged before your fingerprint even gets looked at. you want a proxy that connect-tunnels so the browser keeps its own tls + http..." Also: patchright "doesn't touch the tls/http2 or engine fingerprint that akamai's actually reading." | Akintouch, 3 Jul 2026, `#non-js-scraping`, [1522676480860094636](https://discord.com/channels/737009125862408274/830411981961691136/1522676480860094636) and [1522744300910415912](https://discord.com/channels/737009125862408274/830411981961691136/1522744300910415912) | No HTTP/2 transport or CONNECT-tunnel proxy yet. Issue 2. |
| 3 | HPACK representation is its own fingerprint layer | Chrome `:path` is literal-without-indexing at static name index 4 (`0x04`). fhttp/tls-client sent incremental indexing at index 5 (`0x45`) on every request because `addEntry` overwrote the name map. JA3, JA4, peetprint and the Akamai hash all matched, and the request still got 403. Follow-up: Firefox uses index 5 only on sub-paths; h2e1 vectors separate Chromium, Gecko, WebKit, nghttp2 and httpx/Go. | Hendrvxx, `#non-js-scraping`: [20 Dec 2026](https://discord.com/channels/737009125862408274/830411981961691136/1584010608586793023), [23 Dec 2026](https://discord.com/channels/737009125862408274/830411981961691136/1585107742241202208), [27 Dec 2026](https://discord.com/channels/737009125862408274/830411981961691136/1586562990470340689); articles in `docs/research/SOURCE_*.txt` | `src/h2/hpack.blood` encodes by `HpackPolicy`. Lean model proves the `:path` bytes. Issue 1; block is not yet on the wire (issue 2). |
| 4 | Header order bugs get caught at scale | "curl cffi has header order bugs that will get you blocked by akamai at scale." Header order and per-endpoint headers differ: "different endpoints on the same domain having different detection methods". | justhyped, 24 Jan 2026, `#general`, [1464639271653605422](https://discord.com/channels/737009125862408274/737009125862408277/1464639271653605422); matt, 6 Aug 2025, `#general`, [1402636646108889230](https://discord.com/channels/737009125862408274/737009125862408277/1402636646108889230) | Fingerprints store a header order; `browser_headers` follows it. All plans use one header set and one `accept-encoding`; H2 header list still copies `connection`. Issue 2. |
| 5 | Client hints must agree with the User-Agent | Changing the UA by hand leaves client hints behind: "playwright/chromium keep ignoring the stupid client hints"; a browser "stealth" fix that reads the real UA also fixes User-Agent Client Hints and fingerprints. | Sergio, 16 Jan 2025, `#general`, [1329285702906544158](https://discord.com/channels/737009125862408274/737009125862408277/1329285702906544158); mdmintz, 30 Nov 2026, `#general`, [1576974802676092989](https://discord.com/channels/737009125862408274/737009125862408277/1576974802676092989) | Fingerprints carry `sec_ch_ua`, `sec_ch_ua_mobile` and `sec_ch_ua_platform`; Chromium/Edge profiles emit them only when present, Firefox/Safari do not. No cross-check that UA version, TLS profile and H2 settings agree. |
| 6 | Keep one consistent identity per profile and age it | "Just age profiles with an ISP proxy and keep the fingerprint consistent." Using the same IP with similar hashes links sessions. Sticky proxy session + browser cookies + matching headers is the standard recipe. | JWriter20, 14 Oct 2026, `#general`, [1560031643551539313](https://discord.com/channels/737009125862408274/737009125862408277/1560031643551539313); JWriter20, 23 Dec 2025, [1452859490520011005](https://discord.com/channels/737009125862408274/737009125862408277/1452859490520011005); greggyNapalm, 28 Oct 2024, [1300378881068372050](https://discord.com/channels/737009125862408274/965541789186531348/1300378881068372050) | Fingerprint ids are reused across visits; sessions have no cookies and no IP/proxy binding. Issue 3. |
| 7 | Behaviour and IP must look consistent | Isolate the detection vector first: proxy, then behavioural signals ("realistic delays and acceleration patterns"). A captcha token solved on another IP "looks inconsistent"; score uses IP reputation and behaviour. | JWriter20, 28 Nov 2025, `#stealth-issues`, [1444060976369369219](https://discord.com/channels/737009125862408274/737010875960918058/1444060976369369219); Driftstack, 17 Dec 2026, `#general`, [1582930249321021453](https://discord.com/channels/737009125862408274/737009125862408277/1582930249321021453) | Plan rows store `dwell_min_ms`, `scroll_pct`, `pages_in_session`, `bounce_pct`; the live crawl sends one GET and ignores them. Issue 3. |
| 8 | Separate rate limiting from fingerprint and IP type | "just use residential proxies is wrong most of the time"; test TLS fingerprint vs IP type vs rate limiting. A user got 403 after ~20 requests through rotating proxies but not on their own IP. | Socks Market, 17 Aug 2026, [1538984457258795149](https://discord.com/channels/737009125862408274/762540117377286154/1538984457258795149); KS, 25 Oct 2026, [1563705179415642234](https://discord.com/channels/737009125862408274/965541789186531348/1563705179415642234) | BLAKE3 pacing spreads visits over the window, one per slot. No per-IP budget, IP-type record, 403/429 backoff or retry policy. Issue 3. |
| 9 | Warm up and slow down new profiles | Slow warm-up, consistent device/browser details and residential IPs help avoid new-account flags. | dexelly, 16 Sep 2025, `#general`, [1417411687681757184](https://discord.com/channels/737009125862408274/737009125862408277/1417411687681757184) | `runs` and `visits` record state; no warm-up schedule for a new profile. Issue 3 acceptance. |
| 10 | Avoid providers that degrade HTTP/2 | Patchright/plain stealth patches leave TLS/H2 unchanged; a recompiled Chromium or a profile-driven HTTP client keeps JA3/JA4/H2 right. | Akintouch and Arham, 3 Jul 2026, `#non-js-scraping`, [1522705838714912958](https://discord.com/channels/737009125862408274/830411981961691136/1522705838714912958) | TrafficKit is written in Blood with its own models; the missing piece is the socket transport. Issue 2. |

## Project review against these findings

These are the gaps found by reading `src/` and comparing it with the findings above. Each gap
has a GitHub issue and a draft in `docs/issues/`.

| Issue | Gap | Evidence | Status |
|---|---|---|---|
| 1 | HPACK `:path` representation is a browser tell; must follow policy and never emit fhttp `0x45`. | Discord HPACK thread; `src/h2/hpack.blood`; Lean proof `src/h2/HpackPath.model/HpackPath.lean`. | Policy encoder, Blood tests and Lean model done; [issue 1](https://github.com/matthewdonsemail-lab/TrafficKit/issues/1); wire transport is issue 2. |
| 2 | Live crawl sends HTTP/1.1 headers only; TLS, H2 preface and HPACK block are not on the wire. H2 header list copies `connection`. | Discord Akintouch, roach, Hendrvxx; `do_crawl` in `src/app/main.blood`. | Partial: H2 connection-header filter and version-matched `accept-encoding` converted to Blood with tests; socket transport open. [Issue 2](https://github.com/matthewdonsemail-lab/TrafficKit/issues/2). |
| 3 | Live crawl has no cookies, proxy affinity, behaviour, or rate-limit handling. | Discord JWriter20, Driftstack, greggyNapalm, Socks Market; `visits` columns vs `do_crawl`. | Partial: per-visit Blood `http.Client.Cookies` jar and same-host follow-up pages for `pages_in_session` converted; proxy affinity, dwell waits, 403/429 backoff and persisted sessions open. [Issue 3](https://github.com/matthewdonsemail-lab/TrafficKit/issues/3). |
| 4 | Google organic landing URLs get synthetic `utm_source=google&utm_medium=organic&utm_campaign=organic` markers. | Project review: `organic_landing` in `src/referrer/referrer.blood`; real Google organic results do not append `utm_*`. | Fixed in Blood: `organic_landing` returns the page URL; tests and docs updated. [Issue 4](https://github.com/matthewdonsemail-lab/TrafficKit/issues/4) closed. |

## GitHub library research (gh api) and vendoring

The repos people mention in the Discord and in the h2e1 articles were checked with the GitHub
API for licence, size and current state, then cloned under `vendors/` as reference copies
(commits and sizes in `vendors/README.md`):

| Repo | Licence | Cloned to `vendors/` | Used for |
|---|---|---|---|
| `python-hyper/hpack` | MIT | `python-hpack` | HPACK RFC 7541 vectors and encoding reference (issue 1). |
| `REGeneral/hpack-server` | none (no licence file) | `hpack-server` | h2e1 `docs/SPEC.md`, captures and budgets for issue 1; reference only, at the project owner's request. |
| `Noooste/azuretls-client` | MIT | `azuretls-client` | Ordered headers, pseudo-header defaults, cookie jar and proxy/session setup (issues 2, 3). |
| `daijro/hrequests` | MIT | `hrequests` | Session, cookie jar and proxy mixin (issue 3). |
| `roachadam/mimicry` | MIT | `mimicry` | Wire behaviour, cookies, client hints, saved sessions, proxies (issues 2, 3). |
| `sardanioss/httpcloak` | MIT | `httpcloak` | Request-first TLS/H2 client reference (issue 2). |
| `tiliondev/fortress` | custom (NOASSERTION) | `fortress` | Recompiled Chromium browser path (issue 2). |
| `bogdanfinn/tls-client` | BSD-3-Clause | `tls-client` | fhttp `:path` bug reference and JA3 presets (issue 1). |

Checked but not vendored: `refraction-networking/utls` (BSD-3-Clause, ClientHello reference),
`nghttp2/nghttp2` (MIT), `golang/net` (BSD-3-Clause), `hyperium/h2` (MIT). GitHub searches for
Google organic/UTM tooling found only UTM URL builders (they add tags on purpose for
analytics); nothing there contradicts issue 4's fix, so no library was added for it.

## Limits

- Discord search is a snapshot. Message links need access to the server to open.
- Some messages are opinions from practitioners, not measurements. The HPACK claims are
  backed by captures in the three source articles.
- The hourly search cap stopped the remaining queries. Re-run them later and extend this page.

## Related

- [Scraping Enthusiasts HPACK research](SCRAPING_ENTHUSIASTS.md)
- [System overview](../overview/SYSTEM_OVERVIEW.md)
- Issue drafts: [001](../issues/001-hpack-path-representation.md),
  [002](../issues/002-live-transport-not-wired.md),
  [003](../issues/003-session-proxy-behaviour-gap.md),
  [004](../issues/004-organic-utm-markers.md)
