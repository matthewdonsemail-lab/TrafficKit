# HPACK `:path` representation is a browser tell (fhttp index-5 bug)

## Summary

A request can match JA3, JA4, peetprint and the Akamai HTTP/2 hash and still be rejected
because of how HPACK encodes `:path`. Chrome sends literal-without-indexing at static name
index 4 (`0x04`); fhttp/tls-client sent literal-with-incremental-indexing at index 5
(`0x45`) on every request. TrafficKit's Blood encoder must follow the policy of the browser
it claims to be and never emit the fhttp byte. This issue tracks the model, the proof and the
regression guard for that rule.

## Direct source (Scraping Enthusiasts)

- Discord message, Hendrvxx, 20 Dec 2026, `#non-js-scraping`,
  [`1584010608586793023`](https://discord.com/channels/737009125862408274/830411981961691136/1584010608586793023):
  > It encodes `:path` differently to Chrome at the HPACK layer. Chrome sends Literal without
  > Indexing referencing static index 4 (0x04). fhttp sends Literal with Incremental Indexing
  > referencing index 5 (0x45). Every request. The index half is a bug in
  > http2/hpack/tables.go. addEntry does t.byName[f.Name] = id with no existence check, so
  > `:path` gets written at id 4 and immediately overwritten by 5.
- Discord message, Hendrvxx, 23 Dec 2026,
  [`1585107742241202208`](https://discord.com/channels/737009125862408274/830411981961691136/1585107742241202208):
  the follow-up corrects the first post: index 5 is not a bug by itself; Firefox uses it on
  sub-paths. The bug is using incremental indexing at index 5 for `:path` on every request.
- Discord message, Hendrvxx, 27 Dec 2026,
  [`1586562990470340689`](https://discord.com/channels/737009125862408274/830411981961691136/1586562990470340689):
  follow-up and release of the hpack-server probe.
- Extracted articles in this repo:
  `docs/research/SOURCE_fingerprint-you-didnt-choose.txt`,
  `docs/research/SOURCE_fingerprinting-the-encoder.txt`,
  `docs/research/SOURCE_fingerprinting-the-encoder-part-ii.txt`.

## How the tell works

JA4 is TLS only. Peetprint is TLS parameters. The Akamai HTTP/2 fingerprint covers SETTINGS,
WINDOW_UPDATE, PRIORITY and pseudo-header order. None of them hash HPACK representation. A
server that decodes HPACK itself can resolve the claimed browser from `user-agent` or
`sec-ch-ua`, compare the representation sequence and dynamic table behaviour, and reject a
mismatch with 403 even when every published hash matches.

| Claimed client | `:path /` | Sub-path (e.g. `/pricing`) |
|---|---|---|
| Chromium (and WebKit, nghttp2 policy) | indexed static entry 4 (`0x84`) | literal without indexing, name index 4 (`0x04`) |
| Gecko (Firefox) | literal without indexing, name index 4 (`0x04`) | literal without indexing, last duplicate static name index 5 (`0x05`) |
| fhttp / tls-client (bug) | incremental indexing, name index 5 (`0x45`) | incremental indexing, name index 5 (`0x45`) |

The h2e1 policy vector (`src/h2/hpack.blood`) covers seven choices:
`exact_indexed`, `first_name`, `index_method`, `index_path`, `huffman_always`,
`priority_flag`, `never_index_authorization`, plus budget axes (indexing bound, cookie
threshold, DATA frame cap, header block cap, table response).
TrafficKit vectors: Chromium `h2e1_ifnnspn_t`, Gecko `h2e1_llynapy_t`,
WebKit `h2e1_ifynsny_c`, nghttp2/curl_cffi `h2e1_ifynspy_c`.

## How Blood overcomes it

- `src/h2/hpack.blood` holds one `HpackPolicy` per engine. `encode_header` resolves `:path`
  through the policy, not through a single generic encoder:
  - exact `/` on Chromium/WebKit/nghttp2: indexed static 4 (`0x84`);
  - exact `/` on Gecko: literal without indexing at index 4 (`0x04`);
  - sub-path on Chromium/WebKit/nghttp2: literal without indexing, first static name index 4
    (`0x04`);
  - sub-path on Gecko: literal without indexing, last static name index 5 (`0x05`);
  - `mut_incremental = p.index_path` is false for every modelled engine, so `:path` never
    enters the dynamic table and `0x45` is never written.
- `src/http/browser.blood` builds the HTTP/2 header list in browser pseudo-header order
  (`m,a,s,p` Chromium, `m,p,a,s` Gecko, `m,s,a,p` WebKit) and calls the same encoder in
  `build_request`.
- Byte-level Blood tests in `src/h2/hpack.blood` assert the `:path` bytes above and the
  dynamic-table and Huffman rules.

## PDD Kit model and Lean proof

The `pdd-kit-manual` layout is followed under `plans/` and `research/`:

- Plan: `plans/src/h2/encode_header.md`
- Research: `research/src/h2/encode_header.md`
- Lean model: `src/h2/HpackPath.model/HpackPath.lean`

Checked with Lean 4.37.0:

```text
lean src/h2/HpackPath.model/HpackPath.lean
exit 0
chromium_root_path              : pathFirstByte .chromium "/" = 0x84
chromium_sub_path (p ≠ "/")     : pathFirstByte .chromium p = 0x04
gecko_root_path                 : pathFirstByte .gecko "/" = 0x04
gecko_sub_path (p ≠ "/")        : pathFirstByte .gecko p = 0x05
never_incremental_index_five    : pathFirstByte e p ≠ 0x45
```

`#print axioms` shows only `propext` and `Classical.choice` (no `sorryAx`). The Lean model
proves the representation rule; the Blood encoder is tied to it by the byte-level tests, not
by a machine-checked refinement proof. Blood has no PDD Kit proof backend.

## Acceptance

- [x] Policy-aware `:path` encoding in Blood.
- [x] Byte-level Blood tests for `/` and sub-paths on Chromium and Gecko.
- [x] Lean model proved and checked with `#print axioms`.
- [ ] Send the encoded block on the wire over a real HTTP/2 connection. Tracked in the live
      transport issue; today `crawl --live` uses `http.Client.get` and does not transmit the
      HPACK block.
- [ ] Cross-check capture with the external `REGeneral/hpack-server` probe when the transport
      is wired.

---

Filed: https://github.com/matthewdonsemail-lab/TrafficKit/issues/1
