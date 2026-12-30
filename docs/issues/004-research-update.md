## GitHub research and fix update

Searched GitHub with `gh api search/repositories` and `search/code` for organic Google
referrer and `utm_*` usage. Results were UTM URL builders (for example
`freshjuice-dev/campaign-url-builder.com`, `sumitchatterjee502/UTM-Builder`,
`Touchstone-Infotech-LLP/utm-builder`): they add campaign parameters on purpose for
analytics. Google organic search results do not append `utm_*` to the clicked URL; Google
Ads uses `gclid`. No library is needed for this issue.

Fixed in Blood:

- `src/referrer/referrer.blood::organic_landing` now returns the page URL unchanged; the
  `UTM` constant is removed from `src/referrer/constants.blood`.
- Tests updated in `src/referrer/referrer.blood` and `src/traffic/traffic.blood` (landing
  equals page, existing query string kept).
- Docs updated: `docs/crawler/PAGES_AND_REFERRERS.md`, `docs/architecture/BLOOD_VARIANT.md`,
  `docs/overview/SYSTEM_OVERVIEW.md`, `docs/research/BEST_PRACTICES.md`.
- `blood check` clean; `blood test` reports 35 passed.

All acceptance items are met, so this issue is closed.
