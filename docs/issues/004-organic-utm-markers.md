# Google organic landing URLs carry synthetic utm_* markers

## Summary

`src/referrer/referrer.blood::organic_landing` appends
`?utm_source=google&utm_medium=organic&utm_campaign=organic` to every landing URL when the
visit is a Google search visit. Google organic search results do not append `utm_*` tags to
the clicked URL. Analytics tools add those tags, not Google. A site that compares the
`Referer: https://www.google.co.uk/search?...` with a landing URL carrying
`utm_source=google&utm_medium=organic` sees a mismatch and a common bot pattern. Google Ads
uses `gclid`; organic results carry no UTM parameters unless the page itself adds them.

## Where it is

- `src/referrer/referrer.blood`: `organic_landing(page, seed)` returns
  `${page}?utm_source=google&utm_medium=organic&utm_campaign=organic`.
- `src/traffic/traffic.blood::build_plan` sets `landing = organic_landing(page, seed)` and
  `referer = search_url(...)`, then stores both in the `visits` row.
- Tests in `src/referrer/referrer.blood` assert the UTM string.

## Why it matters

- The site sees its own URL rewritten with marketing parameters it never linked. Many sites
  ignore or strip unknown parameters, and some canonicalise or reject them.
- The goal of TrafficKit is to look like a Google organic visit. A real visitor clicks a
  result and lands on the exact URL the site ranks; the browser then sends the Google search
  URL as `Referer`.
- The code already checks whether `page` contains `utm_source=` and leaves it alone; the
  default should be to leave the page URL unchanged.

## Acceptance

- [ ] Keep `landing` equal to the page URL (query parameters already on the page preserved).
- [ ] Send `Referer` as the country Google search URL for the visit's query.
- [ ] Remove or make optional the `organic_landing` UTM injection; update the Blood tests
      and the `PAGES_AND_REFERRERS` doc.
- [ ] Keep `utm_*` only for explicit campaign plans where the operator adds them to the page
      list on purpose.

---

Filed: https://github.com/matthewdonsemail-lab/TrafficKit/issues/4
