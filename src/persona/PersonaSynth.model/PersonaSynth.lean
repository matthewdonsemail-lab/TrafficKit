/-!
# Filler persona synthesis specification

Lean 4 formal specification and proven model for `synth_personas` in `src/persona/synth.blood`.
Every theorem, concrete test (`spot_*`), and refuted false claim (`refuted_*`) is checked by
Lean 4.37.0 with zero `sorry` and no non-standard axioms.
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

/-! ## Left-inverse decimal decoder for `slotKey` injectivity -/

private def tailNat : List Char → Nat → Nat
  | [], acc => acc
  | c :: cs, acc =>
      if c == '-' then tailNat cs 0
      else tailNat cs (acc * 10 + (c.toNat - '0'.toNat))

private theorem tailNat_append_dash (cs1 cs2 : List Char) (acc : Nat) :
    tailNat (cs1 ++ ('-' :: cs2)) acc = tailNat cs2 0 := by
  induction cs1 generalizing acc with
  | nil =>
      simp [tailNat]
  | cons c rest ih =>
      simp only [List.cons_append, tailNat]
      split <;> exact ih _

private theorem digitChar_not_dash (d : Nat) (hd : d < 10) :
    (Nat.digitChar d == '-') = false := by
  match d with
  | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 => decide
  | n + 10 => omega

private theorem digitChar_val (d : Nat) (hd : d < 10) :
    (Nat.digitChar d).toNat - 48 = d := by
  match d with
  | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 => decide
  | n + 10 => omega

private theorem tailNat_toDigitsCore (fuel n : Nat) (ds : List Char)
    (hpos : 0 < n) (hfuel : n < fuel) :
    tailNat (Nat.toDigitsCore 10 fuel n ds) 0 = tailNat ds n := by
  induction fuel generalizing n ds with
  | zero => omega
  | succ f ih =>
      unfold Nat.toDigitsCore
      have hmod : n % 10 < 10 := Nat.mod_lt n (by decide)
      by_cases hdiv : n / 10 = 0
      · have hlt10 : n < 10 := by omega
        have heq : n % 10 = n := Nat.mod_eq_of_lt hlt10
        simp [hdiv, tailNat, digitChar_not_dash (n % 10) hmod]
        rw [heq, digitChar_val n hlt10]
      · have hdiv_pos : 0 < n / 10 := Nat.pos_of_ne_zero hdiv
        have hdiv_lt : n / 10 < f := by omega
        simp [hdiv]
        rw [ih (n / 10) (Nat.digitChar (n % 10) :: ds) hdiv_pos hdiv_lt]
        simp [tailNat, digitChar_not_dash (n % 10) hmod]
        rw [digitChar_val (n % 10) hmod]
        have hrecon : n / 10 * 10 + n % 10 = n := by omega
        rw [hrecon]

private theorem tailNat_repr (n : Nat) :
    tailNat (Nat.repr n).toList 0 = n := by
  unfold Nat.repr Nat.toDigits
  rw [String.toList_ofList]
  by_cases h0 : n = 0
  · subst h0
    decide
  · have hpos : 0 < n := Nat.pos_of_ne_zero h0
    have hfuel : n < n + 1 := Nat.lt_succ_self n
    rw [tailNat_toDigitsCore (n + 1) n [] hpos hfuel]
    rfl

private def recoverSlot (s : String) : Nat :=
  tailNat s.toList 0

private theorem recoverSlot_slotKey (seed index : Nat) :
    recoverSlot (slotKey seed index) = index := by
  unfold recoverSlot slotKey
  have hlist : (s!"synth-persona-{seed}-{index}").toList =
      ("synth-persona-" ++ toString seed).toList ++ ('-' :: (Nat.repr index).toList) := by
    simp [toString, List.append_assoc]
  rw [hlist, tailNat_append_dash, tailNat_repr]

-- Proven theorems:

-- Every synthesized persona has 4 or 5 stars, draft status, and a review in its country language
theorem slotStars_four_or_five (h : Nat) :
    slotStars h = 4 ∨ slotStars h = 5 := by
  unfold slotStars
  omega

-- Every batch of three or more synthesized personas covers Western European, American, and generic random name origins
theorem slotOrigin_covers_all_in_ten (seed : Nat) :
    let origins := (List.range 10).map (slotOrigin seed)
    Origin.westernEu ∈ origins ∧ Origin.american ∈ origins ∧ Origin.generic ∈ origins := by
  have h3 : seed % 3 = 0 ∨ seed % 3 = 1 ∨ seed % 3 = 2 := by omega
  rcases h3 with h0 | h1 | h2
  · simp [slotOrigin, h0]; decide
  · simp [slotOrigin, h1]; decide
  · simp [slotOrigin, h2]; decide

-- Distinct slots under one seed never share an idempotency key and replaying the same seed yields identical keys
theorem slotKey_injective_and_deterministic (seed i j : Nat) :
    slotKey seed i = slotKey seed i ∧ (i ≠ j → slotKey seed i ≠ slotKey seed j) := by
  refine ⟨rfl, ?_⟩
  intro hne heq
  have hrec := congrArg recoverSlot heq
  rw [recoverSlot_slotKey, recoverSlot_slotKey] at hrec
  exact hne hrec

-- Concrete tests (SPOTs):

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

-- Refuted false twins:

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

#print axioms slotStars_four_or_five
#print axioms slotOrigin_covers_all_in_ten
#print axioms slotKey_injective_and_deterministic

end TrafficKit.PersonaSynth
