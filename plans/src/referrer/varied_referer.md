Status: draft

# `referer_for_source` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `referrer`, `social`, `tiktok`, `instagram`, `facebook` |

# Summary

- **What it does:** Builds browser-accurate `Referer` headers and rotates visit sources across Google search, TikTok, Instagram, Facebook, and direct traffic.
- **Entrypoints:**
  - `referer_for_source(source, country, query, query_source, device, seed)` → `referer_for_source`: Returns the platform-matched `Referer` URL, stored `query`, and `query_source` for `google`, `tiktok`, `instagram`, `facebook`, or `direct`, or `None` for an unknown source.

[Module](__plan__.md) · [Research](../../../research/src/referrer/varied_referer.md) · [Proof strategy](../../../research/src/referrer/varied_referer.md#proof-strategy) · [Source](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/referrer/varied.blood)

```mermaid
flowchart LR
  P["allowed sources: google, tiktok, instagram, facebook"] --> S["pick_source selects slot source"]
  S -->|"google"| G["https://google.<cc>/search?q=<query>"]
  S -->|"tiktok"| T["https://www.tiktok.com/, query empty"]
  S -->|"instagram"| I["mobile l.instagram.com / desktop www.instagram.com, query empty"]
  S -->|"facebook"| F["mobile m.facebook.com / desktop l.facebook.com, query empty"]
  S -.->|"unknown source"| X["returns None"]
```

**Caption:** The diagram shows one visit's referrer construction from left to right. Proposed functions `pick_source` and `referer_for_source` in `src/referrer/varied.blood` choose an allowed source and emit its platform `Referer`. `search_url` in `src/referrer/referrer.blood` is assumed to percent-encode Google queries.

`referer_for_source` accepts `source`, `country`, `query`, `query_source`, `device`, and `seed`. When `source` is `google`, it delegates to `search_url(country, query, seed)` and preserves `query` and `query_source`. When `source` is `tiktok`, `instagram`, or `facebook`, it emits that platform's HTTPS origin or link-shim origin (`https://www.tiktok.com/`, `https://l.instagram.com/` on mobile or tablet and `https://www.instagram.com/` on desktop, `https://m.facebook.com/` on mobile or tablet and `https://l.facebook.com/` on desktop) and clears `query` to `""` and `query_source` to `"none"`. When `source` is `direct`, it emits `""` with empty `query`. Any unknown `source` returns `Option.None`. `organic_landing` keeps the target page URL unchanged with no synthetic `utm_*` or `TrafficKit` markers.

## Decisions

- **Which `Referer` values do TikTok, Instagram, and Facebook send on outbound clicks?** Assumed from browser `strict-origin-when-cross-origin` and Meta link-shim behavior. TikTok sends `https://www.tiktok.com/`. Instagram sends `https://l.instagram.com/` on mobile or tablet and `https://www.instagram.com/` on desktop. Facebook sends `https://m.facebook.com/` on mobile or tablet and `https://l.facebook.com/` on desktop.
- **Do social visits append `fbclid` or `ttclid` query parameters to the landing URL?** Still open: whether social visits should keep clean organic URLs or append synthetic click IDs. Until someone answers, the plan assumes clean organic landing URLs (`landing == page`), matching `organic_landing` in `src/referrer/referrer.blood`.
- **What is the default source list when `traffickit plan` runs without `--sources`?** **Answer:** approved under the recorded assumption (`google` when `--sources` is omitted, and mixed platforms when `--sources` is passed, such as `--sources google,tiktok,instagram,facebook`) [chat, 2 Jan 07:49 UTC](pdd-chat:pkccf97452?at=2027-01-02T07%3A49%3A29.349Z).

# Entrypoints

## 1. `referer_for_source(source, country, query, query_source, device, seed)` → [`referer_for_source`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/referrer/varied.blood#L66-L119)

- **Description:** Returns the platform-matched `Referer` URL, stored `query`, and `query_source` for `google`, `tiktok`, `instagram`, `facebook`, or `direct`, or `None` for an unknown source.

### Formal Spec

<details>
<summary>Formal spec</summary>

Not written yet. Blood has no in-place proof tool. The specification predicates and theorems live in `src/referrer/ReferrerMix.model/ReferrerMix.lean`.

</details>

### Invariants

<details>
<summary>TikTok, Instagram, and Facebook visits emit platform-owned HTTPS referrers with an empty search query</summary>

```mermaid
flowchart LR
  M["social source + device"] -->|"tiktok, any device"| T["https://www.tiktok.com/, query = ''"]
  M -->|"instagram, mobile / desktop"| I["https://l.instagram.com/ or https://www.instagram.com/, query = ''"]
  M -->|"facebook, mobile / desktop"| F["https://m.facebook.com/ or https://l.facebook.com/, query = ''"]
  M -.->|"?q= search path on social host"| X["rejected by ValidSocialReferrer"]
```

**Caption:** Social visits never carry Google search queries or query strings on the `Referer` header, and their stored `query` and `query_source` fields reset to `""` and `"none"`.

**Formal spec**

[`ReferrerMix.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/referrer/ReferrerMix.model/ReferrerMix.lean#L43-L112)

```lean
-- proposed
-- TikTok, Instagram, and Facebook visits emit platform-owned HTTPS referrers with an empty search query
def ValidSocialReferrer (d : Device) (r : BuiltReferrer) : Prop :=
  isSocial r.source = true →
    validSocialUrl r.source d r.referer = true ∧
    r.query = "" ∧
    r.querySource = "none" ∧
    !(r.referer.contains '?')

-- TikTok, Instagram, and Facebook visits emit platform-owned HTTPS referrers with an empty search query
theorem social_referrers_clean_and_platform_owned
    (src : Source) (dom raw enc qs : String) (dev : Device) :
    ValidSocialReferrer dev (buildReferrer src dom raw enc qs dev) := by
  cases src <;> cases dev <;>
    simp [ValidSocialReferrer, buildReferrer, isSocial, validSocialUrl] <;>
    decide
```

**Tests**

<details>
<summary>Scenario: TikTok, Instagram, and Facebook emit clean device-matched HTTPS referrers without queries</summary>

```gherkin
@unit @passed
Scenario: TikTok, Instagram, and Facebook emit clean device-matched HTTPS referrers without queries
  Given social sources tiktok, instagram, and facebook across mobile and desktop devices
  When  referer_for_source builds the visit referrer even when a page search phrase was supplied
  Then  tiktok emits https://www.tiktok.com/, instagram emits l.instagram.com on mobile and www.instagram.com on desktop, facebook emits m.facebook.com on mobile and l.facebook.com on desktop, and query is empty
```

</details>

<details>
<summary>Scenario: A TikTok referrer carrying a search query string is rejected</summary>

```gherkin
@unit @passed
Scenario: A TikTok referrer carrying a search query string is rejected
  Given a tiktok referrer https://www.tiktok.com/search?q=pricing with non-empty query
  When  ValidSocialReferrer checks the record
  Then  the record fails ValidSocialReferrer
```

</details>

</details>

<details>
<summary>Google visits emit a country-matched Google search URL and direct visits emit an empty referrer</summary>

```mermaid
flowchart LR
  G["source = google, country = GB, query = pricing guide"] --> U["https://www.google.co.uk/search?q=pricing+guide..."]
  D["source = direct"] --> E["referer = '', query = '', query_source = 'none'"]
```

**Caption:** Google visits preserve country-domain search URLs and non-empty search queries, whereas direct visits clear both `referer` and `query`.

**Formal spec**

[`ReferrerMix.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/referrer/ReferrerMix.model/ReferrerMix.lean#L51-L130)

```lean
-- proposed
-- Google visits emit a country-matched Google search URL and direct visits emit an empty referrer
def ValidSearchOrDirectReferrer (googleDomain encodedQuery : String) (r : BuiltReferrer) : Prop :=
  (r.source = .google →
    r.referer.startsWith s!"https://{googleDomain}/search?q={encodedQuery}" = true ∧
    r.query ≠ "") ∧
  (r.source = .direct →
    r.referer = "" ∧ r.query = "" ∧ r.querySource = "none")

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
```

**Tests**

<details>
<summary>Scenario: Google GB keeps www.google.co.uk search query and direct emits empty strings</summary>

```gherkin
@unit @passed
Scenario: Google GB keeps www.google.co.uk search query and direct emits empty strings
  Given a google visit for GB with query pricing guide and a direct visit
  When  referer_for_source builds both referrers
  Then  the google visit starts with https://www.google.co.uk/search?q=pricing+guide and the direct visit has an empty referer and query
```

</details>

</details>

<details>
<summary>Picking a visit source from a non-empty allowed list returns only a source in that list and covers every listed source across a full cycle</summary>

```mermaid
flowchart LR
  A["allowed = [google, tiktok, instagram, facebook]"] --> C["10 planned visits"]
  C --> Y["every visit source is in allowed, and all 4 platforms appear"]
  A2["allowed = [tiktok, instagram]"] -.->|"facebook emitted"| X["rejected by ValidPickedCycle"]
```

**Caption:** `pick_source` stays strictly inside the caller's allowed source list and covers every requested source within `allowed.length` visits.

**Formal spec**

[`ReferrerMix.lean`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/2d6eba8f77d260812d8a13c0eb53feb23e3dafd2/src/referrer/ReferrerMix.model/ReferrerMix.lean#L59-L163)

```lean
-- proposed
-- Picking a visit source from a non-empty allowed list returns only a source in that list and covers every listed source across a full cycle
def ValidPickedCycle (allowed : List Source) (picked : List Source) : Prop :=
  allowed ≠ [] →
    (∀ s ∈ picked, s ∈ allowed) ∧
    (picked.length ≥ allowed.length → ∀ s ∈ allowed, s ∈ picked)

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
```

**Tests**

<details>
<summary>Scenario: Ten visits over google, tiktok, instagram, and facebook cover all four and reject unlisted platforms</summary>

```gherkin
@unit @passed
Scenario: Ten visits over google, tiktok, instagram, and facebook cover all four and reject unlisted platforms
  Given allowed sources google, tiktok, instagram, and facebook
  When  pick_source runs across 10 slots
  Then  all four sources appear in the 10 visits and no unlisted platform is returned
```

</details>

</details>

# Glossary

<details>
<summary>Glossary</summary>

Shared vocabulary for humans and agents.

## Referrer mix

**Source**:
The visit origin stored in `visits.source` (`google`, `tiktok`, `instagram`, `facebook`, or `direct`), matching `visit_source` in `schema.yaml`.

**Link shim**:
The intermediate redirect host (`l.instagram.com` or `l.facebook.com`) that Meta apps and browsers use on outbound clicks so only the platform origin reaches the destination `Referer` header.

**ValidSocialReferrer**:
The specification predicate requiring social visits (`tiktok`, `instagram`, `facebook`) to emit only their device-appropriate HTTPS platform origin with no `?` query string and empty `query`.

**ValidSearchOrDirectReferrer**:
The specification predicate requiring `google` visits to start with `https://<googleDomain>/search?q=<encodedQuery>` and `direct` visits to emit an empty `referer` and `query`.

**ValidPickedCycle**:
The specification predicate requiring picked sources to belong to `allowed` and to cover all of `allowed` once at least `allowed.length` visits are scheduled.

## Checking

**Invariant**:
A rule about what the code does that must hold in every case, checked by its **tests** and, where the tools allow, by a **formal spec** or **formal model**.

**Test**:
One concrete example of an **invariant**, with real values, checked against a **formal spec**, a **formal model**, or the running app.

**Formal spec**:
The contract written on the code or its Lean specification module and checked by Lean.

## Relationships

- `pick_source` selects a **Source** satisfying **ValidPickedCycle**, and `referer_for_source` turns that **Source** into a `VisitReferrer` satisfying **ValidSocialReferrer** and **ValidSearchOrDirectReferrer**.

## Flagged ambiguities

- Outbound social clicks never send the full post or reel path under modern `strict-origin-when-cross-origin` and Meta link-shim policies. Settled: social referrers carry the platform origin URL ending in `/`, never a post path or search query.

## Trusted Computing Base

**Google query encoder (`traffickit.referrer.search_url`)** *(assumed)*:
`referer_for_source` relies on `search_url` and `google_domain` in `src/referrer/referrer.blood` to percent-encode the search phrase and attach `&hl=` for non-English countries. → [`referrer.blood:96-127`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/8432e2f50a88d1eae1a26f19ae3e0678621e9a8a/src/referrer/referrer.blood#L96-L127)

**Browser `Referer` forwarding (`traffickit.browser.load`)** *(assumed)*:
The proof covers the string `referer_for_source` produces, not how `blood-browser` forwards `--referer` on navigation. → [`browser.blood:1-232`](https://github.com/matthewdonsemail-lab/TrafficKit/blob/8432e2f50a88d1eae1a26f19ae3e0678621e9a8a/src/browser/browser.blood#L1-L232)

</details>
