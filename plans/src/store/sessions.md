Status: ready to prove

# `sessions` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `sqlite`, `session`, `cookies`, `store`, `pdd-plan` |

# Summary

- **What it does:** Stores plan data, session cookies, session events and transport results in SQLite, and upgrades old database files safely.
- **Entrypoints:**
  - `mark_visit(plan_id, n, state, http_status, note, http_version, transport, proxy_label, ip_geo)` → `mark_visit`: Updates one planned visit with its final state, HTTP status, transport fields and note.

[Module](__plan__.md) · [Research](../../../research/src/store/sessions.md) · [Source](https://github.com/matthewdonsemail-lab/TrafficKit/blob/efcc84ca2e36e19490573ed1d30683a83fcd0d77/src/store/store.blood)

```mermaid
flowchart LR
  C["crawl live response"] --> V["mark_visit updates visits row"]
  C --> S["sessions row per visitor"]
  C --> K["cookies per session + host"]
  C --> E["session_events page, dwell, scroll, blocked"]
```

**Caption:** A live response writes the visit result, a session row, host-scoped cookies and timeline events. Cookies never leave the local store except to the target host.

`ensure_schema` adds new columns with ignored duplicate-column errors and creates new tables with `IF NOT EXISTS`. `ensure_session`, `save_cookie`, `session_cookies`, `record_event` and `set_session_state` handle sessions; see research for their evidence and limits. The `proxies` table exists but no live proxy path is wired yet.

## Decisions

- **Are cookies exported?** No. **Answer:** cookies stay in local SQLite and are sent only to the target host.
- **Do old DB files break?** No. **Answer:** `ensure_schema` adds columns with ignored errors; new tables use `IF NOT EXISTS`.
- **Is proxy support done?** No. **Answer:** schema only; live CONNECT is blocked on Blood issue #12843.

# Entrypoints

## 1. `mark_visit(plan_id, n, state, http_status, note, http_version, transport, proxy_label, ip_geo)` → [`mark_visit`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/efcc84ca2e36e19490573ed1d30683a83fcd0d77/src/store/store.blood#L422-L427)

- **Description:** Updates one planned visit with its final state, HTTP status, transport fields and note.

### Invariants

<details>
<summary>A visit update records state, status, transport and geo for that plan and visit number</summary>

```mermaid
flowchart LR
  U["mark_visit plan-42, visit 1"] --> Q{"row exists for plan + n?"}
  Q -->|"yes"| W["write state ok, status 200, h2, tcp, geo VN"]
  Q -->|"no"| N["no row changes"]
```

**Caption:** The update targets one visit row by plan id and visit number, and writes its outcome and transport fields. Green: updated row. Amber: missing row stays unchanged.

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

# Glossary

<details>
<summary>Glossary</summary>

Shared vocabulary for humans and agents.

## Storage

**Session**:
One visitor identity in a plan, keyed by the visitor id. It owns saved cookies and timeline events.
_Avoid_: cookie jar

**Cookie jar**:
The cookie rows for one session and one target host. A cookie for another host is never sent.
_Avoid_: cookie store

**Transport field**:
The visit columns `http_version`, `transport`, `proxy_label` and `ip_geo` that record how the request went out.
_Avoid_: network field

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

- A **Session** has many cookie rows and many events; a visit row stores one **Transport field** set.

## Flagged ambiguities

- "session" meant both the visitor id and the SQLite table. Settled: `session` is the visitor id; the table row is the **Session**.

## Trusted Computing Base

**SQLite driver** *(assumed)*:
Blood `sql` and `sql.sqlite` execute the SQL and report row errors. → [`store.blood:422-427`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/efcc84ca2e36e19490573ed1d30683a83fcd0d77/src/store/store.blood#L422-L427)

</details>
