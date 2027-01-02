Status: draft

# `synth_personas` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `persona`, `sqlite`, `multilingual`, `model-proof` |

# Summary

- **What it does:** Builds a seeded batch of filler personas (10 by default) with Western European, American, and generic random names, country-matched review languages, and 4 or 5 star ratings for `data/persona.db`.
- **Entrypoints:**
  - `synth_personas(seed, count, now)` → `synth_personas`: Returns `count` deterministic draft personas whose names rotate across Western European, American, and generic random pools with 4 or 5 star reviews in their country language.

[Module](__plan__.md) · [Research](../../../research/src/persona/synth.md) · [Proof strategy](../../../research/src/persona/synth.md#proof-strategy) · [Source](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/persona/synth.blood)

```mermaid
flowchart LR
  C["seed, count = 10, now"] --> O["slotOrigin rotates Western EU, American, generic"]
  O --> L["pick country, name pair, and matching review language"]
  L --> S["slotStars picks 4 or 5 stars, status = draft"]
  S --> K["slotKey derives unique synth-persona-seed-slot key"]
  K --> D["save_persona writes idempotently to data/persona.db"]
```

**Caption:** The diagram follows one synthesis batch from left to right. Proposed code in `synth_personas` derives each persona from `(seed, slot)`. `save_persona` in `src/store/store.blood` is not checked by the Lean model and is assumed to keep `idempotency_key` unique in SQLite.

The function is pure and takes `(seed, count, now)`. When `count` is 0, it returns an empty vector. For each slot `0..count`, it rotates across three name pools (`western_eu`, `american`, `generic`), chooses a country allowed by that pool, pairs the persona with a non-empty review written in that country's canonical language, picks 4 or 5 stars, sets `status` to `draft`, and assigns `idempotency_key` `"synth-persona-${seed}-${slot}"`. Callers default `count` to `SYNTH_DEFAULT_COUNT` (`10`). Saving the batch into `data/persona.db` and claiming identities in `data/pool.db` remain separate store steps keyed by `idempotency_key`.

## Decisions

- **How is Blood code checked formally?** Blood has no registered PDD Kit proof tool. Assumed. The plan states the specification in Lean 4 at `src/persona/PersonaSynth.model/PersonaSynth.lean` and pairs it with Blood tests during `pdd-prove`.
- **How are Western European, American, and generic random names mixed in a batch of 10?** Assumed. Slots rotate deterministically via `(slot + seed % 3) % 3` instead of independent coin flips, so every batch of 3 or more (including the default 10) always includes all three origin pools while varying which pool comes first.
- **Which language does a synthesized review use?** Assumed. Each country pairs with one canonical language tag (for example `FR` with `fr`, `DE` with `de`, `ES` with `es`, `IT` with `it`, `NL` with `nl`, `SE` with `sv`, `GB` with `en-GB`, `US` with `en-US`, `VN` with `vi`), and the review body comes from that same language bank.
- **Why are synthesized stars restricted to 4 or 5 while `persona.db` accepts 1 to 5?** **Answer:** manual `persona-add` calls accept 1 to 5 stars, while filler synthesis produces 4 or 5 star draft reviews across 10 multilingual personas by default [chat, 2 Jan 07:49 UTC](pdd-chat:pkccf97452?at=2027-01-02T07%3A49%3A29.349Z).

# Entrypoints

## 1. `synth_personas(seed, count, now)` → [`synth_personas`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/persona/synth.blood#L233-L283)

- **Description:** Returns `count` deterministic draft personas whose names rotate across Western European, American, and generic random pools with 4 or 5 star reviews in their country language.

### Formal Spec

<details>
<summary>Formal spec</summary>

Not written yet. Blood has no in-place proof tool. The specification predicates and theorems live in `src/persona/PersonaSynth.model/PersonaSynth.lean`.

</details>

### Invariants

<details>
<summary>Every synthesized persona has 4 or 5 stars, draft status, and a review in its country language</summary>

```mermaid
flowchart LR
  S["slot hash bit"] --> R{"4 + (bit mod 2)"}
  R -->|"0"| F4["4 stars, status draft, review in country language"]
  R -->|"1"| F5["5 stars, status draft, review in country language"]
  S -.->|"1, 2, or 3 stars"| X["rejected by ValidSynthRow"]
```

**Caption:** Synthesized filler rows produce only 4 or 5 stars in `draft` status with a review matching `expectedLang(country)`. Ratings from 1 to 3 and mismatched review languages fail `ValidSynthRow`.

**Formal spec**

[`PersonaSynth.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/persona/PersonaSynth.model/PersonaSynth.lean#L64-L193)

```lean
-- proposed
-- Every synthesized persona has 4 or 5 stars, draft status, and a review in its country language
def ValidSynthRow (r : SynthRow) : Prop :=
  (r.stars = 4 ∨ r.stars = 5) ∧
  r.status = .draft ∧
  r.firstNameEmpty = false ∧
  r.lastNameEmpty = false ∧
  r.reviewEmpty = false ∧
  r.language = expectedLang r.country ∧
  r.reviewLang = r.language ∧
  originAllowsCountry r.origin r.country = true

-- Every synthesized persona has 4 or 5 stars, draft status, and a review in its country language
theorem slotStars_four_or_five (h : Nat) :
    slotStars h = 4 ∨ slotStars h = 5 := by
  unfold slotStars
  omega
```

**Tests**

<details>
<summary>Scenario: French 5-star and American 4-star synthesized rows satisfy ValidSynthRow</summary>

```gherkin
@unit @passed
Scenario: French 5-star and American 4-star synthesized rows satisfy ValidSynthRow
  Given a Western European row for FR with French review text, 5 stars, and status draft
  And   an American row for US with en-US review text, 4 stars, and status draft
  When  synth_personas builds a 10-persona batch and ValidSynthRow checks each row
  Then  every row has 4 or 5 stars, status draft, and a review matching its country language
```

</details>

<details>
<summary>Scenario: A 3-star row or a French persona with an English review is rejected</summary>

```gherkin
@unit @passed
Scenario: A 3-star row or a French persona with an English review is rejected
  Given an American draft row with 3 stars
  And   a French draft row whose review text is tagged en-US
  When  ValidSynthRow checks each row
  Then  both rows fail ValidSynthRow
```

</details>

</details>

<details>
<summary>Every batch of three or more synthesized personas covers Western European, American, and generic random name origins</summary>

```mermaid
flowchart LR
  B["count = 10, any seed"] --> M["(slot + seed mod 3) mod 3"]
  M -->|"0"| W["Western European pool (GB, DE, FR, ES, IT, NL, SE)"]
  M -->|"1"| A["American pool (US)"]
  M -->|"2"| G["Generic random pool (CA, AU, VN, BR, JP, US, GB)"]
```

**Caption:** Rotating across three consecutive slots guarantees all three origin pools appear in every batch of at least three personas, including the default 10.

**Formal spec**

[`PersonaSynth.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/persona/PersonaSynth.model/PersonaSynth.lean#L80-L203)

```lean
-- proposed
-- Every batch of three or more synthesized personas covers Western European, American, and generic random name origins
def CoversAllOrigins (batch : List SynthRow) : Prop :=
  batch.length ≥ 3 →
    (∃ r ∈ batch, r.origin = .westernEu) ∧
    (∃ r ∈ batch, r.origin = .american) ∧
    (∃ r ∈ batch, r.origin = .generic)

-- Every batch of three or more synthesized personas covers Western European, American, and generic random name origins
theorem slotOrigin_covers_all_in_ten (seed : Nat) :
    let origins := (List.range 10).map (slotOrigin seed)
    Origin.westernEu ∈ origins ∧ Origin.american ∈ origins ∧ Origin.generic ∈ origins := by
  have h3 : seed % 3 = 0 ∨ seed % 3 = 1 ∨ seed % 3 = 2 := by omega
  rcases h3 with h0 | h1 | h2
  · simp [slotOrigin, h0]; decide
  · simp [slotOrigin, h1]; decide
  · simp [slotOrigin, h2]; decide
```

**Tests**

<details>
<summary>Scenario: Ten synthesized slots under seed 7 include Western European, American, and generic origins</summary>

```gherkin
@unit @passed
Scenario: Ten synthesized slots under seed 7 include Western European, American, and generic origins
  Given seed 7 and count 10
  When  synth_personas synthesizes 10 personas
  Then  Western European, American, and generic random origins all appear in the batch
```

</details>

</details>

<details>
<summary>Distinct slots under one seed never share an idempotency key and replaying the same seed yields identical keys</summary>

```mermaid
flowchart LR
  I["seed 7, slots 0..9"] --> K["synth-persona-7-0 .. synth-persona-7-9"]
  K -->|"first save to persona.db"| N["10 distinct rows inserted"]
  K -->|"second save with seed 7"| R["0 duplicate rows added, same 10 keys returned"]
```

**Caption:** Injectivity over slot index prevents intra-batch collisions, while determinism over `(seed, slot)` makes replays idempotent in `persona.db` and `pool.db`.

**Formal spec**

[`PersonaSynth.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/persona/PersonaSynth.model/PersonaSynth.lean#L87-L212)

```lean
-- proposed
-- Distinct slots under one seed never share an idempotency key and replaying the same seed yields identical keys
def KeysUnique (batch : List SynthRow) : Prop :=
  (batch.map SynthRow.idempotencyKey).Nodup

-- Distinct slots under one seed never share an idempotency key and replaying the same seed yields identical keys
theorem slotKey_injective_and_deterministic (seed i j : Nat) :
    slotKey seed i = slotKey seed i ∧ (i ≠ j → slotKey seed i ≠ slotKey seed j) := by
  refine ⟨rfl, ?_⟩
  intro hne heq
  have hrec := congrArg recoverSlot heq
  rw [recoverSlot_slotKey, recoverSlot_slotKey] at hrec
  exact hne hrec
```

**Tests**

<details>
<summary>Scenario: Ten slots under seed 7 produce ten distinct idempotency keys and replay without duplicating rows</summary>

```gherkin
@unit @passed
Scenario: Ten slots under seed 7 produce ten distinct idempotency keys and replay without duplicating rows
  Given seed 7 and slots 0 through 9
  When  synth_personas runs twice and saves into data/persona.db
  Then  10 distinct personas are stored on the first save and 0 duplicate rows are added on replay
```

</details>

</details>

# Glossary

<details>
<summary>Glossary</summary>

Shared vocabulary for humans and agents.

## Persona synthesis

**Origin**:
One of the three filler name pools (`westernEu`, `american`, `generic`) that selects which name table and country set a slot draws from.

**expectedLang**:
The specification function mapping each synthesized persona `Country` to its review `Lang` tag so review copy matches the persona's country.

**ValidSynthRow**:
The specification predicate requiring 4 or 5 stars, `draft` status, non-empty names and review, country allowed by `Origin`, and review language equal to `expectedLang(country)`.

**CoversAllOrigins**:
The batch predicate requiring at least one Western European, one American, and one generic random row whenever the batch has at least three rows.

**KeysUnique**:
The batch predicate requiring every row in one synthesized batch to carry a distinct `idempotencyKey`.

## Checking

**Invariant**:
A rule about what the code does that must hold in every case, checked by its **tests** and, where the tools allow, by a **formal spec** or **formal model**.

**Test**:
One concrete example of an **invariant**, with real values, checked against a **formal spec**, a **formal model**, or the running app.

**Formal spec**:
The contract written on the code or its Lean specification module and checked by Lean.

## Relationships

- Every row in a **ValidSynthBatch** satisfies **ValidSynthRow**, and the whole list satisfies **CoversAllOrigins** and **KeysUnique**.

## Flagged ambiguities

- "4 - 5" in the request could mean 4 to 5 sentences or 4 to 5 stars. Settled from the schema's `stars` column (`1..=5`): synthesized filler reviews vary `stars` between 4 and 5 while keeping `persona.db`'s general schema bound at 1 to 5.

## Trusted Computing Base

**Keyed BLAKE3 derivation (`traffickit.rng`)** *(assumed)*:
The Lean model checks slot rotation, star bounds, and key uniqueness. It assumes `traffickit.rng` returns deterministic `u64` values for `(seed, salt, slot)`. → [`rng.blood:1-36`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/8432e2f50a88d1eae1a26f19ae3e0678621e9a8a/src/rng/rng.blood#L1-L36)

**SQLite uniqueness and pool claims (`traffickit.store`)** *(assumed)*:
The proof does not check SQLite execution. `save_persona` and `claim_pool_identity` are assumed to enforce `UNIQUE(idempotency_key)` in `data/persona.db` and `PRIMARY KEY(idempotency_key)` in `data/pool.db`. → [`store.blood:730-802`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/8432e2f50a88d1eae1a26f19ae3e0678621e9a8a/src/store/store.blood#L730-L802)

</details>
