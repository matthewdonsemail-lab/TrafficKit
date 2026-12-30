Status: ready to prove

# `live_get` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `http2`, `tls`, `live`, `pdd-plan` |

# Summary

- **What it does:** Sends one browser-shaped GET over Blood TLS 1.3 + HTTP/2 (ALPN `h2`), returns status, cookies, decoded body and error text, and supports the exit geo lookup.
- **Entrypoints:**
  - `h2_get` → `h2_get`: Opens an HTTP/2 + TLS connection to `url`, sends one GET with profile headers and optional `cookie`, reads one response, decodes `gzip`, `br` or `zstd`, and returns `LiveResponse`.

[Module](__plan__.md) · [Research](../../../research/src/http/live_get.md) · [Source](https://github.com/matthewdonsemail-lab/TrafficKit/blob/efcc84ca2e36e19490573ed1d30683a83fcd0d77/src/http/live.blood)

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

The call is GET-only and same-origin per connection. It returns transport or protocol errors as an empty status with an error text. Certificate checks stay on through Blood trust roots. The profile ClientHello, policy HPACK on the wire and CONNECT proxy are outside this entrypoint; `geo_lookup`, `cookie_pair` and the caller-side 403/429 stop are covered in the research page.

## Decisions

- **Is the profile ClientHello on the wire?** No. Blood `pkg/tls` and `pkg/http` do not expose a public custom ClientHello hook. **Answer:** use Blood TLS 1.3 + HTTP/2 client for the live path and keep the profile ClientHello as a model.
- **What happens on 403/429?** The caller stops the run and marks the session blocked or rate limited. **Answer:** this entrypoint only reports the status.
- **What about proxy?** `H2Socket.connect` dials its own socket and cannot take a CONNECT tunnel. **Answer:** direct TCP only; proxy is blocked on Blood issue #12843.

# Entrypoints

## 1. `h2_get` → [`h2_get`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/efcc84ca2e36e19490573ed1d30683a83fcd0d77/src/http/live.blood#L41-L130)

- **Description:** Opens an HTTP/2 + TLS connection to `url`, sends one GET with profile headers and optional `cookie`, reads one response, decodes `gzip`, `br` or `zstd`, and returns `LiveResponse`.

### Invariants

<details>
<summary>Only a GET is sent and HTTP/2 connection-specific headers are dropped</summary>

```mermaid
flowchart LR
  H["browser profile headers"] --> F{"header is hop-by-hop?"}
  F -->|"yes"| D["drop: connection, host, upgrade"]
  F -->|"no"| K["send on HTTP/2 GET"]
```

**Caption:** Profile headers go out in order, except hop-by-hop headers that HTTP/2 forbids. Green: sent. Amber: dropped.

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

<details>
<summary>A decoded body is used for link extraction only when decoding succeeds</summary>

```mermaid
flowchart LR
  B["response body"] --> E{"content-encoding"}
  E -->|"gzip, br or zstd"| D["decode with 4 MiB cap"]
  E -->|"identity"| T["read as text"]
  D -->|"ok"| L["links readable"]
  D -->|"error"| N["body kept, decoded false"]
```

**Caption:** Compressed HTML is decoded before link extraction; a decode error leaves the raw body and marks it not decoded. Green: usable body. Amber: fallback.

**Tests**

<details>
<summary>Scenario: compressed Example HTML yields same-host links</summary>

```gherkin
@integration @passed
Scenario: compressed Example HTML yields same-host links
  Given a live visit to https://example.com/vi/brand-kit
  When  h2_get reads the compressed response
  Then  the body is decoded and same-host links are followed
```

</details>

</details>

# Glossary

<details>
<summary>Glossary</summary>

Shared vocabulary for humans and agents.

## HTTP

**HTTP/2**:
The binary HTTP protocol negotiated with TLS ALPN `h2`. It carries one GET as a HEADERS frame on a stream.
_Avoid_: h2 wire, binary HTTP

**ALPN**:
The TLS extension that picks `h2` during the handshake. A plain HTTP/1.1 response means the live path did not use HTTP/2.
_Avoid_: protocol picker

**HPACK**:
The HTTP/2 header compression format. On the live path Blood encodes headers; the TrafficKit policy encoder is not on the wire yet.
_Avoid_: header compression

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

- A **Test** checks one **Invariant**; a live GET produces one response.

## Flagged ambiguities

- "transport" meant both the TLS+TCP path and the stored `transport` field. Settled: stored field is `tcp`; TLS+HTTP/2 is the live path.

## Trusted Computing Base

**Blood HTTP/2 and TLS stack** *(assumed)*:
Blood `http.H2Socket`, `pkg/tls` and trust roots perform the handshake, certificate check and HTTP/2 framing. → [`live.blood:41-130`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/efcc84ca2e36e19490573ed1d30683a83fcd0d77/src/http/live.blood#L41-L130)

</details>
