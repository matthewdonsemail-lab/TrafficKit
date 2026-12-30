# `plan_pages`: evidence and limits

[Module](__research__.md) · [Plan](../../../plans/src/crawl/plan_pages.md) · [Source](../../../src/crawl/crawl.blood)

## Evidence

- Live plan `plan-example-2` on 30 Dec 2026: sitemap fetched, 10 `/vi` pages kept, robots `10 allowed, 0 disallowed`, metadata queries `10`, all query sources `metadata`.
- Live plan `plan-example-1`: 10 `/vi` pages, queries include `Massage & spa tại Đà Nẵng`, `Massage đá nóng tại Đà Nẵng`, `Massage Thái truyền thống tại Đà Nẵng`.
- Referer format: `https://www.google.com.vn/search?q=...&sourceid=chrome&ie=UTF-8&hl=vi`.
- Robots parser tests cover `/admin`, `/api/`, `/api/public`, `/*.pdf$`, named groups and query strings.

## Limits

- `do_crawl` does not re-read robots for follow-up links yet; it filters same-host links only. A stored `plans.robots_rules` field is still open.
- `query_source` records `owner_file` or `metadata`; finer `h1`/`title`/`description` source labels are not yet separated.
- Metadata fetch happens in `plan` (GET only, same host, robots-checked), not in `crawl`.
