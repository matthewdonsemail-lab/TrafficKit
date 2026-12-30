# Scraping Enthusiasts and the h2e1 articles: HPACK, UA and libraries

Research notes from December 2026. Sources: the Scraping Enthusiasts Discord server read with
the `log` CLI, and three posts on `hendrvx.bearblog.dev` (now 404 live, read from the Wayback
Machine). Extracted article text is in `DOCS/research/SOURCE_*.txt`.

## How the Discord was searched

Account: `sourcedandsoldtothehighestbidder` (log direct-API engine). Server:
`Scraping Enthusiasts` (id `737009125862408274`). The HPACK thread is in
`#non-js-scraping` (id `830411981961691136`). User-Agent and client-hint talk sits mostly in
`#general` (`737009125862408277`), `#stealth-issues` (`737010875960918058`) and
`#non-js-scraping`.

```sh
log discord chats --account sourcedandsoldtothehighestbidder --json
log discord search --account sourcedandsoldtothehighestbidder --server "Scraping Enthusiasts" --query "HPACK" --limit 10 --json
log discord read --account sourcedandsoldtothehighestbidder --channel 830411981961691136 --after <id> --limit 25 --json
```

`log search "<q>" --platform discord` only indexes DMs and groups on this setup;
`log discord search --server ...` is the command that reads server channels.

## The h2e1 series (Hendrvxx)

Three posts, all announced in `#non-js-scraping` by **Hendrvxx**:

| Date | Post | Discord message id | Wayback snapshot |
|---|---|---|---|
| 19 Dec 2026 | The Fingerprint You Didn't Choose | `1584010608586793023` (20 Dec, first finding) | `20261222012544` |
| 22 Dec 2026 | Fingerprinting the Encoder | `1585107742241202208` | `20261223055732` |
| 26 Dec 2026 | Fingerprinting the Encoder - Part II | `1586562990470340689` | `20261228052908` |

The first Discord post (20 Dec) is the short version of the `:path` finding: fhttp/tls-client
sent `:path` as Literal with Incremental Indexing at index 5 (`0x45`) where Chrome sent
Literal without Indexing at index 4 (`0x04`), caused by `addEntry` in
`http2/hpack/tables.go` overwriting the name map with no existence check. Peetprint, JA4 and
the Akamai hash all matched Chrome, so no public fingerprint saw it.

Only reply in the thread: JWriter20, 27 Dec, "Cool research, appreciate it"
(`1586593439632457789`).

### What the posts say

**The fingerprint layer (post 1).** After TLS and HTTP/2 SETTINGS/WINDOW_UPDATE/priority
match, the remaining visible difference is header encoding. Akamai format = SETTINGS |
WINDOW_UPDATE | PRIORITY | pseudo-header order. JA4 is TLS only. Peetprint is TLS parameters.
None covers HPACK representation. A detector that decodes HPACK can resolve the claimed
browser from `user-agent` or `sec-ch-ua`, then diff the observed representation sequence and
dynamic table behaviour against the expected profile for that version. Being able to match
the published hashes is not enough, because HPACK is per-hop: a MITM proxy or CDN re-encodes
and hides the client's real policy.

**The seven-axis policy vector h2e1 (post 2).** Instead of hashing observed bytes, hash the
policy inferred from them, because the byte changes with the path but the policy does not.

| # | Axis | Values |
|---|---|---|
| 1 | Exact name+value match (`:path /`) indexed? | `i` indexed / `l` literal |
| 2 | Name-only fallback with duplicate static names | `f` first / `l` last |
| 3 | Incrementally index `:method`? | `y` / `n` |
| 4 | Incrementally index `:path`? | `y` / `n` |
| 5 | Huffman tie break | `s` strictly shorter / `e` equal-or-shorter / `a` always |
| 6 | PRIORITY flag on HEADERS (session layer, not the encoder) | `p` / `n` |
| 7 | Never Indexed for `authorization`? | `y` / `n` |

Format: `h2e1_<vector>_<table response>` (`t` takes the server offer, `c` caps at 4096,
`n` never signals). Pseudo-header order (Chromium `m,a,s,p`, Gecko `m,p,a,s`, WebKit
`m,s,a,p`) is deliberately out of the vector because it is header order, not an encoder
choice, and the Akamai hash already covers it. Tiers: 0 passive sub-path request; 1 adds a
root request; 2 adds server-owned SETTINGS; 3 adds page control (unusual method, e.g.
DELETE). Part II corrections: position 5 needs three states (Gecko is `always`, the `e` state
has no known client); the table-size component records what the client did with the offer
rather than the number; position 4 was right to stay (httpx and Go index `:path`).

**Part II measurements (warm connections, server offers 8192 unless stated):**

| Client | Vector | Table | Cookie < 20 B | Index bound | DATA frame cap |
|---|---|---|---|---|---|
| Chromium 159 | `ifnnspn` | takes | indexes | none (indexes a 10,000 B value into 8192) | 16375 |
| Gecko 159 | `llynapy` | takes | never | maxSize / 2 | 16000 |
| WebKit iOS 27 | `ifynsny` | caps* | never | 3/4 maxSize | 16374 |
| Node 22 (nghttp2) | `ifynsny` | caps | never | 3/4 maxSize | 16384 |
| curl_cffi chrome154 | `ifynspy` | caps | never | 3/4 maxSize | 16384 |
| httpx 0.28.1 | `ifyyany` | takes | never | none | honours advertisement |
| Go 1.24 net/http | `ilyysnn` | caps | indexes | not measured | honours advertisement |
| fhttp patched | `ilynspn` | never | indexes | maxSize | not measured |

Other measured facts:

- **curl_cffi presets:** chrome154, firefox160, edge101 and safari270_ios all come out
  `ifynspy` (only position 6 varies); it is one nghttp2 encoder under every preset, so it
  cannot match Gecko or Chromium at positions 1, 2, 3, 5, 7 or table handling. The Safari
  profile matches WebKit only because nghttp2 happens to agree with WebKit there.
- **Budget axes separate mimics from real engines.** Two clients that reproduce the seven
  positions, cookie threshold and DATA cap for all three engines still fail on the index
  bound (Gecko half, WebKit three quarters, Chrome none) and on the header-block split
  (16389 bytes, five over the 16384 limit, because fhttp budgets the block at MAX_FRAME_SIZE
  then prepends the 5-byte priority field). Both mimics were built on patched fhttp.
- **Header block split:** Chromium stops at 16374; Gecko, WebKit, curl_cffi and nghttp2 fill
  to 16384. Chromium reserves the opposite way for HEADERS vs DATA (16374 vs 16375) against
  WebKit (16384 vs 16374); the reason is not known.
- **Cookie threshold:** Gecko, WebKit, Python h2 and nghttp2 mark a cookie crumb under 20
  bytes Never Indexed; Chromium, Go and fhttp index every crumb. Gecko's source reads
  `cookie.Length() < 20`; Python's `h2` credits Firefox and nghttp2 in a docstring.
- **Never Indexed scope:** Gecko and nghttp2 protect `authorization` only (curl_cffi indexes
  `proxy-authorization`); Python h2/httpx also protects `proxy-authorization`; Chromium
  indexes authorization and reuses the dynamic entry. All four index cookies normally.
- **Table size 0:** Chromium keeps emitting incremental indexing into an empty table; Gecko
  and nghttp2 stop indexing from request 2.
- **Eviction on an oversized insert:** Chromium evicts while encoding the same block and
  never fully empties; a mimic (and httpx) encodes the block warm then empties afterwards.
- **Open/uncertain:** whether WebKit takes a 65536 table (caps at 4096 against 8192 is
  consistent with capping, not proven at 65536); WebKit's `proxy-authorization` handling;
  how engines evict under pressure; non-minimal integer encoding. The author asks readers not
  to take the findings as a standard without checking them.

**The reference server:** `https://github.com/REGeneral/hpack-server` (Go, by REGeneral, with
Hendrvxx's fingerprint design; SPEC version `h2e1`). It is a minimal HTTPS/2 server that logs
the raw header block before decoding, replays captures offline (`testdata/` holds 13 client
captures including Chromium, Gecko, WebKit, curl_cffi, fhttp, Go, httpx, Node), and prints
`fp`, `budgets`, and `<ENGINE> VECTOR, NOT <ENGINE> -- <reason>` when a client reproduces the
vector but fails a budget axis. Flags control the offer: `bigframes`, `bigtable`,
`smalltable`, `zerotable`, `sizedance`, `nopri`. The repo has **no license file**, so it is
cited here and not vendored.

## Related finding: header order, SETTINGS and UA are all tested

Post 1 ("The Fingerprint You Didn't Choose") lists what Chrome sends before headers:
SETTINGS `1:65536; 2:0; 4:6291456; 6:262144` (no MAX_CONCURRENT_STREAMS, no MAX_FRAME_SIZE),
WINDOW_UPDATE stream 0 increment 15663105 (total 15 MiB), no PRIORITY frames, priority as
`priority: u=0, i`, and pseudo-header order `m,a,s,p`. A client that copies only a Chrome
User-Agent or only a TLS preset still fails. tls-client with bogdanfinn/fhttp matched
peetprint, JA4 and the Akamai hash and still got 403 until `:path` was fixed at the HPACK
layer. This is why "which UA/header library" matters less than whether every layer agrees.

## User-Agent and header-generation context from Discord

| Date | Who / channel | Point |
|---|---|---|
| 30 Nov 2026 | mdmintz, `#general` | SeleniumBase launches headless Chrome, reads the real user-agent, strips `Headless`, relaunches with it. Browser "stealth" that fixes UA also fixes User-Agent Client Hints and fingerprints; copying a UA by hand is not enough. |
| 28 Dec 2025 | Luma, `#stealth-issues` | Recommended `curl_cffi.requests.Session()` with full browser headers for a TLS-fingerprint block. |
| 2023–2026 | Qvaza, Mozilla, Dom, `#general` | Repeated recommendation: use a TLS client (`bogdanfinn/tls-client` for Go/Python, `curl_cffi` for Python, or Node/Go TLS clients) before reaching for a browser. |
| 3 Mar 2025, 10 Apr 2024 | vinn1337, Repoocs, `#general` | Camoufox uses **BrowserForge** (`daijro/browserforge`) for header and fingerprint generation. |
| 19 Nov 2026 | roach, `#non-js-scraping` (`1572788167856361597`) | Announced **mimicry** (`roachadam/mimicry`): browser-grade HTTP for Go/Python/Node. Builds the request from the browser profile: TLS hello, header order, `sec-fetch-*`, Origin, Referer, cookies, redirects, HTTP/2 and HTTP/3, 21 profiles from real captures, call by request kind (page load, fetch, XHR, image), HTTP/3/QUIC and WebSockets, 49% more req/s than tls-client over HTTP/2. Follow-up post 10 Nov (`1569507793495658600`, `#general`) links the repo. |
| 14 Jul 2026 | JWriter20, DrSelenium, Akintouch, `#proxy-related` | Fortress (`tiliondev/fortress`, recompiled Chromium), **httpcloak** (`sardanioss/httpcloak`, Go HTTP client with browser TLS/HTTP2, C# bindings), CloakBrowser mentioned; Akintouch warns that most "stealth browser" repos are reskins and that an HTTP/1.1-downshifting proxy breaks the H2 fingerprint before headers matter. |
| 25 Oct 2026 | JWriter20, `#beginner-questions` | "Before you use a browser, try tools like httpcloak … request-based scraping first." |
| 13 Nov 2026 | JWriter20, `#general` | "I like httpcloak." |
| 15 Aug 2023 | peet, Deleted User, `#programming` | `peetprint` (tls.peet.ws) comparison for custom tls-client profiles; peetprint covers TLS only, not HPACK. |
| 29 Jan 2022 | Akintouch, `#non-js-scraping` | HPACK decompression CPU cost at scale (older context; libraries with no C bindings waste CPU/memory). |

## Libraries: vendor / adapt decisions

| Library | Language | License / size | Decision |
|---|---|---|---|
| `daijro/browserforge` | Python (+ TypeScript) | MIT, 1.2 MB, v2.1.0, commit `e94928b` | **Vendored** at `vendors/browserforge`. Reference for client hints (`sec-ch-ua*`), header generation and fingerprint templates; Blood counterparts are `src/http/browser.blood` and `src/fingerprint`. |
| `REGeneral/hpack-server` | Go | No license file, 111 KB | **Not vendored**, reference only. Its spec (`docs/SPEC.md`) and measurements are adapted into `src/h2/hpack.blood` and `src/h2/types.blood`; run it externally to test TrafficKit output. |
| `roachadam/mimicry` | Go/Python/Node | MIT, 280 MB | Not vendored (too large; no Blood counterpart yet). Design reference for request kinds and per-profile header sets. |
| `bogdanfinn/tls-client` | Go | Large (~1.2 GB repo size) | Not vendored. Its fhttp HPACK bug is the reason the h2e1 work exists; TLS presets are already mirrored in `src/tls`. |
| `sardanioss/httpcloak` | Go (+ bindings) | 59 MB | Not vendored. Referenced for request-first scraping and wire modification; no Blood port now. |
| `tiliondev/fortress` | Python + Chromium patches | 61 MB | Not vendored. Stealth browser, not a header/HPACK library. |
| `lexiforest/curl_cffi` | Python + C | Already vendored (`vendors/curl_cffi`, commit `2526739`) | Kept. Its nghttp2 encoder policy is mirrored as `nghttp2()` in `src/h2/hpack.blood` (`h2e1_ifynspy_c`), showing why a curl_cffi preset cannot pass as Chromium or Firefox at the HPACK layer. |

## What was adapted into Blood

- `src/h2/hpack_tables.blood`: RFC 7541 Appendix A static table and Appendix B Huffman table.
- `src/h2/hpack.blood`: `chromium()`, `gecko()`, `webkit()`, `nghttp2()` policies with the
  seven-axis vector, table response, cookie threshold, indexing bound, DATA frame cap and
  header block cap; `encode_block` follows the policy (exact match handling for `:path /`,
  first/last duplicate name index, `:method` dynamic index walk, never-indexed authorization
  and short cookies, Huffman tie rule, size update on an 8192 offer, dynamic table eviction).
- `src/http/browser.blood`: per-engine pseudo-header order and `http2_headers_hex` /
  `hpack_fingerprint` on `BrowserRequest`.
- Not yet adapted: frame-level header-block splitting caps, DATA frame caps, HPACK decoding,
  QPACK/HTTP/3, cookie crumb splitting, `proxy-authorization` scope. See the work log.

## Sources

- `https://hendrvx.bearblog.dev/the-fingerprint-you-didnt-choose/`
  (Wayback `20261222012544`, text in `DOCS/research/SOURCE_fingerprint-you-didnt-choose.txt`)
- `https://hendrvx.bearblog.dev/fingerprinting-the-encoder/`
  (Wayback `20261223055732`, text in `DOCS/research/SOURCE_fingerprinting-the-encoder.txt`)
- `https://hendrvx.bearblog.dev/fingerprinting-the-encoder-part-ii/`
  (Wayback `20261228052908`, text in
  `DOCS/research/SOURCE_fingerprinting-the-encoder-part-ii.txt`)
- `https://github.com/kernel/fhttp/pull/16` (HPACK indexing policy, `IndexingPolicy`,
  `MaxDataFrameSize = 16375`; created 7 Dec 2026)
- `https://github.com/REGeneral/hpack-server` (README, `docs/SPEC.md`, `testdata/`)
- Discord: Scraping Enthusiasts `#non-js-scraping`, `#general`, `#stealth-issues`,
  `#beginner-questions` (message ids above)
