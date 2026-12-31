# Rules for safe use

TrafficKit emulates browsers and marks visits as coming from Google. That is dual-use, so the
code keeps these limits:

1. **Dry run by default.** `crawl` prints the plan and sends nothing unless `--live` is passed.
2. **One planned host.** Plans keep only pages with the target host; live crawl navigates only
   to URLs from the plan and same-host links. Page scripts may still load the resources and
   analytics endpoints the page itself asks for.
3. **No forms, no logins, no credentials.** `crawl` opens each planned page in blood-browser
   with the planned profile, referrer and cookies, so the page's own JavaScript runs and its
   analytics may count the visit. `tags` runs scripts on one page of your own, under the
   browser's own name and with no referrer. It records analytics hits and drops them; hosts
   other than the page's and `www.googletagmanager.com` cannot be reached.
   `visit` opens one page once and lets its analytics count it. The visit is labelled
   `traffickit / test`, carries no referrer or borrowed profile, and has no bulk option.
4. **Explicit scope.** `--country`, `--browser`, `--device` limit which fingerprints are used.
   `crawl` starts at most `--profiles` visits in each `--per-hours` (60 an hour unless set). The
   cap holds within one run, not across runs started side by side. Planned visits take no proxy
   pool: they carry made-up profiles and referrers, and rotating addresses would only hide that.
5. **No hidden traffic.** Every visit is written into the SQLite plan rows (and an optional JSON export) with its time, page, referrer
   and profile, so an operator can inspect exactly what would be sent.

Gaps to respect while using it:

- `robots.txt` is **not** read yet. Check the target site's robots.txt and terms yourself and
  only use the tool on sites you own or have written permission to test.
- A Referer header and `utm_*` markers are metadata, not a real Google referral.
- Generated fingerprints are variations of the curl_cffi templates, not real users.
- Blood's TLS and crypto packages are early pre-alpha and unaudited.
