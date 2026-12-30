Status: ready to prove

# `encode_header` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `hpack`, `http2`, `model-proof` |

# Summary

- **What it does:** Encodes one HPACK header into bytes with the engine's policy and keeps the dynamic table in step.
- **Entrypoints:**
  - `encode_header` → `encode_header`: Encodes one HPACK header into bytes with the policy's representation choices and updates the dynamic table when the representation is incremental indexing.

[Module](__plan__.md) · [Research](../../../research/src/h2/encode_header.md) · [Proof strategy](../../../research/src/h2/encode_header.md#proof-strategy) · [Source](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/h2/hpack.blood)

```mermaid
flowchart LR
  A[":path header"] --> P{"policy of the claimed engine"}
  P -->|"root path, exact indexed"| B["0x84 indexed static 4"]
  P -->|"other path"| C["literal without indexing: first static name 4, or Gecko sub-path 5"]
  P -.->|"index_path is false"| D["0x45 incremental index 5 is unreachable"]
```

**Caption:** The encoder chooses the `:path` representation from the policy, not from one generic rule. The fhttp byte `0x45` cannot be produced.

The operation encodes one header for an `HpackEncoder` whose `HpackPolicy` comes from the browser the fingerprint claims. It returns bytes in `out` and adds an entry to the dynamic table only for incremental indexing. It does not open a socket; the live wire path uses Blood `pkg/http`'s encoder until a public hook exists (issue #2 and Blood issue #12843).

## Decisions

- **Is the formal check on Blood itself or on a model?** Blood has no registered PDD Kit proof backend. **Answer:** prove a Lean 4 model at `src/h2/HpackPath.model/HpackPath.lean`, mark its plan blocks `-- proposed` because PDD Kit only reads TLA+ as a formal model, and tie it to `src/h2/hpack.blood` with byte-level Blood tests.
- **Does Gecko use name index 5 for the root path too?** The 23 Dec 2026 correction says Firefox uses index 5 on sub-paths only. **Answer:** Gecko sends `/` at index 4 (`0x04`) and sub-paths at index 5 (`0x05`).

# Entrypoints

## 1. `encode_header` → [`encode_header`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/h2/hpack.blood#L267-L330)

- **Description:** Encodes one HPACK header into bytes with the policy's representation choices and updates the dynamic table when the representation is incremental indexing.

### Formal Spec

<details>
<summary>Formal spec</summary>

Not written yet. Blood has no proof backend; the invariant is checked through the Lean model below.

</details>

### Invariants

<details>
<summary>Chromium and WebKit index the root path and send sub-paths literal at name index 4</summary>

```mermaid
flowchart LR
  R[":path /"] -->|"exact_indexed true, Chromium or WebKit"| I["0x84: indexed static entry 4"]
  S[":path sub-path"] -->|"static exact miss, first duplicate name"| L["0x04: literal without indexing, name index 4"]
```

**Caption:** Chromium, WebKit and nghttp2 use the first static name entry for `:path` and never add `:path` to the dynamic table. Green: indexed static. Amber: literal branch.

**Formal spec**

[`HpackPath.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/h2/HpackPath.model/HpackPath.lean#L41-L73)

```lean
-- proposed
-- Lean model excerpt (pdd-kit reads TLA+ as a formal model, not Lean)
theorem chromium_root_path : pathFirstByte .chromium "/" = 0x84 := by decide
theorem chromium_sub_path (p : String) (h : p ≠ "/") : pathFirstByte .chromium p = 0x04 := by
  simp [pathFirstByte, exactIndexed, indexPath, nameIndex, h]
```

**Tests**

<details>
<summary>Scenario: Chromium encodes the root path indexed and a sub-path at name index 4</summary>

```gherkin
@unit @passed
Scenario: Chromium encodes the root path indexed and a sub-path at name index 4
  Given a Chromium encoder with a 4096-byte table
  When  it encodes :path / and :path /real/path
  Then  the root path bytes are 0x84 and the sub-path bytes are 0x04
```

</details>

<details>
<summary>Scenario: WebKit encodes a sub-path at name index 4 without indexing</summary>

```gherkin
@unit @passed
Scenario: WebKit encodes a sub-path at name index 4 without indexing
  Given a WebKit encoder with a 4096-byte table
  When  it encodes :path /real/path
  Then  the representation byte is 0x04
```

</details>

</details>

<details>
<summary>Gecko sends the root path at index 4 and sub-paths at last static name index 5</summary>

```mermaid
flowchart LR
  R[":path /"] -->|"exact_indexed false"| A["0x04: literal without indexing, name index 4, Huffman value"]
  S[":path sub-path"] -->|"last duplicate static name"| B["0x05: literal without indexing, name index 5, Huffman value"]
```

**Caption:** Gecko resolves duplicate static names to the last entry on sub-paths but names static entry 4 for the root path; it never incrementally indexes `:path`. Amber: literal without indexing.

**Formal spec**

[`HpackPath.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/h2/HpackPath.model/HpackPath.lean#L75-L92)

```lean
-- proposed
-- Lean model excerpt (pdd-kit reads TLA+ as a formal model, not Lean)
theorem gecko_root_path : pathFirstByte .gecko "/" = 0x04 := by decide
theorem gecko_sub_path (p : String) (h : p ≠ "/") : pathFirstByte .gecko p = 0x05 := by
  simp [pathFirstByte, exactIndexed, indexPath, nameIndex, h]
```

**Tests**

<details>
<summary>Scenario: Gecko encodes the root path at index 4 and a sub-path at index 5</summary>

```gherkin
@unit @passed
Scenario: Gecko encodes the root path at index 4 and a sub-path at index 5
  Given a Gecko encoder with a 4096-byte table
  When  it encodes :path / and :path /real/path
  Then  the root path representation byte is 0x04 and the sub-path representation byte is 0x05
```

</details>

</details>

<details>
<summary>No modelled engine ever emits the fhttp incremental-indexing byte for the path header</summary>

```mermaid
flowchart TD
  E["any TrafficKit engine and any path"] --> F{"index_path?"}
  F -->|"false for all four engines"| L["literal branch only: 0x84, 0x04 or 0x05"]
  F -.->|"true is not in the policy table"| X["0x45 is unreachable"]
```

**Caption:** The fhttp/tls-client bug wrote `0x45` on every request. TrafficKit policies set `index_path` false, so the incremental branch is dead for `:path`. Green: literal branch. Red: unreachable byte.

**Formal spec**

[`HpackPath.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/h2/HpackPath.model/HpackPath.lean#L94-L104)

```lean
-- proposed
-- Lean model excerpt (pdd-kit reads TLA+ as a formal model, not Lean)
theorem never_incremental_index_five (e : Engine) (p : String) : pathFirstByte e p ≠ 0x45 := by
  cases e <;> by_cases h : p = "/" <;>
    simp [pathFirstByte, exactIndexed, indexPath, nameIndex, h]
theorem path_never_incrementally_indexed (e : Engine) : indexPath e = false := by
  cases e <;> rfl
```

**Tests**

<details>
<summary>Scenario: Every engine and path avoids the fhttp byte 0x45</summary>

```gherkin
@unit @passed
Scenario: Every engine and path avoids the fhttp byte 0x45
  Given an encoder for Chromium, Gecko, WebKit or nghttp2
  When  it encodes :path / or a sub-path
  Then  the first representation byte is never 0x45
```

</details>

</details>

# Glossary

<details>
<summary>Glossary</summary>

Shared vocabulary for humans and agents.

## HPACK

**HPACK**:
The HTTP/2 header compression format from RFC 7541. It chooses an indexed field, a literal field, Huffman coding or dynamic table insertion for each header.
_Avoid_: header compression

**Static table**:
The 61 fixed HPACK entries. For the path header, entry 4 is `/` and entry 5 is `/index.html`; the duplicate name can resolve first (4) or last (5).

**Dynamic table**:
The per-connection list of headers added by incremental indexing. Literal without indexing does not add entries.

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

- A **formal model** covers the representation rule; the Blood encoder is linked to it by **tests**.
- A policy chooses the **static table** index and whether the **dynamic table** is used.

## Flagged ambiguities

- "Index 5" meant both a Firefox sub-path choice and the fhttp bug. Settled: Gecko uses name index 5 on sub-paths only; fhttp used incremental indexing at index 5 on every request.

## Trusted Computing Base

**Blood encoder branch** *(assumed)*:
The Lean model proves the rule, not the Blood body. Byte-level tests in `src/h2/hpack.blood` tie the model cases to the emitted bytes; no tool proves the Blood body in place.
→ [`hpack.blood:267-330`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/h2/hpack.blood#L267-L330)

**Huffman, static and dynamic tables** *(assumed)*:
RFC 7541 tables and dynamic table behaviour rest on Blood tests and the RFC vectors, not on the Lean model.
→ [`hpack.blood:1-266`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/0b95d0bbef38ecfd6b4e87f788bc375526a59366/src/h2/hpack.blood#L1-L266)

</details>
