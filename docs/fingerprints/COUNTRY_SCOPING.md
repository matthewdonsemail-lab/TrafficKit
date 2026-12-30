# Country scoping

Each fingerprint has a `country` (ISO 3166-1 alpha-2) taken from the country table in
`src/fingerprint/catalog.blood`. The table has 16 entries: US, GB, DE, FR, CA, AU, IN, JP, BR,
NL, ES, IT, SE, SG, ZA, MX. Each entry carries:

- locale (`en-GB`, `de-DE`, ...)
- Accept-Language (`en-GB,en;q=0.9`, ...)
- IANA time zone (`Europe/London`, ...)
- Google search domain (`www.google.co.uk`, ...)

`fingerprints --synth --seed N --count 24` pairs 9 browser templates with countries by
`(i * 7 + seed * 3) % 16`, so a full store covers every country at least once and shows browser
and device mix per country. `traffickit fingerprints` prints counts by country, browser and device;
`--country GB --browser chrome --device desktop` filters them.

`plan --country GB` scopes the pool before planning, so every visit uses a GB fingerprint, and
the referrer builder uses the matching Google domain (`https://www.google.co.uk/search?...`).
If the scope matches no fingerprints, the plan has zero visits and the CLI says so.

How many fingerprints per country:

```powershell
.\traffickit.exe fingerprints
.\traffickit.exe fingerprints --country GB --json
```
