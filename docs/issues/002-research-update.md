## GitHub research and vendor update

Checked the clients named in the Discord and h2e1 threads with the GitHub API and cloned
them under `vendors/`:

- `sardanioss/httpcloak` — MIT, 59 MB repo, vendored at `vendors/httpcloak` (`2e5a3b0`):
  Go client with browser TLS/HTTP2 fingerprint and bindings.
- `roachadam/mimicry` — MIT, vendored at `vendors/mimicry` (`6726b4f`): docs under
  `docs/concepts/` describe request-kind headers, cookies, client hints, saved sessions,
  proxies and HTTP/2/H3.
- `bogdanfinn/tls-client` — BSD-3-Clause, vendored at `vendors/tls-client` (`00ae769`).
- `Noooste/azuretls-client` — MIT, vendored at `vendors/azuretls-client` (`756acc9`):
  ordered headers, pseudo-header defaults, cookie jar, proxy/session setup.
- `tiliondev/fortress` — custom licence (Fortress Source Available License 1.1), vendored
  at `vendors/fortress` (`026da4d`).
- `refraction-networking/utls` — BSD-3-Clause, checked; not cloned (ClientHello reference
  for `src/tls`).

## Blood conversion in this pass

- `src/http/browser.blood`:
  - `h2_forbidden` drops `connection`, `keep-alive`, `proxy-connection`,
    `transfer-encoding`, `upgrade` and `host` from HTTP/2 header lists in both
    `h2_headers` and `h2_headers_for` (RFC 9113 8.2.2; the Blood builder used to copy
    `connection` into the H2 list).
  - `accept_encoding_for(fp)` matches the browser version: zstd only from Chromium/Edge 123,
    Gecko 126 and WebKit 17.4; older profiles such as the Edge 101 template get
    `gzip, deflate, br`. The old code sent zstd to every profile.
  - `browser_headers_follow` sends `sec-fetch-site: same-origin` for the next page inside
    one visit.
  - New Blood test covers the filter and version thresholds; `blood test` reports 35
    passed.
- Still open: a Blood socket transport that sends the policy TLS ClientHello, HTTP/2
  preface/SETTINGS and the encoded HPACK block, plus a CONNECT-tunnel proxy; header-block
  splitting (`header_block_cap`) is also not implemented yet.
