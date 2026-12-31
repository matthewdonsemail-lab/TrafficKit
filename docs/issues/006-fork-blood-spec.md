# Spec: build the TrafficKit hooks in our own fork of Blood

Status: draft, to be posted as a comment on anomalyco/blood#12843.

## Goal

TrafficKit needs three hooks in Blood that are not public today: a custom TLS 1.3 ClientHello, a caller-supplied HPACK request block sent over an established HTTP/2 stream, and a CONNECT proxy tunnel that does not downgrade HTTP/2. Upstream (anomalyco/blood) has these requests open but unmerged. Rather than wait, we fork Blood, implement the hooks in the fork, and build TrafficKit against the fork. This spec says how.

## 1. Fork and workspace

1. Fork `anomalyco/blood` to `matthewdonsemail-lab/blood` on GitHub.
2. Clone the fork next to TrafficKit, e.g. `~/REPOS/blood`.
3. Track upstream as `upstream` remote; keep `origin` as our fork.
4. Pin TrafficKit to a fork commit hash in `package.lock` and in `README.md` (Blood 0.0.26 base + our patch set).
5. Never edit TrafficKit to depend on undocumented fork internals; only the public hooks below.

## 2. Hook A: HTTP/2 client over an established stream

Files in the fork: `pkg/http/h2/socket.blood`, `pkg/http/h2/h2.blood`, `pkg/http/h2/fields.blood`, `pkg/http/h2/send.blood`.

Changes (already drafted in issue #12843 comment 2):

- Add `H2Setting { key: u16, value: u32 }`.
- Add `H2Config.settings: [H2Setting; 8]` and `settings_len: u64`.
- When `settings_len > 0`, send those entries in order; otherwise keep the built-in template.
- `SETTINGS_HEADER_TABLE_SIZE` (key 1) raises the decoder cap `Hpack.limit` to the largest listed value.
- Add `H2Message.raw_header_block: Vec<u8>`.
- When non-empty, `h2_enqueue` frames those bytes as HEADERS + CONTINUATION split at `H2_FRAME_CAP` instead of calling `hpack_encode`; skip encoder bookkeeping.
- Add `H2Socket.over_tls(stream: tls.io.Stream, poll, authority, config)` and `H2Socket.over_fd(fd, poll, authority, config)`.

Acceptance in the fork:

- Unit tests pass for both constructors.
- A loopback test sends a caller-supplied header block byte-for-byte.
- Existing h2 tests still pass.

## 3. Hook B: templated ClientHello

Files in the fork: `pkg/tls/types.blood`, `pkg/tls/handshake.blood`, `pkg/tls/handshake/wire.blood`.

Changes:

- Add `HelloTemplate { message: Vec<u8>, key_share_at: u64 }`.
- Add `TlsHandshake.client_templated(cfg, hello, seed, now)`.
- The fork splices its own X25519 public key for `seed` at `key_share_at`, uses the result as the transcript, and otherwise runs the normal key schedule, certificate checks and Finished.
- `message` must be a full ClientHello (type 0x01, matching uint24 length, 32-byte legacy_session_id at byte 38).
- Refuse HelloRetryRequest when a template is used.

Acceptance in the fork:

- Loopback handshake with a test CA succeeds.
- Wrong hostname and wrong CA are rejected.
- A captured ClientHello equals the template bytes after the key-share splice.

## 4. Hook C: CONNECT proxy tunnel

This is the part not yet drafted. Two options; pick option 1 first.

Option 1 (preferred, smallest): keep proxy handling in TrafficKit, use Hook A.

- TrafficKit dials the proxy with `std.sys.Net`.
- TrafficKit sends `CONNECT host:443 HTTP/1.1` with `Host` and `Proxy-Authorization`.
- On a 2xx response, TrafficKit hands the raw fd to `H2Socket.over_fd` (or the TLS stream to `over_tls`) and runs TLS 1.3 + HTTP/2 unchanged.
- No proxy code in the fork. This matches issue #495's scope and keeps the fork small.

Option 2 (if option 1 fails): add proxy support to `pkg/http` in the fork.

- Add `http.Client` proxy fields and a CONNECT path that keeps ALPN `h2` inside the tunnel.
- Larger change; do only if option 1 cannot carry credentials or sticky sessions.

Acceptance:

- Loopback CONNECT proxy tunnels to a loopback TLS/H2 server.
- ClientHello and HTTP/2 frames arrive unchanged through the tunnel.
- Proxy 407 fails cleanly and does not leak credentials.

## 5. TrafficKit changes once the hooks land

Files in TrafficKit: `src/transport/` (new), `src/tls/tls.blood`, `src/h2/`, `src/http/browser.blood`, `src/store/`, `schema.yaml`, `src/app/main.blood`.

Steps:

1. Add `src/transport/tcp.blood` and `src/transport/proxy.blood` (CONNECT, option 1).
2. Add `src/transport/tls13/` reusing the fork's `pkg/tls` (or vendoring the client slice at the pinned commit).
3. Add `src/transport/h2_client.blood` using `H2Socket.over_tls` + `raw_header_block` + profile SETTINGS.
4. Add `src/h2/hpack_decode.blood` for responses.
5. Wire `do_crawl` to the new transport; store `http_version`, `transport`, `proxy_label`, `ip_geo` on visits.
6. Add exit-geo check, sticky proxy, dwell/scroll timing, 403/429 backoff (issue #3).

## 6. Verification plan

Fork side:

- `blood check` and `blood test` pass on the fork.
- New tests for `over_tls`, `over_fd`, `raw_header_block`, `client_templated`.

TrafficKit side:

- Loopback probe compares ClientHello and first-flight HPACK bytes to the model.
- hpack-server replay matches the claimed engine vector with no `0x45` path byte.
- Live run on the Vietnam plan: 200 over h2, transport recorded, no fake results.
- Comment evidence on issues #1, #2, #3 and close when all boxes checked.

## 7. Risks and limits

- Fork drift: rebase on upstream monthly; keep our changes in small, isolated commits.
- `pkg/tls` is pre-alpha and unaudited; keep strict certificate checks, no bypass flag.
- No JavaScript engine: scroll is timing only, documented as a limit.
- Blood 0.0.26 base; upgrade to newer Blood only after the fork hooks are ported.
- Do not fake transport results; store the actual negotiated protocol.

## 8. Open inputs

- Owner permission for live traffic to example.com.
- A Vietnam proxy URL or file for the sticky-proxy live check.
- Go toolchain for the hpack-server probe, or use the Blood probe.

## 9. Related upstream issues

- #12843 (this issue): custom ClientHello, policy HPACK, CONNECT tunnel.
- #12822: forward-proxy HTTP/TLS APIs (we need ask 1 only).
- #495: HTTP/SOCKS5 proxy support (we implement CONNECT in TrafficKit via option 1).
- #10767: TrustStore.system() placement (relevant to capability-clean callers).
- #1625: configurable SETTINGS/HPACK (overlaps hook A).
- #1502: configurable ClientHello (overlaps hook B).
- #1843: HTTP/2 CONNECT and extended CONNECT (overlaps hook C).
- #8025: swappable TLS/transport seam.

## 10. Next step

Fork Blood, apply Hook A and Hook B from the drafted diff, then write the TrafficKit transport layer against the fork. Post this spec as a comment on #12843 so upstream sees the plan.