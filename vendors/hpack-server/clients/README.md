# Probe clients

Each client drives the server through the same request sequence so the captures are
comparable. The target defaults to `https://127.0.0.1:8443` and is overridable
with `SERVER_URL`.

| file | client under test |
| --- | --- |
| `probe.cjs` | Chrome or Firefox, via puppeteer-core. Loads the server's own page, which runs the probe in JS. |
| `node-h2.cjs` | Node's built-in `http2` module (nghttp2) |
| `py-probe.py httpx` | httpx (pure-Python `h2` / `hpack`) |
| `py-probe.py curlcffi [profile]` | curl_cffi (libcurl + nghttp2), optionally under a named impersonation profile |
| `goprobe/` | Go standard library `net/http` |
| `fhttpprobe/` | fhttp (`github.com/bogdanfinn/fhttp`), its own vendored http2/hpack |
| `fhttp-probe.py [profile]` | the same fhttp, but under a tls-client browser profile. Needs `tls-client-api` running on :8080 |

## Running them

```sh
node clients/node-h2.cjs
python clients/py-probe.py httpx
python clients/py-probe.py curlcffi chrome154
go run ./clients/goprobe
cd clients/fhttpprobe && go run .   # separate module, see below
python clients/fhttp-probe.py chrome_157   # needs tls-client-api on :8080
```

`fhttpprobe/` is a **separate Go module**, so fhttp and utls stay out of the
server's own `go.mod`, which requires nothing but `golang.org/x/net`. Run it
from its own directory.

It sets `Transport.PseudoHeaderOrder` explicitly, and has to. In fhttp v0.6.8
`http2/transport.go` reads the order from the request header, and when it is
absent it falls back to `cc.t.PseudoHeaderOrder` **and sets `ok = true`
regardless**. With neither set, the loop over a nil order runs zero times and
the `else` branch that would emit `:authority`/`:method`/`:path`/`:scheme` is
unreachable, so the request goes out with no pseudo-headers at all. RFC 9113
8.3 makes that malformed; this server answers it anyway, a real origin would
send `PROTOCOL_ERROR`. The order the probe sets is the one that dead branch
intended.

`probe.cjs` needs `npm i puppeteer-core` and a browser binary. puppeteer-core
does not download one, so point it at an installed browser:

```sh
CHROME_PATH=/path/to/chrome   node clients/probe.cjs chrome
FIREFOX_PATH=/path/to/firefox node clients/probe.cjs ff
```

Browsers reach the probe through the page the server serves, so the sequence lives
in `page` in `main.go` rather than in the driver. Edit it there to change what
the browsers do.
