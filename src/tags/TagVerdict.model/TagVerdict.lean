/-!
# What a tag check may claim

A Lean 4 model of `judge` in `src/tags/tags.blood`, branch for branch. The theorems hold for
every status number and every combination of the four facts.

The proof is about this model. The Blood function is tied to it by the test "every status and page
state gets the verdict the proven rule gives" in `src/tags/tags_tests.blood`, which runs `judge`
on all 16,000 inputs with a status from 0 to 999. Whether the five facts are true of the page is
trusted to blood-browser and the two in-page scripts in `src/tags/constants.blood`.
-/

namespace TrafficKit.Tags

inductive Verdict where
  | notLoaded | serverError | unfinished | didNotStart | noTags | started
  deriving DecidableEq, Repr

def judge (answered : Bool) (status : Nat) (written started missing : Bool) : Verdict :=
  if !answered then .notLoaded
  else if status < 200 ∨ status > 299 then .serverError
  else if !written then .unfinished
  else if missing then .didNotStart
  else if started then .started
  else .noTags

/-- The page answered with success and was finished. -/
def Conclusive (answered : Bool) (status : Nat) (written : Bool) : Prop :=
  answered = true ∧ 200 ≤ status ∧ status ≤ 299 ∧ written = true

/-- A pass means exactly: a finished, successful page where a tag started and none is missing. -/
theorem started_iff (a : Bool) (s : Nat) (w t m : Bool) :
    judge a s w t m = .started ↔ Conclusive a s w ∧ t = true ∧ m = false := by
  unfold judge Conclusive
  cases a <;> cases w <;> cases t <;> cases m <;> simp <;> split <;> simp <;> omega

/-- "No tags" means exactly: a finished, successful page that neither asked for nor started one. -/
theorem noTags_iff (a : Bool) (s : Nat) (w t m : Bool) :
    judge a s w t m = .noTags ↔ Conclusive a s w ∧ t = false ∧ m = false := by
  unfold judge Conclusive
  cases a <;> cases w <;> cases t <;> cases m <;> simp <;> split <;> simp <;> omega

/-- A missing tag is never hidden by another tag that did start. -/
theorem missing_never_passes (a : Bool) (s : Nat) (w t : Bool) :
    judge a s w t true ≠ .started ∧ judge a s w t true ≠ .noTags := by
  constructor
  · intro h; have := (started_iff a s w t true).mp h; simp at this
  · intro h; have := (noTags_iff a s w t true).mp h; simp at this

/-- The live site's current answer, 530, can never pass or read as "no tags". -/
theorem down_site_not_claimed (a w t m : Bool) :
    judge a 530 w t m = .notLoaded ∨ judge a 530 w t m = .serverError := by
  cases a <;> simp [judge]

#print axioms started_iff
#print axioms noTags_iff
#print axioms missing_never_passes
#print axioms down_site_not_claimed

end TrafficKit.Tags
