# vendors

Reference copies of outside libraries. They are cloned here so the Blood code can follow their
logic; nothing in this folder is executed by TrafficKit.

| Folder | Source | Commit | License | Used for |
|---|---|---|---|---|
| `curl_cffi` | https://github.com/lexiforest/curl_cffi (shallow clone) | `2526739` | MIT | Browser targets, TLS/HTTP2 impersonation profiles, header order, the list of `impersonate` names mirrored in `src/tls/tls.blood` and `src/fingerprint/catalog.blood`; its nghttp2 HPACK policy is mirrored as `nghttp2()` in `src/h2/hpack.blood`. |
| `browserforge` | https://github.com/daijro/browserforge (shallow clone, v2.1.0) | `e94928b` | MIT | Browser header and client-hint generation (`sec-ch-ua*`, header sets), fingerprint templates; mirrored in `src/http/browser.blood` and `src/fingerprint`. |
| `python-hpack` | https://github.com/python-hyper/hpack (shallow clone) | `5ecef77` | MIT | Pure-Python HPACK encoder/decoder and test vectors; reference for `src/h2/hpack.blood`, the `:path` representation rules and the h2e1 axes (issue 1). |
| `hpack-server` | https://github.com/REGeneral/hpack-server (shallow clone) | `4f07e5b` | no licence file | Minimal HTTPS/2 server that logs raw HPACK blocks and prints the h2e1 policy fingerprint, budgets and mimic warnings; `docs/SPEC.md` and `testdata/` are the source for `src/h2/hpack.blood`, `HpackPath.model` and issue 1. Reference only; repo has no licence file. |
| `hrequests` | https://github.com/daijro/hrequests (shallow clone) | `6785eac` | MIT | Session, cookie jar and proxy handling reference for issue 3 (`TLSSession`, `RequestsCookieJar`, proxy mixin). |
| `azuretls-client` | https://github.com/Noooste/azuretls-client (shallow clone) | `756acc9` | MIT | Ordered headers, pseudo-header defaults, cookie jar (`cookiejar.New`), proxy/session setup reference for issues 2 and 3. |
| `mimicry` | https://github.com/roachadam/mimicry (shallow clone) | `6726b4f` | MIT | Browser-grade HTTP client reference: per-request-kind headers, cookies, client hints, saved sessions, proxies; docs under `docs/concepts/` inform issues 2 and 3. Large clone (captures and profiles). |
| `httpcloak` | https://github.com/sardanioss/httpcloak (shallow clone) | `2e5a3b0` | MIT | Go HTTP client with browser TLS/HTTP2 fingerprints and bindings; reference for the request-first client path in issue 2. |
| `fortress` | https://github.com/tiliondev/fortress (shallow clone) | `026da4d` | custom (GitHub reports NOASSERTION) | Recompiled Chromium stealth engine; reference for the browser path and TLS/H2 coherence in issue 2. |
| `tls-client` | https://github.com/bogdanfinn/tls-client (shallow clone) | `00ae769` | BSD-3-Clause | JA3 presets and browser profiles on fhttp; its fhttp base carries the `:path` HPACK mismatch (index 5, incremental indexing) that h2e1 detects and issue 1 covers. |
| `myuri` | https://github.com/JWriter20/Myuri (shallow clone) | `59d3fc9` | LGPL-3.0 | Seeded human-like browser behaviour: cursor paths, clicks, wheel/scroll models, typing rhythm and per-seed profile. Ported to `src/behaviour/` and attached to each planned visit in `visits.behaviour` (issue 5). The recorded mouse-trajectory data comes from the separate `cursory` package and is not vendored. |
| `blood-js` | https://github.com/adonm/blood-js (shallow clone) | `078102f` | Apache-2.0 | Pure-Blood ES2025 JavaScript engine (`pkg/web_js`): bytecode compiler, NaN-boxed register VM, GC, and a `HostBridge` boundary for host functions. Vendored so TrafficKit can execute page scripts (GTM/GA) during the dwell window. Wired through `src/script/runner.blood` and the `web_js` dep in `package.blood`. |

New clones are shallow (`git clone --depth 1`). Licence files stay with each clone.
`hpack-server` has no licence file; it is kept as a read-only reference at the project owner's
request and is not redistributed as executable code. See `docs/libraries/NON_BLOOD_LIBRARIES.md`
for which Blood module mirrors each reference and which parts remain open.
