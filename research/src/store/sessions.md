# `sessions`: evidence and limits

[Module](__research__.md) · [Plan](../../../plans/src/store/sessions.md) · [Source](../../../src/store/store.blood)

## Evidence

- Live run `plan-example-2` on 30 Dec 2026 stored two sessions, visit transport `h2`/`tcp`, geo `0.0.0.0 VN UTC`, and session events for page/dwell/scroll.
- `schema.yaml` and `src/store/constants.blood` list `sessions`, `cookies`, `session_events`, `proxies`, plus new `visits` and `referrers` columns.
- Existing `data/traffickit.db` migrated through ignored `ALTER TABLE` statements and kept old plans readable.

## Limits

- Proxy table is schema-only; no sticky proxy assignment or CONNECT tunnel exists yet.
- 403/429 state uses a fixed 3600 s block; `Retry-After` parsing and per-IP rate budget are not yet implemented.
- Cookie parsing stores only `name=value`; domain/path/expiry attributes are not stored.
- `session_events` timestamps use the run start time rather than exact per-step wall times.
