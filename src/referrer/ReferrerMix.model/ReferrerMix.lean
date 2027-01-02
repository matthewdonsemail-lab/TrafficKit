/-!
# Varied social and search referrer specification

Lean 4 formal specification and proven model for `referer_for_source` and `pick_source` in
`src/referrer/varied.blood`. Every theorem, concrete test (`spot_*`), and refuted false claim
(`refuted_*`) is checked by Lean 4.37.0 with zero `sorry` and no non-standard axioms.
-/

namespace TrafficKit.ReferrerMix

inductive Source where
  | google
  | tiktok
  | instagram
  | facebook
  | direct
  deriving DecidableEq, Repr

inductive Device where
  | desktop
  | mobile
  | tablet
  deriving DecidableEq, Repr

structure BuiltReferrer where
  source : Source
  referer : String
  query : String
  querySource : String
  deriving DecidableEq, Repr

def isSocial : Source → Bool
  | .tiktok | .instagram | .facebook => true
  | .google | .direct => false

def validSocialUrl : Source → Device → String → Bool
  | .tiktok, _, u           => u == "https://www.tiktok.com/"
  | .instagram, .desktop, u => u == "https://l.instagram.com/" || u == "https://www.instagram.com/"
  | .instagram, _, u        => u == "https://l.instagram.com/"
  | .facebook, .desktop, u  => u == "https://l.facebook.com/"
  | .facebook, _, u         => u == "https://m.facebook.com/" || u == "https://l.facebook.com/"
  | _, _, _                 => false

/-- TikTok, Instagram, and Facebook visits emit platform-owned HTTPS referrers with an empty search query -/
def ValidSocialReferrer (d : Device) (r : BuiltReferrer) : Prop :=
  isSocial r.source = true →
    validSocialUrl r.source d r.referer = true ∧
    r.query = "" ∧
    r.querySource = "none" ∧
    !(r.referer.contains '?')

/-- Google visits emit a country-matched Google search URL and direct visits emit an empty referrer -/
def ValidSearchOrDirectReferrer (googleDomain encodedQuery : String) (r : BuiltReferrer) : Prop :=
  (r.source = .google →
    r.referer.startsWith s!"https://{googleDomain}/search?q={encodedQuery}" = true ∧
    r.query ≠ "") ∧
  (r.source = .direct →
    r.referer = "" ∧ r.query = "" ∧ r.querySource = "none")

/-- Picking a visit source from a non-empty allowed list returns only a source in that list and covers every listed source across a full cycle -/
def ValidPickedCycle (allowed : List Source) (picked : List Source) : Prop :=
  allowed ≠ [] →
    (∀ s ∈ picked, s ∈ allowed) ∧
    (picked.length ≥ allowed.length → ∀ s ∈ allowed, s ∈ picked)

/-- Reference builder for `referer_for_source`. -/
def buildReferrer (src : Source) (googleDomain rawQuery encodedQuery qSource : String) (dev : Device) : BuiltReferrer :=
  match src with
  | .google =>
      let q := if rawQuery == "" then "official site" else rawQuery
      let enc := if encodedQuery == "" then "official+site" else encodedQuery
      let qs := if qSource == "" then "path" else qSource
      { source := .google, referer := s!"https://{googleDomain}/search?q={enc}&sourceid=chrome&ie=UTF-8", query := q, querySource := qs }
  | .tiktok =>
      { source := .tiktok, referer := "https://www.tiktok.com/", query := "", querySource := "none" }
  | .instagram =>
      let url := match dev with | .desktop => "https://www.instagram.com/" | _ => "https://l.instagram.com/"
      { source := .instagram, referer := url, query := "", querySource := "none" }
  | .facebook =>
      let url := match dev with | .desktop => "https://l.facebook.com/" | _ => "https://m.facebook.com/"
      { source := .facebook, referer := url, query := "", querySource := "none" }
  | .direct =>
      { source := .direct, referer := "", query := "", querySource := "none" }

/-- Reference source selector over one cycle. -/
def pickAt (allowed : List Source) (offset index : Nat) : Option Source :=
  match allowed with
  | [] => none
  | _  => allowed[(index + offset) % allowed.length]?

private theorem pickAt_mem {allowed : List Source} {offset index : Nat} {s : Source}
    (h : pickAt allowed offset index = some s) : s ∈ allowed := by
  unfold pickAt at h
  cases allowed with
  | nil => simp at h
  | cons hd tl =>
      exact List.mem_of_getElem? h

-- Proven theorems:

-- TikTok, Instagram, and Facebook visits emit platform-owned HTTPS referrers with an empty search query
theorem social_referrers_clean_and_platform_owned
    (src : Source) (dom raw enc qs : String) (dev : Device) :
    ValidSocialReferrer dev (buildReferrer src dom raw enc qs dev) := by
  cases src <;> cases dev <;>
    simp [ValidSocialReferrer, buildReferrer, isSocial, validSocialUrl] <;>
    decide

-- Google visits emit a country-matched Google search URL and direct visits emit an empty referrer
theorem google_and_direct_referrers_match_contract
    (src : Source) (dom raw enc qs : String) (dev : Device)
    (hRaw : raw ≠ "") (hEnc : enc ≠ "") :
    ValidSearchOrDirectReferrer dom enc (buildReferrer src dom raw enc qs dev) := by
  cases src with
  | google =>
      have hRawB : (raw == "") = false := beq_false_of_ne hRaw
      have hEncB : (enc == "") = false := beq_false_of_ne hEnc
      unfold ValidSearchOrDirectReferrer buildReferrer
      simp [hRawB, hEncB, hRaw]
  | direct =>
      simp [ValidSearchOrDirectReferrer, buildReferrer]
  | tiktok | instagram | facebook =>
      simp [ValidSearchOrDirectReferrer, buildReferrer]

-- Picking a visit source from a non-empty allowed list returns only a source in that list and covers every listed source across a full cycle
theorem pickAt_stays_in_allowed_and_covers_cycle
    (allowed : List Source) (offset : Nat) (hNonEmpty : allowed ≠ []) :
    let cycle := (List.range allowed.length).filterMap (pickAt allowed offset)
    ValidPickedCycle allowed cycle := by
  intro cycle _
  constructor
  · intro s hs
    rcases List.mem_filterMap.mp hs with ⟨i, _, hi⟩
    exact pickAt_mem hi
  · intro _ s hs
    have hpos : 0 < allowed.length := List.length_pos_iff.mpr hNonEmpty
    rcases List.mem_iff_getElem.mp hs with ⟨k, hk, hget⟩
    let r := offset % allowed.length
    let i := (k + allowed.length - r) % allowed.length
    have hi_lt : i < allowed.length := Nat.mod_lt _ hpos
    have hr_lt : r < allowed.length := Nat.mod_lt _ hpos
    have hmod_eq : (i + offset) % allowed.length = k := by
      have h1 : (i + offset) % allowed.length = (i + r) % allowed.length := by
        dsimp [r]
        rw [Nat.add_mod i offset, Nat.add_mod i (offset % allowed.length), Nat.mod_mod offset allowed.length]
      rw [h1]
      have h2 : (i + r) % allowed.length = ((k + allowed.length - r) + r) % allowed.length := by
        dsimp [i]
        rw [Nat.mod_add_mod]
      rw [h2]
      have hsub : k + allowed.length - r + r = k + allowed.length := by omega
      rw [hsub, Nat.add_mod_right]
      exact Nat.mod_eq_of_lt hk
    refine List.mem_filterMap.mpr ⟨i, List.mem_range.mpr hi_lt, ?_⟩
    cases hList : allowed with
    | nil => contradiction
    | cons hd tl =>
        subst hList
        change (hd :: tl)[(i + offset) % (hd :: tl).length]? = some s
        rw [hmod_eq, List.getElem?_eq_getElem hk, hget]

-- Concrete tests (SPOTs):

theorem spot_tiktok_mobile_has_clean_tiktok_referer :
    let r := buildReferrer .tiktok "www.google.com" "ignored" "ignored" "path" .mobile
    r.referer = "https://www.tiktok.com/" ∧ r.query = "" ∧ r.querySource = "none" := by
  decide

theorem spot_instagram_mobile_uses_link_shim_and_desktop_uses_web :
    (buildReferrer .instagram "www.google.co.uk" "" "" "" .mobile).referer = "https://l.instagram.com/" ∧
    (buildReferrer .instagram "www.google.co.uk" "" "" "" .desktop).referer = "https://www.instagram.com/" := by
  decide

theorem spot_facebook_desktop_and_mobile_referers :
    (buildReferrer .facebook "www.google.de" "" "" "" .desktop).referer = "https://l.facebook.com/" ∧
    (buildReferrer .facebook "www.google.de" "" "" "" .mobile).referer = "https://m.facebook.com/" := by
  decide

theorem spot_four_platform_cycle_covers_tiktok_instagram_facebook_google :
    let allowed := [Source.google, .tiktok, .instagram, .facebook]
    let cycle := (List.range 10).filterMap (pickAt allowed 2)
    Source.google ∈ cycle ∧ Source.tiktok ∈ cycle ∧ Source.instagram ∈ cycle ∧ Source.facebook ∈ cycle := by
  decide

-- Refuted false twins:

def wrongTiktokWithSearchQuery : BuiltReferrer :=
  { source := .tiktok, referer := "https://www.tiktok.com/search?q=pricing", query := "pricing", querySource := "path" }

theorem refuted_social_with_search_query_rejected :
    ¬ ValidSocialReferrer .mobile wrongTiktokWithSearchQuery := by
  unfold ValidSocialReferrer wrongTiktokWithSearchQuery isSocial validSocialUrl
  decide

theorem refuted_unlisted_facebook_source_in_tiktok_only_plan_rejected :
    ¬ (∀ s ∈ [Source.tiktok, Source.facebook], s ∈ [Source.tiktok, Source.instagram]) := by
  decide

#print axioms social_referrers_clean_and_platform_owned
#print axioms google_and_direct_referrers_match_contract
#print axioms pickAt_stays_in_allowed_and_covers_cycle

end TrafficKit.ReferrerMix
