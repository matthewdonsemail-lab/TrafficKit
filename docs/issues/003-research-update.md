## GitHub research and vendor update

Checked the session, cookie and proxy libraries named in the Discord with the GitHub API
and cloned them under `vendors/`:

- `daijro/hrequests` — MIT, vendored at `vendors/hrequests` (`6785eac`): `TLSSession`,
  `RequestsCookieJar`, proxy mixin, headers per session.
- `Noooste/azuretls-client` — MIT, vendored at `vendors/azuretls-client` (`756acc9`):
  `session.go` creates a cookie jar (`cookiejar.New`), `SetProxy`, ordered headers and
  pseudo-headers.
- `roachadam/mimicry` — MIT, vendored at `vendors/mimicry` (`6726b4f`): `docs/concepts/cookies.md`
  and `sessions.md` describe a per-profile cookie jar with browser rules, saved identity
  (cookies, client hints, tickets), and proxy binding per session.
- `sardanioss/httpcloak` — MIT, vendored at `vendors/httpcloak` (`2e5a3b0`).

## Blood conversion in this pass

- `src/app/main.blood::do_crawl` now gives each visit/session its own Blood
  `http.CookieJar` (`http.CookieJar.with_key`, seeded from the plan seed and visit number)
  and provides it through the `http.Client.Cookies(jar)` layer, so `Set-Cookie` from the
  landing is replayed on later requests in the same visit.
- When the landing answers 2xx and the plan has `pages_in_session > 1`, `do_crawl` extracts
  same-host links from the response (`crawl.extract_links`), shuffles them with the plan
  seed, and GETs up to `pages_in_session - 1` pages through the same jar with
  `browser_headers_follow` (`sec-fetch-site: same-origin`, `Referer` = previous page). The
  visit note records `pages=N`.
- `blood check` is clean and `blood test` reports 35 passed. This path was not run with
  `--live` in this session, so the network behaviour is untested.
- Still open: Blood `pkg/http` has no proxy layer or sticky proxy field (no proxy affinity
  or exit-IP/geo check), no dwell wait from `dwell_min_ms`, no scroll, no 403/429 backoff
  or per-IP rate budget, and cookies are not persisted across runs.
