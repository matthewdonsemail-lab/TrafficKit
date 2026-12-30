# Captures

Saved server logs, replayable without running anything:

```sh
../hpack-server -replay testdata/chromium-159.log   # score it
../hpack-server -dump   testdata/chromium-159.log   # per-field representations
```

| capture | client | replays to |
| --- | --- | --- |
| `chromium-159.log` | Chrome 159, headless, via `clients/probe.cjs` | `h2e1_ifnnspn_t` tier 3, `ix=none` |
| `gecko-142.log` | Firefox 142, headless | `h2e1_llynapy_t` tier 3, `ix=0.50..0.50` |
| `gecko-159.log` | Firefox 159, headless | identical to 142 on every axis |
| `webkit-ios27.log` | Safari 27.2 on iOS, physical device | `h2e1_ifynsny_c` tier 3, `ix=0.75..0.75` |
| `nghttp2-node.log` | Node 22 `http2` (nghttp2) | `h2e1_ifynsny_c` tier 3, `ix=0.75..0.75` |
| `curl-cffi.log` | curl_cffi 0.17.1, `chrome154` profile | `h2e1_ifynspy_c` tier 3, `ix=0.75..0.75` |
| `go-nethttp.log` | Go 1.26 `net/http` | `h2e1_ilyysnn_c` tier 3 |
| `httpx.log` | httpx 0.28.1 (`h2` / `hpack`) | `h2e1_ifyyany_t` tier 3, `ix=none` |
| `client1.log` | a client that exposes representation as an option | `h2e1_llynapy_t` tier 3, **caught by the bound** |
| `client2.log` | a second such client, three profiles | `ifnnspn_t` / `ifyyspn_t` / `ifyysnn_t`, tier 3 |
| `fhttp.log` | fhttp v0.6.8, raw, no tls-client config | `h2e1_ilyysnn_n` tier 3 |
| `fhttp-patched-chrome157.log` | the same fhttp under tls-client's `chrome_157`, `:path` patched | `h2e1_ilynspn_n` tier 3, `ix=1.00..1.00` |

The user-agent in `webkit-ios27.log` reads `CPU iPhone OS 18_7` alongside
`Version/27.2`. Apple freezes the OS token; the `Version/` value is the real
Safari. Do not read the capture as iOS 18.

`fhttp.log` and `go-nethttp.log` are a second collision: `ilyysnn` on both, all
seven positions, because fhttp is a net/http fork and its vendored hpack is
Go's. Only the table-size response separates them -- Go caps at its own 4096
(`_c`), fhttp never emits a size update at all (`_n`). `fhttp.log` also shows
`:path` taken at `incr idx=5`, the last-wins static lookup, still present in
v0.6.8. `fhttp-patched-chrome157.log` is the tls-client configuration
instead, which sets the PRIORITY flag and carries the `:path` patch, so it
scores `ilynspn_n` and is identified uniquely. Its bound is `ix=1.00..1.00`,
the whole table: it indexes whatever fits and declines whatever doesn't, which
is `f.Size() <= dynTab.maxSize` in Go's encoder and no policy above it.

`nghttp2-node.log` and `webkit-ios27.log` both report **WebKit**. That is the
collision, not a bug: the two agree on all seven positions and on every budget
except DATA frame size, which is the one axis `-replay` does not score.

## The two clients are deliberately unnamed

Both reproduce browser HPACK policy on purpose, and neither gets it exact. They
are not named here because the point is for you to test clients yourself rather
than be handed a list, run the server against whatever you use and see. Neither
capture contains anything identifying the tool: the only header values are the
probe's own and the browser user-agent each profile claims.

`client1.log` is the one worth replaying first. It matches Gecko on all seven
positions, the cookie threshold in both directions, and the DATA cap, and the
indexing bound still catches it:

```
h2e1_llynapy_t  (tier 3)  Gecko VECTOR, NOT Gecko -- indexed 10037, over the 0.50 bound of 4096
```

## What replay reconstructs

`-replay` rebuilds the vector, the table response, the indexing bound and `hs`,
the header-block split, from a capture's `REQ ... hpack=` and `SPLIT-HEAD` lines.

It does not score DATA frame size. It reads the `DATA` lines only to work out
whether a `MAX_FRAME_SIZE` above the default was advertised, so that a legitimate
large frame is not reported as over-limit. The modal frame length is in the raw
log for you to read, and the table below gives it per capture.

## DATA frame size

The served page and every probe client end with a 400 KB upload, placed last on
purpose. Modal frame length, which is what the DATA axis reads:

| capture | modal DATA | |
| --- | --- | --- |
| `chromium-159.log` | **16375** | its own cap, below the 16384 default |
| `gecko-142.log` | **16000** | its own cap, a round decimal |
| `webkit-ios27.log` | **16374** | its own cap, one byte under Chromium's |
| `client1.log` | 16000 | reproduces Gecko's cap correctly |
| `client2.log` | 16375 / 16384 / 16384 | only the first profile is right |
| `nghttp2-node.log` | 16384 | sits on the default |
| `curl-cffi.log` | 16384 | sits on the default |
| `gecko-159.log` | **16000** | same cap as 142 |
| `httpx.log`, `go-nethttp.log`, `fhttp.log` | 16384 | at a 16384 advertisement, so uninformative |
| `fhttp-patched-chrome157.log` | 16384 | same, uninformative at that offer |

Gecko ramps its frame size up as the connection window opens, so read the mode
rather than the first frame. Every capture here carries DATA.

### The axis depends on connection warmth

A client only honours our `MAX_FRAME_SIZE` once our `SETTINGS` have been
processed, so an upload issued as the **first** request on a connection reads as
the 16384 default whatever the client would otherwise do. Captures under
`bigframes`, which advertises `MAX_FRAME_SIZE = 1048576`:

| capture | modal DATA | |
| --- | --- | --- |
| `go-nethttp-bigframes.log` | **400000, one frame** | warm: honours the advertisement |
| `httpx-bigframes.log` | **400000, one frame** | warm: honours it too |
| `httpx-cold-upload.log` | 16384, then **334465** | cold: starts on the default and switches mid-body as the SETTINGS land |
| `nghttp2-node-bigframes.log` | 16384 | warm, and still sits on the default |

The middle two are the same client. That is why the upload runs last in the page
and in every probe client, and why `--cold` exists on `py-probe.py` to reproduce
the other case.

So the axis reads three classes, and only the first is warmth-independent:

- **fixed cap**: 16375, 16374, 16000. Its own policy, whatever we advertise.
- **sits on the default**: nghttp2, confirmed against a 1 MB offer.
- **honours the advertisement**: Go and httpx, *warm only*. Cold, both of these
  read as the default and are indistinguishable from nghttp2.

The Node/WebKit resolution rests on fixed caps, so it is unaffected.

> The server responds before draining the request body, so an upload is often cut
> short. That does not affect the modal frame size, which is all this axis reads.

## Not reproducible here

- **WebKit's 3/4 bound in source**, and it never will be. The ratio is pinned on
  the wire from both sides and matches nghttp2's `* 3 / 4` exactly, but the stack
  is CFNetwork, not WebKit, and CFNetwork is closed. `baselines.go` marks it
  `wire` permanently rather than pending.
- **client1's other two profiles**: only the Gecko profile was captured.
