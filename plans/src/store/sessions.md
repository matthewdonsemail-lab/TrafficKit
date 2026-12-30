# `sessions` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `sqlite`, `session`, `cookies`, `store`, `pdd-plan` |

# Summary

- **What it does:** Stores plan data plus persistent sessions, per-host cookies, session events, transport fields and proxy rows in SQLite; upgrades old databases with `ALTER TABLE` fallbacks.
- **Entrypoints:**
  - `src/store/store.blood` -> `ensure_schema`, `write_plan`, `save_plan`, `load_plan`, `mark_visit`
  - `src/store/store.blood` -> `ensure_session`, `save_cookie`, `session_cookies`, `record_event`, `set_session_state`

[Module](__plan__.md) · [Research](../../../research/src/store/sessions.md) · [Source](../../../src/store/store.blood)

```mermaid
flowchart LR
  P["plan + visits"] --> R["plans, pages, referrers(query_source), visits(query_source)"]
  C["crawl live"] --> S["sessions(id = visitor)"]
  C --> K["cookies(session_id, host, name, value)"]
  C --> E["session_events(page, dwell, scroll, blocked)"]
  C --> T["visits.http_version, transport, proxy_label, ip_geo"]
```

**Caption:** A visitor id becomes a session row with saved cookies and timeline events. Cookies are scoped by session and host.

## Decisions

- **Are cookies exported?** No. Cookies stay in the local SQLite file and are sent only to the target host.
- **Do old DB files break?** No; `ensure_schema` adds new columns with ignored duplicate-column errors, and new tables use `IF NOT EXISTS`.
- **Is proxy support done?** Schema has a `proxies` table, but no live proxy path yet because Blood lacks a public CONNECT/tunnel API (issue #12822).

# Entrypoints

## 1. `mark_visit(plan_id, n, state, http_status, note, http_version, transport, proxy_label, ip_geo)`

<details>
<summary>Records visit outcome and transport fields</summary>

**Tests**

<details>
<summary>Scenario: plan round-trip includes query source and transport update</summary>

```gherkin
@unit @passed
Scenario: plan round-trip includes query source and transport update
  Given a saved plan for example.com
  When  mark_visit sets state ok, status 200, http_version h2, transport tcp, ip_geo VN
  Then  the visits row stores those values
```

</details>

</details>

## 2. `ensure_session` / `save_cookie` / `session_cookies` / `record_event` / `set_session_state`

<details>
<summary>Cookies are per session and host; blocked state persists</summary>

**Tests**

<details>
<summary>Scenario: session cookie header only returns target-host cookies</summary>

```gherkin
@unit @passed
Scenario: session cookie header only returns target-host cookies
  Given a session saved cookie a=1 for example.com
  When  session_cookies builds the Cookie header for the host
  Then  it returns "a=1"
```

</details>

</details>
