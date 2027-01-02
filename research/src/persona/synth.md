# `synth_personas`: evidence and proof strategy

[Module](__research__.md) · [Plan](../../../plans/src/persona/synth.md) · [Invariants](../../../plans/src/persona/synth.md#invariants)

[Source](../../../src/persona/synth.blood) · [Lean model](../../../src/persona/PersonaSynth.model/PersonaSynth.lean)

## Observations from the codebase

- `data/persona.db` (`src/store/constants.blood` and `src/persona/persona.blood`) stores `first_name`, `last_name`, `country`, `language`, `review`, `stars` (`1..=5`), `status` (`draft | success | failed | error`), and a unique `idempotency_key` linked to `data/pool.db`'s `pool_claims` table.
- `traffickit.fingerprint.countries()` (`src/fingerprint/catalog.blood`) defines 17 countries (`US`, `GB`, `DE`, `FR`, `CA`, `AU`, `IN`, `JP`, `BR`, `NL`, `ES`, `IT`, `SE`, `SG`, `ZA`, `MX`, `VN`), so keeping synthesized persona countries inside this catalog guarantees `claim_pool_identity` finds a matching fingerprint in a 64-entry `data/pool.db`.
- `pdd-kit tool backend src/persona/synth.blood` reports that Blood has no registered in-place verifier (`no backend verifies blood in place, so synth stays a trusted boundary with tests`). Matching `src/h2/HpackPath.model/` and `src/tags/TagVerdict.model/`, the pure synthesis rules are proven in Lean 4 (`leanprover/lean4:v4.37.0`) and tied to Blood via unit tests and SQLite integration tests.

## Design tradeoffs compared

| Choice | Pure random origin per slot | Seeded 3-way origin rotation `(slot + seed % 3) % 3` (chosen) |
| --- | --- | --- |
| Coverage in a batch of 10 | ~5.6% chance of missing one of the 3 name pools | 0% chance of missing any pool; all 3 pools appear at least 3 times in 10 rows |
| Order variation across seeds | Varies | Starting origin and within-pool name/country choices vary by `seed` |
| Proof complexity in Lean | Probabilistic argument | Deterministic modular arithmetic (`omega` / `decide`) |

## Proof strategy

1. Prove `src/persona/PersonaSynth.model/PersonaSynth.lean` with Lean 4.37.0 (`~/.elan/bin/lean.exe PersonaSynth.lean`).
   - `slotStars_four_or_five`: proven via `omega` on `4 + (h % 2)`.
   - `slotOrigin_covers_all_in_ten`: proven by exhaustive split on `seed % 3 ∈ {0, 1, 2}` and `decide`.
   - `slotKey_injective_and_deterministic`: proven for all `seed, i, j : Nat` via a constructive left-inverse decimal decoder (`recoverSlot (slotKey seed index) = index`).
   - `#print axioms` on all three theorems prints `[propext, Classical.choice, Quot.sound]` only (zero `sorryAx`).
   - All four concrete tests (`spot_*`) and three refuted false twins (`refuted_*`) pass `decide`.
2. Tie the proven model to `src/persona/synth.blood`:
   - `synth_personas(seed, count, now)` implements the exact same `(slot + seed % 3) % 3` origin rotation, `4 + bit` star selector, `synth-persona-${seed}-${slot}` idempotency key, and 13 country-matched language packs (`en-GB`, `de`, `fr`, `es`, `it`, `nl`, `sv`, `en-US`, `en-CA`, `en-AU`, `vi`, `pt-BR`, `ja`).
   - `traffickit personas --synth --seed 1 --count 10 --claim` populates `data/persona.db` and `data/pool.db` idempotently.

## Verdict and limits

- **Lean 4 check:** `lean.exe PersonaSynth.lean` exited `0` (0 `sorry`, standard axioms only).
- **Adversarial review:** Not attacked by two external model families because only Gemini sub-agents are available in this session.
- **Scope limits:** The Lean model checks language tag pairing (`reviewLang = expectedLang country`), star bounds (`4` or `5`), 3-origin coverage, and key injectivity. Natural-language prose quality, `traffickit.rng` BLAKE3 derivation, and SQLite driver execution remain covered by Blood tests.
