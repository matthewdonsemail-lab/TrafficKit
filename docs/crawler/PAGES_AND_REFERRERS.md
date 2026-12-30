# Pages, random order and Google referrers

## Pages

`src/crawl/crawl.blood`:

- `parse_sitemap(xml)` collects every `<loc>` URL (sitemap index or urlset), trimmed, deduped.
  If a sitemap has no `<loc>` tags, `pages` treats lines starting with `http` as pages.
- `extract_links(html, base)` reads `href="..."` and `href='...'`, resolves relative links
  against the page, keeps the same host, drops fragments, `mailto:`, `tel:`, `javascript:`,
  `data:`, and asset extensions (`.css`, `.js`, images, fonts, `.xml`, `.json`, ...).
- `shuffle(items, seed)` is Fisher-Yates driven by keyed BLAKE3, so page order is random but
  reproducible for a seed. In a plan, each cycle of `pages.len()` visits reshuffles, so pages
  rotate in a new random order rather than repeating the first order every cycle.

Example:

```powershell
.\traffickit.exe pages data/sitemap.example.xml
.\traffickit.exe pages saved.html --url https://example.com/ --html
```

## Google referrer and source markers

Real organic Google visits have no `utm_*` parameters; they arrive with a `Referer` from a
Google search page (or none, for privacy modes). TrafficKit's plan gives each visit:

- `referer`: `https://www.google.<tld>/search?q=<query>&sourceid=chrome&ie=UTF-8`, with the
  domain chosen from the fingerprint's country (`google.co.uk` for GB, `google.de` for DE, ...)
- `query`: words from the page path plus a modifier (or the keyword bank when the path has no
  words), percent-encoded with `+` for spaces
- `landing`: the page URL with `utm_source=google&utm_medium=organic&utm_campaign=organic`
  added (or appended with `&` when a query already exists)
- `source`: `"google"`

`http.browser.browser_headers` sends `referer` and flips `sec-fetch-site` to `cross-site` when
a referrer is present (`none` when empty). Marking a landing URL is metadata; it does not make a
visit a real Google visit. See `DOCS/safety/RULES.md`.
