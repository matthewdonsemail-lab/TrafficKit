# `live_get` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `http2`, `tls`, `live`, `pdd-plan` |

# Summary

- **What it does:** Sends one browser-shaped GET over Blood TLS 1.3 + HTTP/2 (ALPN `h2`), returns status, headers' cookies, decoded body and error text, and looks up exit IP geo.
- **Entrypoints:**
  - `src/http/live.blood` -> `h2_get`: one HTTP/2 GET with profile headers and optional Cookie header.
  - `src/http/live.blood` -> `geo_lookup`: exit IP, country and timezone from ipinfo JSON.
  - `src/http/live.blood` -> `cookie_pair`: turns a Set-Cookie value into `name=value`.

[Module](__plan__.md) · [Research](../../../research/src/http/live_get.md) · [Source](../../../src/http/live.blood)

```mermaid
flowchart LR
  A["url + browser headers + cookie"] --> B["Blood H2Socket.connect ALPN h2"]
  B --> C["GET /path with pseudo + profile headers"]
  C --> D{"response"}
  D -->|":status, set-cookie"| E["status + cookie pairs"]
  D -->|"gzip / br / zstd"| F["decode body"]
  F --> G["body text for link extraction"]
```

**Caption:** One live GET opens one HTTP/2 connection, sends browser headers, reads the response, and decodes compressed HTML so same-host links can be followed.

## Decisions

- **Is the profile ClientHello on the wire?** No. Blood `pkg/tls` and `pkg/http` do not expose a public custom ClientHello hook (`H2Socket.connect` takes a `ClientConfig` without cipher/extension lists). **Answer:** use Blood's verified TLS 1.3 + HTTP/2 client for the live path now; keep the profile ClientHello and policy HPACK encoder as models until the upstream API exists (see issue 2 and Blood issues #12822, #495).
- **What happens on 403/429?** The caller stops the run and marks the session `blocked` or `rate_limited`; this function only reports status.
- **What about proxy?** `H2Socket.connect` dials its own socket and fixes ALPN to `h2`; it cannot take an established CONNECT tunnel. **Answer:** direct TCP only in this unit; proxy is blocked on Blood issue #12822.

# Entrypoints

## 1. `src/http/live.blood` -> `h2_get`

- **Description:** Opens an HTTP/2 + TLS connection to `url`, sends one GET with profile headers and optional `cookie`, reads one response, decodes `gzip`, `br` or `zstd`, and returns `LiveResponse`.

### Invariants

<details>
<summary>Only GET is sent, and headers match the profile order without HTTP/2 forbidden fields</summary>

**Tests**

<details>
<summary>Scenario: live GET records status and transport</summary>

```gherkin
@unit @passed
Scenario: live GET records status and transport
  Given a planned visit with profile headers and a same-host URL
  When  h2_get sends the request
  Then  the response has status 200 and http_version h2
  And   no connection-specific header is sent
```

</details>

</details>

## 2. `src/http/live.blood` -> `geo_lookup`

- **Description:** Calls `https://ipinfo.io/json` through `h2_get` and reads `ip`, `country` and `timezone`.

### Invariants

<details>
<summary>The geo check runs once before a country-scoped live run and blocks mismatch</summary>

**Tests**

<details>
<summary>Scenario: country mismatch blocks the run</summary>

```gherkin
@unit @passed
Scenario: country mismatch blocks the run
  Given a VN plan and an exit whose country is not VN
  When  crawl --live starts
  Then  it records crawl.geo_reject
  And   no target request is sent
```

</details>

</details>
