Status: ready to prove

# `plan_pages` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `crawl`, `robots`, `vietnam`, `pdd-plan` |

# Summary

- **What it does:** Decides which pages under a host and prefix a planned visit may fetch, and which search query each page gets from the owner file or page metadata.
- **Entrypoints:**
  - `robots_allows(robots, path)` → `robots_allows`: Returns true when the User-agent star group of a robots.txt allows a GET of the given path.

[Module](__plan__.md) · [Research](../../../research/src/crawl/plan_pages.md) · [Source](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/crawl/crawl.blood)

```mermaid
flowchart LR
  S["sitemap URL or file"] --> H["same-host pages"]
  H --> P{"prefix match"}
  P --> R{"robots.txt allow"}
  R --> Q{"owner query file?"}
  Q -->|"yes"| O["query_source = owner_file"]
  Q -->|"no"| M["fetch page HTML; h1/og/title/description"]
  M --> T["query_source = metadata"]
  R --> V["plan visits"]
  O --> V
  T --> V
```

**Caption:** Only allowed same-host pages under the prefix enter the plan, and each visit records where its Google query came from.

This entrypoint checks one path against the parsed robots rules. The caller (`do_plan`) fetches `robots.txt`, filters pages with `--prefix`, builds queries with `query_from_html` or the owner file, and stores `query_source`. Follow-up links in `do_crawl` are not yet checked against robots.

## Decisions

- **Why not translated keyword lists?** The query must match the page a person would search for. **Answer:** owner file wins, otherwise page metadata, then path fallback.
- **Which robots group applies?** Our client is a browser, not a crawler token. **Answer:** apply `User-agent: *`; longest match wins, Allow wins a tie, support `*` and `$`.
- **Is robots stored on the plan?** Not yet. **Answer:** `do_plan` filters pages now; storing `plans.robots_rules` stays open in the spec.

# Entrypoints

## 1. `robots_allows(robots, path)` → [`robots_allows`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/crawl/crawl.blood#L210-L243)

- **Description:** Returns true when the User-agent star group of a robots.txt allows a GET of the given path.

### Invariants

<details>
<summary>Longest matching robots rule wins and Allow wins a tie</summary>

```mermaid
flowchart LR
  P["path /admin/users"] --> R{"matches Disallow /admin?"}
  R -->|"yes, length 6"| B["disallowed"]
  P --> V["path /vi"] --> N{"any rule matches?"}
  N -->|"no"| A["allowed"]
```

**Caption:** A matching Disallow blocks `/admin/users`; `/vi` has no matching rule and is allowed. Amber: rule check. Green: allowed. Red: disallowed.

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

<details>
<summary>Scenario: wildcard and end anchor rules match paths</summary>

```gherkin
@unit @passed
Scenario: wildcard and end anchor rules match paths
  Given robots with Disallow: /*.pdf$
  When  robots_allows checks /menu.pdf and /menu.pdf?x=1
  Then  /menu.pdf is false and /menu.pdf?x=1 is true
```

</details>

</details>

# Glossary

<details>
<summary>Glossary</summary>

Shared vocabulary for humans and agents.

## Crawl

**robots.txt**:
The file at the site root that lists paths a crawler should not fetch. TrafficKit applies the `User-agent: *` group.
_Avoid_: crawl rules

**prefix**:
A path filter such as `/vi` that keeps only pages whose first path segment matches.
_Avoid_: path filter

**query source**:
The field that says where a search query came from: owner file, page metadata, or path fallback.
_Avoid_: keyword origin

## Checking

**Invariant**:
A rule about what the code does that must hold in every case, checked by its **tests** and, where the tools allow, by a **formal spec** or **formal model**.
_Avoid_: property, guarantee, promise

**Test**:
One concrete example of an **invariant**, with real values, checked against a **formal spec**, a **formal model**, or the running app.
_Avoid_: SPOT

**Formal spec**:
The contract written on the code itself and proven against it.

**Formal model**:
A description of the code's behaviour in a modelling language, checked in place of the code.

## Relationships

- A **prefix** filters the page list; a **query source** labels each visit.

## Flagged ambiguities

- "allowed" meant both robots-allowed and prefix-kept. Settled: robots_allows decides robots only.

## Trusted Computing Base

**Robots input from the target** *(assumed)*:
The parser trusts the text fetched from the target's `robots.txt`; an empty or missing file allows all paths. → [`crawl.blood:210-243`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/crawl/crawl.blood#L210-L243)

</details>
