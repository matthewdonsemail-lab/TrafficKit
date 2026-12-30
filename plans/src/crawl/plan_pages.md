# `plan_pages` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `crawl`, `robots`, `vietnam`, `pdd-plan` |

# Summary

- **What it does:** Turns a sitemap or page list into allowed plan pages for one host and prefix, and builds each page's search query from the owner file or page metadata.
- **Entrypoints:**
  - `src/crawl/crawl.blood` -> `robots_allows`, `robots_allowed`: RFC 9309 style allow check for the `User-agent: *` group.
  - `src/crawl/crawl.blood` -> `query_from_html`: h1 -> og:title -> title -> description -> path fallback, with entity and tag cleanup.
  - `src/app/main.blood` -> `do_plan`: fetch sitemap/robots/page HTML, filter `--prefix`, apply robots, attach query source.
  - `src/traffic/traffic.blood` -> `build_plan`: store `query_source` on each visit.

[Module](__plan__.md) · [Research](../../../research/src/crawl/plan_pages.md) · [Source](../../../src/crawl/crawl.blood)

```mermaid
flowchart LR
  S["sitemap URL or file"] --> H["same-host pages"]
  H --> P{"--prefix match"}
  P --> R{"robots.txt allow"}
  R --> Q{"owner query file?"}
  Q -->|"yes"| O["query_source = owner_file"]
  Q -->|"no"| M["fetch page HTML; h1/og/title/description"]
  M --> T["query_source = metadata"]
  R --> V["plan visits"]
  O --> V
  T --> V
```

**Caption:** Only allowed same-host pages under the prefix enter the plan. Each visit records where its Google query came from.

## Decisions

- **Why not translated keyword lists?** The query must match the page a person would search for. **Answer:** owner file wins; otherwise read the page's own metadata; path fallback only last.
- **Which robots group applies?** Our client is a browser, not a crawler token. **Answer:** apply `User-agent: *`; longest match wins, Allow wins a tie; support `*` and `$`.
- **Is robots stored on the plan?** Not yet; `do_plan` filters pages and `do_crawl` filters follow-up links. Storing `plans.robots_rules` remains open in the spec.

# Entrypoints

## 1. `robots_allows(robots, path)`

<details>
<summary>Longest-match allow/disallow with wildcard and end anchor</summary>

**Tests**

<details>
<summary>Scenario: Example robots blocks /admin and /api/ but allows /vi</summary>

```gherkin
@unit @passed
Scenario: Example robots blocks /admin and /api/ but allows /vi
  Given robots with Disallow /admin and /api/ and Allow /api/public
  When  robots_allows checks /admin, /api/private, /api/public/page and /vi
  Then  /admin and /api/private are false
  And   /api/public/page and /vi are true
```

</details>

</details>

## 2. `query_from_html(html, page)`

<details>
<summary>Uses page text, never a stock modifier</summary>

**Tests**

<details>
<summary>Scenario: Example /vi h1 becomes a Vietnamese query</summary>

```gherkin
@unit @passed
Scenario: Example /vi h1 becomes a Vietnamese query
  Given HTML with h1 "Massage & spa tại Đà Nẵng — Tận hưởng..."
  When  query_from_html builds the query
  Then  the query is "Massage & spa tại Đà Nẵng"
```

</details>

</details>
