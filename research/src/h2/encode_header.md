# `encode_header`: evidence and limits

[Module](__research__.md) · [Plan](../../../plans/src/h2/encode_header.md) ·
[Invariants](../../../plans/src/h2/encode_header.md#invariants)

[Source](../../../src/h2/hpack.blood) · [Lean model](../../../src/h2/HpackPath.model/HpackPath.lean) ·
[Issue 1](https://github.com/matthewdonsemail-lab/TrafficKit/issues/1)

## Evidence

The finding comes from the Scraping Enthusiasts Discord server and three articles by
Hendrvxx (December 2026):

- Discord, 20 Dec 2026, `#non-js-scraping`,
  [1584010608586793023](https://discord.com/channels/737009125862408274/830411981961691136/1584010608586793023):
  Chrome sends `:path` as literal without indexing at static index 4 (`0x04`); fhttp sends
  literal with incremental indexing at index 5 (`0x45`) on every request because `addEntry`
  overwrites the `byName` map. JA3, JA4, peetprint and the Akamai hash matched Chrome and the
  site still returned 403.
- Discord, 23 Dec 2026,
  [1585107742241202208](https://discord.com/channels/737009125862408274/830411981961691136/1585107742241202208):
  correction: index 5 is used by Firefox on sub-paths; the bug is incremental indexing every
  request. Defines the h2e1 policy vector.
- Discord, 27 Dec 2026,
  [1586562990470340689](https://discord.com/channels/737009125862408274/830411981961691136/1586562990470340689):
  Part II and release of `REGeneral/hpack-server`.
- Extracted articles: `docs/research/SOURCE_fingerprint-you-didnt-choose.txt`,
  `docs/research/SOURCE_fingerprinting-the-encoder.txt`,
  `docs/research/SOURCE_fingerprinting-the-encoder-part-ii.txt`; summary in
  `docs/research/SCRAPING_ENTHUSIASTS.md`.

The Blood implementation reads those choices into `HpackPolicy`
(`src/h2/types.blood`) and enforces them in `encode_header` (`src/h2/hpack.blood`, around
lines 267-330). Relevant lines:

- `:path` exact static match on Gecko -> `push_int(mut out, 4, 0x00, 4)` then the value;
- non-exact `:path` -> `static_name_index(name, p.first_name)` gives 4 for Chromium,
  WebKit and nghttp2 and 5 for Gecko;
- `if name == ":path" { mut_incremental = p.index_path }`, and `index_path` is false for
  all four policies, so the literal-without-indexing branch runs and `dyn_add` is skipped.

## Proof strategy

1. Model the `:path` branch only: engine -> `exactIndexed`, `indexPath`, `nameIndex`,
   `pathFirstByte`. The model is `src/h2/HpackPath.model/HpackPath.lean`.
2. Prove closed cases (`/` on Chromium and Gecko) by `decide`, and sub-path cases for an
   arbitrary string `p ≠ "/"` by `simp`.
3. Prove `pathFirstByte e p ≠ 0x45` for all four engines and all strings by case split, and
   `indexPath e = false` for all engines.
4. Check `#print axioms` on every public theorem. No `sorry`; only `propext` and
   `Classical.choice` appear.

Commands and results (Lean 4.37.0, Windows):

```text
$ ~/.elan/toolchains/leanprover--lean4---v4.37.0/bin/lean src/h2/HpackPath.model/HpackPath.lean
'...chromium_root_path' depends on axioms: [propext, Classical.choice]
'...chromium_sub_path' depends on axioms: [propext, Classical.choice]
'...gecko_root_path' depends on axioms: [propext, Classical.choice]
'...gecko_sub_path' depends on axioms: [propext, Classical.choice]
'...never_incremental_index_five' depends on axioms: [propext, Classical.choice]
'...path_never_incrementally_indexed' does not depend on any axioms
LEAN_EXIT=0
```

`pdd-kit tool plan check --repo . plans/src/h2/encode_header.md` exits 1 on this working
copy. The remaining shape errors are commit-pinned permalinks for `src/h2/hpack.blood` and
`src/h2/HpackPath.model/HpackPath.lean` (the work is uncommitted, so no commit URL exists
for the new lines), the invariant-sentence comments parsed from the quoted model block, and
the `**Formal spec**` group label the checker asks for. Re-run the check after the change is
committed and adjust the links to that commit.

Blood tests that tie the model cases to the encoder (`src/h2/hpack.blood`):

- `Chromium and WebKit index :path / and send a sub path as literal without indexing idx 4`
  (asserts `root[1] == 0x84`, `chrome_sub[1] == 0x04`, `webkit_sub[1] == 0x04`);
- `Gecko sends :path / as literal named index 4 with Huffman / and sub paths with last-name index 5`
  (asserts `g[1] == 0x04`, `s[1] == 0x05`);
- `the static table and Huffman table match RFC 7541` (static index 4 and 5 values);
- `authorization and short cookies follow each engine's never-indexed rule`,
  `table offer response and size update follow the h2e1 table`,
  `indexing size bound follows each policy as a fraction of the table`.

Run with `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/blood.ps1 test`
from the repository root.

## Trust boundary and limits

- The Lean proof is about the model, not the Blood code. Blood has no PDD Kit proof backend
  (registered backends are Lean, Verus, LemmaScript, Pulse and Gobra), so the link from
  model to `src/h2/hpack.blood` is byte-level tests only. A bug in the Blood branch that the
  tests do not hit would not be caught by the Lean proof.
- The model covers the first byte for `:path`; it does not model Huffman bytes, other
  headers, dynamic table contents after other headers, or integer continuation bytes. Tests
  cover some of those cases.
- `data_frame_cap` and `header_block_cap` in `HpackPolicy` are not used by `encode_block`;
  header-block splitting is not implemented.
- `build_request` creates a new encoder per request, so the dynamic table does not carry
  across requests on one connection.
- The encoder is not sent on the wire. `crawl --live` uses `http.Client.get` with header
  pairs only (issue 2), so this proof does not yet affect traffic from the CLI.
- Cross-check against the external `REGeneral/hpack-server` probe is pending the transport.
  The server has no license file and is not vendored.

## Related

- [System overview](../../../docs/overview/SYSTEM_OVERVIEW.md)
- [HPACK research notes](../../../docs/research/SCRAPING_ENTHUSIASTS.md)
