/-!
# Filler persona synthesis specification

Lean 4 formal specification and planning model for `synth_personas` in `src/persona/synth.blood`.
During `pdd-plan`, the specification predicates, concrete tests (`spot_*`), and refuted false
claims (`refuted_*`) are checked without `sorry`; implementation theorems carry explicit `sorry`
planning holes for `pdd-prove`.
-/

namespace TrafficKit.PersonaSynth

inductive Origin where
  | westernEu
  | american
  | generic
  deriving DecidableEq, Repr

inductive Country where
  | us | gb | de | fr | es | it | nl | se | ca | au | vn | br | jp
  deriving DecidableEq, Repr

inductive Lang where
  | enUs | enGb | de | fr | es | it | nl | sv | enCa | enAu | vi | ptBr | ja
  deriving DecidableEq, Repr

inductive Status where
  | draft | success | failed | error
  deriving DecidableEq, Repr

/-- Canonical review language paired with each synthesized persona country. -/
def expectedLang : Country → Lang
  | .us => .enUs
  | .gb => .enGb
  | .de => .de
  | .fr => .fr
  | .es => .es
  | .it => .it
  | .nl => .nl
  | .se => .sv
  | .ca => .enCa
  | .au => .enAu
  | .vn => .vi
  | .br => .ptBr
  | .jp => .ja

/-- Countries permitted in each name-origin pool. -/
def originAllowsCountry : Origin → Country → Bool
  | .westernEu, c => c == .gb || c == .de || c == .fr || c == .es || c == .it || c == .nl || c == .se
  | .american, c  => c == .us
  | .generic, c   => c == .ca || c == .au || c == .vn || c == .br || c == .jp || c == .us || c == .gb

structure SynthRow where
  slot : Nat
  idempotencyKey : String
  origin : Origin
  firstNameEmpty : Bool
  lastNameEmpty : Bool
  country : Country
  language : Lang
  reviewLang : Lang
  reviewEmpty : Bool
  stars : Nat
  status : Status
  deriving DecidableEq, Repr

/-- Every synthesized persona has 4 or 5 stars, draft status, and a review in its country language -/
def ValidSynthRow (r : SynthRow) : Prop :=
  (r.stars = 4 ∨ r.stars = 5) ∧
  r.status = .draft ∧
  r.firstNameEmpty = false ∧
  r.lastNameEmpty = false ∧
  r.reviewEmpty = false ∧
  r.language = expectedLang r.country ∧
  r.reviewLang = r.language ∧
  originAllowsCountry r.origin r.country = true

instance (r : SynthRow) : Decidable (ValidSynthRow r) := by
  unfold ValidSynthRow
  infer_instance

/-- Every batch of three or more synthesized personas covers Western European, American, and generic random name origins -/
def CoversAllOrigins (batch : List SynthRow) : Prop :=
  batch.length ≥ 3 →
    (∃ r ∈ batch, r.origin = .westernEu) ∧
    (∃ r ∈ batch, r.origin = .american) ∧
    (∃ r ∈ batch, r.origin = .generic)

/-- Distinct slots under one seed never share an idempotency key and replaying the same seed yields identical keys -/
def KeysUnique (batch : List SynthRow) : Prop :=
  (batch.map SynthRow.idempotencyKey).Nodup

/-- Whole-batch specification for `synth_personas(seed, count, now)`. -/
def ValidSynthBatch (count : Nat) (batch : List SynthRow) : Prop :=
  batch.length = count ∧
  (∀ r ∈ batch, ValidSynthRow r) ∧
  CoversAllOrigins batch ∧
  KeysUnique batch

/-- Reference slot-to-origin rotation `(index + seed % 3) % 3`. -/
def slotOrigin (seed index : Nat) : Origin :=
  match (index + seed % 3) % 3 with
  | 0 => .westernEu
  | 1 => .american
  | _ => .generic

/-- Reference slot-to-stars selector in `{4, 5}`. -/
def slotStars (hashBit : Nat) : Nat :=
  4 + (hashBit % 2)

/-- Reference deterministic idempotency key for `(seed, index)`. -/
def slotKey (seed index : Nat) : String :=
  s!"synth-persona-{seed}-{index}"

-- Planned theorems (left with explicit `sorry` holes during `pdd-plan` for `pdd-prove`):

-- Every synthesized persona has 4 or 5 stars, draft status, and a review in its country language
theorem slotStars_four_or_five (h : Nat) :
    slotStars h = 4 ∨ slotStars h = 5 := by
  sorry

-- Every batch of three or more synthesized personas covers Western European, American, and generic random name origins
theorem slotOrigin_covers_all_in_ten (seed : Nat) :
    let origins := (List.range 10).map (slotOrigin seed)
    Origin.westernEu ∈ origins ∧ Origin.american ∈ origins ∧ Origin.generic ∈ origins := by
  sorry

-- Distinct slots under one seed never share an idempotency key and replaying the same seed yields identical keys
theorem slotKey_injective_and_deterministic (seed i j : Nat) :
    slotKey seed i = slotKey seed i ∧ (i ≠ j → slotKey seed i ≠ slotKey seed j) := by
  sorry

-- Concrete tests (SPOTs) checked directly against the specification without `sorry`:

def sampleRowEu : SynthRow :=
  { slot := 0, idempotencyKey := "synth-persona-1-0", origin := .westernEu,
    firstNameEmpty := false, lastNameEmpty := false, country := .fr,
    language := .fr, reviewLang := .fr, reviewEmpty := false, stars := 5, status := .draft }

def sampleRowUs : SynthRow :=
  { slot := 1, idempotencyKey := "synth-persona-1-1", origin := .american,
    firstNameEmpty := false, lastNameEmpty := false, country := .us,
    language := .enUs, reviewLang := .enUs, reviewEmpty := false, stars := 4, status := .draft }

def sampleRowGen : SynthRow :=
  { slot := 2, idempotencyKey := "synth-persona-1-2", origin := .generic,
    firstNameEmpty := false, lastNameEmpty := false, country := .vn,
    language := .vi, reviewLang := .vi, reviewEmpty := false, stars := 5, status := .draft }

theorem spot_valid_french_five_star_row : ValidSynthRow sampleRowEu := by
  decide

theorem spot_valid_american_four_star_row : ValidSynthRow sampleRowUs := by
  decide

theorem spot_ten_slots_cover_three_origins_seed_seven :
    let origins := (List.range 10).map (slotOrigin 7)
    Origin.westernEu ∈ origins ∧ Origin.american ∈ origins ∧ Origin.generic ∈ origins := by
  decide

theorem spot_distinct_keys_for_ten_slots_seed_seven :
    ((List.range 10).map (slotKey 7)).Nodup := by
  decide

-- Refuted false twins checked by Lean without `sorry` (wrong outputs the spec MUST reject):

def wrongThreeStarRow : SynthRow :=
  { sampleRowUs with stars := 3 }

theorem refuted_three_stars_rejected : ¬ ValidSynthRow wrongThreeStarRow := by
  decide

def wrongMismatchedLangRow : SynthRow :=
  { sampleRowEu with reviewLang := .enUs }

theorem refuted_mismatched_review_language_rejected : ¬ ValidSynthRow wrongMismatchedLangRow := by
  decide

theorem refuted_duplicate_idempotency_keys_rejected :
    ¬ KeysUnique [sampleRowEu, { sampleRowUs with idempotencyKey := "synth-persona-1-0" }] := by
  unfold KeysUnique
  decide

end TrafficKit.PersonaSynth
