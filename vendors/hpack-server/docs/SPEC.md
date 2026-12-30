# h2e - HPACK policy fingerprint

Version `h2e1`.

> **The vector is not the whole fingerprint. Read [Budget set](#budget-set).**
>
> The seven positions identify an engine family. They do not, on their own,
> separate a real engine from a client built to reproduce one. Measured against
> such a client, all seven positions matched, for three different engines, as
> did the table-size response, the cookie threshold and the DATA frame cap. The
> two axes that caught it were the indexing size bound and the header-block split.
> They  are in the budget component, not in the vector. A fingerprint quoted without
> its budget component is incomplete.

This document is the current definition and is revised as measurements land. The blog posts are dated narrative and will drift out of step with it.

```
h2e1_ifnnspn_t
 |     |      |-- table size response: t takes / c caps / n never signals
 |     |--------- policy vector
 |--------------- version tag
```

## Why this layer is invisible

> DevTools does not show you your real request that was sent to the server. It
> shows you a normalised reconstruction of it for human readability. Request
> headers are sorted alphabetically, the names are re-capitalised in violation
> of the protocol version, and the pseudo-header order is alphabetically sorted
> too.

> Which representation the client picks for each field, and whether it uses the
> dynamic table at all, is a property of the encoder, not of your headers. Two
> clients can send an identical header list and produce completely different
> bytes. DevTools shows you the decoded list, so it hides this entirely.

An interception proxy is no better:

> The proxy completes a real TLS handshake with the server, dynamically
> generates a domain certificate signed by its own local CA, and handshakes with
> the client. Plaintext HTTP frames are read or altered in between and sent
> onward over a fresh upstream connection, meaning the origin server sees the
> proxy's TLS and HTTP/2 frame fingerprints, not the original client's.

And none of the published hashes carry it:

> - Akamai format = `SETTINGS | WINDOW_UPDATE | PRIORITY | pseudo-header order`. Says nothing about representation.
> - JA4 = TLS only.
> - peetprint = `tls_versions | protos | groups | sig_algs | key_mode | comp_algs | suites | extension`. Nothing about representation either.

> To catch it you need to be the thing that is doing the HPACK decode and record
> what you saw.

That is what this server is.

## Principle

> I'm not going to hash the bytes, I'm going to hash the policy you inferred
> from them. The byte changes when the path changes, the policy does not.

> Unknown positions stay as `-` because guessing a position you don't have is
> exactly what JA3 did.

## Policy vector

|     | Axis                               | Values                                                   |
| --- | ---------------------------------- | -------------------------------------------------------- |
| 1   | Exact name+value match -> Indexed? | `i` indexed / `l` literal                                |
| 2   | Name only fallback with duplicates | `f` first / `l` last                                     |
| 3   | Incrementally index `:method`?     | `y` / `n`                                                |
| 4   | Incrementally index `:path`?       | `y` / `n`                                                |
| 5   | Huffman tie break                  | `s` strictly shorter / `e` equal or shorter / `a` always |
| 6   | PRIORITY flag on HEADERS           | `p` / `n`                                                |
| 7   | Never indexed for `authorization`? | `y` / `n`                                                |

```
Chromium: ifnnspn
Gecko: llynapy
WebKit: ifynsny
fhttp (patched): ilynspn
```

### Position 4

> Position 4 doesn't change across any of the browsers and fhttp, but it's still
> a good add because if a client did index `:path` it'd instantly be anomalous.

Part II confirmed this:

> httpx indexes it outright at `incr idx=4`, and Go's `net/http` does too at
> `incr idx=5` which is what unpatched fhttp was doing the whole time. So a
> position with no observed variance did earn its place.

### Position 5

> A tie sent raw proves strictly shorter, since the other two policies would have
> both compressed it. A tie sent compressed could either be equal or shorter, or
> always.

An implementation must therefore treat a tie derived `e` as compatible with `a`
until a value whose Huffman form is longer resolves it. `{}{}{}{}{}{}` is the
reference probe: twelve bytes raw, twenty four Huffman coded.

### Position 6

> Position 6 is the odd one out for a different reason. The other five are
> genuinely encoder decisions, you can find the lines in QUICHE that make
> Chromium's, but there's no priority logic in an HPACK encoder at all. The
> PRIORITY flag is the session layer decision to attach a priority field to the
> frame carrying the encoder's output. It's in the vector because it costs
> nothing and still provides a useful point of discrimination.

### What is deliberately excluded

> Pseudo-header order is the main thing I've deliberately left out. Chromium
> sends `m,a,s,p`, Gecko sends `m,p,a,s` and WebKit sends `m,s,a,p`, so it
> separates all three cleanly and it's sitting in the same captures I already
> had. But it isn't an encoder decision, it's the order the fields were handed to
> HPACK in the first place, so it's out of scope here for the same reason
> position 6 needed flagging. It's also already covered by the Akamai
> fingerprint if you want it.

> The dynamic index walk doesn't get a position of its own because it doesn't
> need one. It's a consequence of position 3.

> I tested one other thing that didn't make it either, whether an encoder reuses
> a dynamic entry when the same method comes around again or inserts a duplicate.
> Every client that indexes `:method` at all reuses, so there's nothing there to
> separate them with.

## Table-size response

> Ironically, this ended with a component that moves when I change my own server
> config. Chrome is `_8192` against a server advertising 8192 and `_65536`
> against one advertising 65536, and nothing about Chrome changed.

> The fix is the same one the rest of the vector already uses. Instead of
> recording the number, record what the client did with the offer. There are
> only three answers to that.

| client                 | @8192 | @65536    |                         |
| ---------------------- | ----- | --------- | ----------------------- |
| Chromium, Gecko, httpx | 8192  | 65536 | takes the offer         |
| nghttp2, curl_cffi, Go | 4096  | 4096  | caps at its own default |
| fhttp                  | none  | none      | never signals           |


Encoded as `t` takes the offer, `c` caps at its own default, `n` never signals,
`-` not observed. `c` is decisive, the client's update came in below what was
offered. `t` is only decisive if you offered above 4096, since a client capping
at 4096 against a 4096 offer cannot be told from one taking it.

The server emits the policy in the fingerprint and the raw pair on the budgets
line as `tbl=<client>/<offered>`, so nothing is lost:

```
h2e1_llynapy_t   ix=0.50..0.50 tbl=8192/8192  hs=16384    offered 8192
h2e1_llynapy_t   ix=>0.14      tbl=65536/65536 hs=16384   offered 65536
```

## Budget set

Four numeric axes, reported alongside the vector rather than inside it. Two of
them, the indexing size bound and the header block split, are **required**,
not optional. A fingerprint quoted without its budget component is incomplete,
and will match a client built to reproduce the vector. The server derives both
and prints them on a `budgets` line:

```
CONN 1   fp h2e1_llynapy_8192  (tier 3)  Gecko
CONN 1   budgets ix=0.50..0.50 hs=16384
```

They earn that place because they are the only two axes that separate a client
built specifically to reproduce these policies. Measured against one such client,
the seven positions, the table response, the cookie threshold and the DATA frame
cap were all reproduced exactly, for three different engines. `ix` and `hs` were
not:

| | real Gecko | a client reproducing Gecko |
| --- | --- | --- |
| vector | `h2e1_llynapy_8192` | `h2e1_llynapy_8192` |
| `ix` | `0.50..0.50` | `none` |
| `hs` | `16384` | `16389`, over the limit by 5 |

They are both tier 3. Normal traffic never produces either, because you have to
make something deliberately fail to fit. `ix` needs a header value too large for
the table, `hs` needs a header block too large for one frame.

### `ix` indexing size bound

Entry size is `len(name) + len(value) + 32`. An `incr` on an ordinary header is a
lower bound on what the client will index; a `without` is an upper bound.
Pseudo-headers, `authorization` and `cookie` are excluded because each has a
policy of its own, so declining those says nothing about size. Reported as a
fraction of the client's own table maximum, so it reads the same whatever you
advertise. `0.50..0.50` is a bound pinned at half, `none` means the client
indexed an entry that cannot fit, `-` means not observed.

#### A free corroboration, not an axis

Where `ix` reports `none` the client attempts an insert that cannot fit, and
RFC 7541 4.4 then empties its table. The spec does not say when that happens
relative to encoding the rest of the same block, and implementations differ. You
are already sending an oversized header to measure `ix`, so the check costs
nothing. Send two ordinary requests, the oversized one, then two more, and count
dynamic references per request.

```
              real Chromium    a client reproducing it   httpx
establish     refs=7   i=8     refs=7   i=7              refs=4  i=1
warm          refs=15  i=0     refs=14  i=0              refs=4  i=1
oversized     refs=4   i=12    refs=14  i=1              refs=4  i=2
after         refs=11  i=4     refs=0   i=14             refs=0  i=5
after         refs=15  i=0     refs=14  i=0              refs=4  i=1
```

Absolute counts track each client's header set, so read the shape. Chromium
evicts while it is still encoding the oversized request, entries it would have
referenced are already gone by the time it reaches them, and it never fully
empties. The other two encode that block warm and empty afterwards.

The three clients split cleanly into two behaviours. Evict during encode versus
encode then empty, with Chromium alone on the first side. That is the same shape
as several other Chromium axes, which have no indexing bound and do not fill the
frame payload either.

**This is not a required component.** It is conditional on `ix=none`, since a
client that declines the insert never reaches the eviction, and the signal is
the shape of a curve rather than a value, so two implementers would not measure
it the same way. Treat it as corroboration of `ix`, not as an axis.

### `hs` header-block split

The payload of the first `HEADERS` frame of a block split across `CONTINUATION`.
RFC 9113 4.2 defines `MAX_FRAME_SIZE` as the **payload** size, so a payload
above what you advertised is a protocol violation rather than a choice, and the
server flags it `OVER-LIMIT`. A client that budgets the HPACK block at the limit
and then prepends the 5-byte priority field lands 5 bytes over.

> Entry size in HPACK is the name plus the value plus 32 bytes of overhead.

| client        | bound            | verified                                       |
| ------------- | ---------------- | ---------------------------------------------- |
| Chromium 159  | none             | indexes a 10,000 byte value into an 8192 table |
| Gecko 159     | <= maxSize / 2   | 4096 incr / 4097 without. Scales at 65536      |
| nghttp2       | <= 3/4 x maxSize | 3072/3073 at 4096. 1536/1537 at 2048           |
| WebKit iOS 27 | <= 3/4 x maxSize | 3072 incr / 3073 without                       |
| httpx         | none             | indexed a 10,037 byte entry                    |

> This is a better component than the table size number it replaces, because it
> doesn't move when I change my server. The client's answer is the same ratio
> whatever I advertise, which is what hashing the policy instead of the
> observation was supposed to mean in the first place.

| client              | modal DATA length     | class                           |
| ------------------- | --------------------- | ------------------------------- |
| Chromium 159        | 16375                 | fixed cap below the default     |
| WebKit iOS 27       | 16374                 | fixed cap below the default     |
| Gecko 159           | 16000 (round decimal) | fixed cap below the default     |
| Node / nghttp2      | 16384                 | sits on the default             |
| curl_cffi chrome154 | 16384                 | sits on the default             |
| Go `net/http`       | 400000, one frame     | honours what we advertise       |
| httpx               | 16384 -> 334465       | honours it, switches mid upload |

> Gecko, WebKit, nghttp2 and Python's `hpack` all refuse to index a cookie crumb
> below a length threshold, and the threshold is exactly twenty bytes. Chromium,
> Go and fhttp have no threshold at all and index every crumb regardless.

> With about 40 KB of poorly compressible headers and the default frame size,
> every client fills the payload to 16384 and splits there, except Chromium which
> stops at 16374.

> But the axis that was missing is a framing policy, not a representation
> policy. To separate those two, the fingerprint has to reach outside HPACK, and
> that is a constraint on calling it an "encoder" fingerprint.

### How to use them

Of the four, only DATA frame size separates a pair the vector does not; the
other three track engine identity the vector already carries. So they are not
treated as extra positions. The vector identifies an engine family, then the
budgets are checked against what that family should have, and a mismatch is the
signal. That is how the Node/WebKit collision actually resolved.

### Engine baselines

`baselines.go` holds what each engine does on the numeric axes, so the server can
check a vector match against them rather than leaving the operator to compare a
capture with a table by eye. A vector match that a budget contradicts is reported
as `<ENGINE> VECTOR, NOT <ENGINE> -- <what disagreed>`.

| engine | `ix` | `data` | `hs` | cookie |
| ------ | ---- | ------ | ---- | ------ |
| Chromium | none (wire) | 16375 (wire) | 16374 (wire) | all (wire) |
| Gecko | 0.50 (**source**) | 16000 (wire) | 16384 (wire) | <20 (**source**) |
| WebKit | 0.75 (wire) | 16374 (wire) | 16384 (wire) | <20 (wire) |
| nghttp2 | 0.75 (**source**) | 16384 (wire) | 16384 (wire) | <20 (**source**) |
| Go `net/http` | - | honours (wire) | - | all (wire) |
| httpx | none (wire) | honours (wire) | 16384 (wire) | <20 (wire) |

Each value carries how it was established, because the two kinds are not worth
the same. A wire measurement is one build on one day. A source line is the rule
itself and holds for every build compiled from it.

- **source**: read in the implementation's own code:
  - Gecko, `Http2Compression.cpp`, `Http2Compressor::ProcessHeader`:
    `if (noLocalIndex || (newSize > (mMaxBuffer / 2)) || (mMaxBuffer < 128))`
  - nghttp2, `nghttp2_hd.c`, `hd_deflate_decide_indexing`:
    `entry_room(...) > deflater->ctx.hd_table_bufsize_max * 3 / 4`
  - The cookie threshold is a literal in both, each with a comment saying what
    it is for. Gecko's reads `// cookies less than 20 bytes are not indexed`.
- **wire**: measured here and nowhere else.

> There is no grade above source. RFC 7541 6.2 leaves the indexing decision
> entirely to the encoder, so none of this is specified anywhere. That is also
> why the axes work: every one of them is behaviour the RFC leaves optional.

WebKit's 0.75 is **inferred from nghttp2 agreement, not read in WebKit's own
source**, and Chromium's "no bound" is measured only. Both are marked `wire`
accordingly.

#### Declines that are not size decisions

A `without` on a name the encoder refuses to index at *any* size says nothing
about a bound. nghttp2 carries such a list in the same conditional as the 3/4
ratio, `:path`, `age`, `content-length`, `etag`, `if-modified-since`,
`if-none-match`, `location`, `set-cookie`, and WebKit declines `content-length`
for that reason, at 47 bytes against a 4096 table. Those names are excluded from
the `ix` measurement, alongside the pseudo-headers, `authorization` and `cookie`,
which each have an axis of their own.

Where an unknown name policy still produces a decline below something already
indexed, `ix` reads `mixed` rather than a backwards ratio, and no mismatch is
claimed. An axis that was not probed cannot disagree, the same rule the vector
uses for an unobserved position.

> `-replay` reconstructs `hs` from a capture's `SPLIT-HEAD` lines. It infers the
> advertised `MAX_FRAME_SIZE` from the `DATA` lines, since a frame above 16384
> proves more than the default was offered, which keeps a legitimate large frame
> from being reported as over-limit.

## Access tiers

| Tier | Access                          | Differences you can fill | Vector         |
| ---- | ------------------------------- | ------------------------ | -------------- |
| 0    | one sub path request, passive   | 2, 4, 5, 6               | `-f-nsp-`      |
| 1    | + a root path request           | adds 1                   | `if-nsp-`      |
| 2    | + your own `SETTINGS`           | adds table size          | `if-nsp-_8192` |
| 3    | + page control, elicited method | adds 3, 7                | `ifnnspn_8192` |

> Tier 1 is the one that matters. Take a root request and any sub path request
> from the same client and check whether the pair is consistent with an engine's
> policy. Every real browsing session produces both within seconds so this is
> observable on normal traffic.

> Tier 2 needs you to own the server, which every origin does. Send something
> other than the 4096 default and see whether the client acknowledges it.

> Tier 3 needs page control. A script that fires a request with an unusual
> method like DELETE exposes how the client resolves the duplicate static name
> on `:method`, and on Gecko it lets you watch the dynamic index walk. It's also
> the only way to be certain of the tie break rather than lucky.

> Position 5 is only readable when the request contains a value that ties. A
> browser always carries one, but a client sending a handful of headers and
> nothing else might not.

## Interpretation

> Which means you don't need to know what it claims to be. You don't need a
> profile per engine and you don't need to read the user agent at all. You need
> one root request and one sub path request, and you ask whether the pair is
> consistent with any single engine.

> On a sub-path, `0x05` is a normal thing for a real browser to send, and a rule
> that treats it as suspicious on its own would block real Gecko users. The part
> that is impossible isn't the byte, it is the combination across two requests.

This is not meant to stand alone. Use it with JA4 and the Akamai HTTP/2
fingerprint. Those measure configuration, which impersonation tooling already
matches, this measures the encoder, which it does not.

## What breaks it

> There are scenarios where this fingerprint breaks. For tier 1, a client that
> only ever requests one path will never produce a pair. Tier 3 needs
> cooperation the client can decline as well. Also, HPACK is per-hop, so a
> CDN/Proxy/corporate middle box re-encode presents its policy and not the
> browsers.

> It's also worth mentioning that because position 6 is not an encoder property,
> it moves for different reasons than the rest. It's a networking stack change
> rather than an HPACK change. That matters more than it sounds, because at tiers
> 0 and 1 Chromium is `-f-nsp-` and WebKit is `-f-nsn-`, and those differ in
> position 6 and nowhere else.

> Don't take this as a new standard, it's my attempt. Though, the layer is real
> and nothing measures it, but this is a first go at what measuring it would
> actually mean.

> I'd rather be told this design is wrong than find out quietly. So if you can
> produce two clients that collide across a request pair, or one client that
> produces two different answers I'd love to see it.

## Measured values

| client              | vector    | table response | cookie <20B                 |
| ------------------- | --------- | -------------- | --------------------------- |
| Chromium 159        | `ifnnspn` | takes          | indexes                     |
| Gecko 159           | `llynapy` | takes          | never, threshold exactly 20 |
| WebKit iOS 27       | `ifynsny` | caps           | never, threshold exactly 20 |
| Node 22 (nghttp2)   | `ifynsny` | caps           | never, same 20              |
| curl_cffi chrome154 | `ifynspy` | caps           | never                       |
| httpx 0.28.1        | `ifyyany` | takes          | never                       |
| Go 1.24 `net/http`  | `ilyysnn` | caps           | indexes                     |
| fhttp patched       | `ilynspn` | never          | indexes                     |

> WebKit capped at 4096 against my 8192, which is consistent with the second row,
> but I haven't offered it 65536 so I'm not classifying it yet.