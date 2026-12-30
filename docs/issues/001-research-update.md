## GitHub research and vendor update

Checked the HPACK sources with the GitHub API (`gh api repos/...`) and cloned the named
repos under `vendors/` as reference copies:

- `REGeneral/hpack-server` — Go, 111 KB, pushed 2026-12-26, **no licence file**. Vendored
  at `vendors/hpack-server` (`4f07e5b`): `docs/SPEC.md` (h2e1 budget set: `ix` indexing
  bound and `hs` header-block split), `clients/` probes and `testdata/` captures. Reference
  only; no licence file.
- `python-hyper/hpack` — MIT, vendored at `vendors/python-hpack` (`5ecef77`): RFC 7541
  vectors and encoder reference.
- `nghttp2/nghttp2` (MIT), `golang/net` (BSD-3-Clause), `hyperium/h2` (MIT) — checked via
  API; referenced in docs, not cloned.
- `bogdanfinn/tls-client` — BSD-3-Clause, vendored at `vendors/tls-client` (`00ae769`):
  the fhttp base that carries the `:path` bug.

## Blood and proof status

- `src/h2/hpack.blood` encodes `:path` from `HpackPolicy`: Chromium/WebKit/nghttp2 `/` ->
  `0x84`, sub-path -> `0x04`; Gecko `/` -> `0x04`, sub-path -> `0x05`; `index_path` is false
  for all engines, so `0x45` is unreachable.
- Byte-level tests pass: `blood check` is clean and `blood test` reports 35 passed.
- PDD Kit layout is in `plans/src/h2/encode_header.md`, `research/src/h2/encode_header.md`
  and `src/h2/HpackPath.model/HpackPath.lean`; `pdd-kit tool plan check` result is recorded
  in the research page.
- Still open: the encoded block is not sent on the wire (`crawl --live` uses
  `http.Client.get`); see issue #2.
