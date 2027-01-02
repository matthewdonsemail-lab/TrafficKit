# `referer_for_source`: evidence and proof strategy

[Module](__research__.md) · [Plan](../../../plans/src/referrer/varied_referer.md) · [Invariants](../../../plans/src/referrer/varied_referer.md#invariants)

[Source](../../../src/referrer/varied.blood) · [Lean model](../../../src/referrer/ReferrerMix.model/ReferrerMix.lean)

## Real browser and analytics referrer evidence

1. **Referrer-Policy (`strict-origin-when-cross-origin`) and link shims**:
   - Modern Chromium, WebKit, and Gecko default cross-origin navigations to `strict-origin-when-cross-origin`, stripping path and query components across HTTPS origins unless overridden by a same-site link shim.
   - **TikTok** outbound bio and video links arrive with `Referer: https://www.tiktok.com/`.
   - **Instagram** mobile and in-app outbound clicks route through Meta's link shim and send `Referer: https://l.instagram.com/`; desktop web sends `https://www.instagram.com/` or `https://l.instagram.com/`.
   - **Facebook** mobile web and app link-shim navigations send `Referer: https://m.facebook.com/` or `https://l.facebook.com/`; desktop web routes outbound links through `https://l.facebook.com/`.
   - Google Analytics 4's default channel-group rules classify `tiktok.com`, `instagram.com` / `l.instagram.com`, and `facebook.com` / `m.facebook.com` / `l.facebook.com` under **Organic Social** when no paid `utm_medium` parameter is present.
2. **TrafficKit integration (`src/referrer/varied.blood` and `src/traffic/traffic.blood`)**:
   - `schema.yaml` extends `visit_source` to `[google, tiktok, instagram, facebook, direct]`.
   - `build_plan_with_sources` and `traffickit plan --sources ...` rotate visit sources through `pick_source` and construct each `VisitReferrer` with `referer_for_source`, while `build_plan` defaults to `["google"]` for backward compatibility.

## Proof strategy

1. Prove `src/referrer/ReferrerMix.model/ReferrerMix.lean` with Lean 4.37.0 (`~/.elan/bin/lean.exe ReferrerMix.lean`).
   - `social_referrers_clean_and_platform_owned`: proven by exhaustive case split on `Source` and `Device`.
   - `google_and_direct_referrers_match_contract`: proven for arbitrary `dom`, non-empty `raw` and `enc`, and all `Source` constructors.
   - `pickAt_stays_in_allowed_and_covers_cycle`: proven for every non-empty `allowed : List Source` and arbitrary `offset : Nat` by constructing the modular inverse index `i = (k + allowed.length - offset % allowed.length) % allowed.length`.
   - `#print axioms` on all three theorems prints `[propext, Classical.choice, Quot.sound]` only (zero `sorryAx`).
   - All four concrete tests (`spot_*`) and both refuted false twins (`refuted_*`) pass `decide`.
2. Tie the proven model to `src/referrer/varied.blood` and `src/traffic/traffic.blood` via unit tests verifying 4-platform rotation and clean social referrers.

## Verdict and limits

- **Lean 4 check:** `lean.exe ReferrerMix.lean` exited `0` (0 `sorry`, standard axioms only).
- **Adversarial review:** Not attacked by two external model families because only Gemini sub-agents are available in this session.
- **Scope limits:** `referrers.google_domain` in `data/traffickit.db` stores `traffickit.crawl.host_of(v.referer)` (for example `www.tiktok.com` or `l.instagram.com` on social visits) without renaming the existing SQLite column. `blood-browser` navigation remains outside the Lean proof.
