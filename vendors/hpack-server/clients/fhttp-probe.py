"""Drives bogdanfinn/tls-client through its standalone API against hpack-server.

Needs tls-client-api running on :8080 with an api key. The fhttp build it links
must carry the :path patch if you want the patched vector.
"""
import json, os, sys, urllib.request

API = os.environ.get("TLS_API", "http://127.0.0.1:8080/api/forward")
KEY = os.environ.get("TLS_API_KEY", "my-auth-key-1")
RIG = os.environ.get("SERVER_URL", "https://127.0.0.1:8443")
PROFILE = sys.argv[1] if len(sys.argv) > 1 else "chrome_157"

HUFF = "{}{}{}{}{}{}"
AUTH = "Bearer servertoken123"
CS = "abcdefghijklmnopqrstuvwxyz0123456789"
PAD = {f"x-pad-{i}": "".join(CS[(i * 7919 + j * 31) % 36] for j in range(1000)) for i in range(40)}

SEQ = [("GET", "/p/probe", {}), ("GET", "/", {}),
       ("PUT", "/v/PUT", {}), ("PUT", "/r/1", {}),
       ("GET", "/a/1", {"authorization": AUTH}), ("GET", "/a/2", {"authorization": AUTH}),
       ("GET", "/h/1", {"x-server-huff": HUFF}), ("GET", "/h/2", {"x-server-huff": HUFF}),
       ("GET", "/c/1", {"cookie": "a=1"}), ("GET", "/c/2", {"cookie": "r=012345678901234567"})]
SEQ += [("GET", f"/sz/{L}", {"x-big": "y" * L})
        for L in (1000, 2011, 2012, 3035, 3036, 4059, 4060, 6107, 6108, 9000)]
SEQ += [("GET", "/bigheaders", PAD)]
# The upload goes last, like the served page and every other probe client: a
# client only honours our MAX_FRAME_SIZE once our SETTINGS have been processed,
# so a cold upload reads as the 16384 default whatever it would otherwise do.
SEQ += [("POST", "/upload", {"content-type": "application/octet-stream"})]

BASE = {"accept": "text/html", "accept-encoding": "gzip, deflate, br",
        "accept-language": "en-US,en;q=0.9",
        "user-agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
                      "(KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36"}

ok = 0
for method, path, extra in SEQ:
    headers = dict(BASE); headers.update(extra)
    payload = {
        "sessionId": "fhttp-probe", "tlsClientIdentifier": PROFILE,
        "followRedirects": False, "insecureSkipVerify": True, "timeoutSeconds": 30,
        "requestUrl": RIG + path, "requestMethod": method,
        "headers": headers, "headerOrder": list(headers),
    }
    if method == "POST":
        payload["requestBody"] = "x" * 400000
    body = json.dumps(payload).encode()
    req = urllib.request.Request(API, data=body,
                                headers={"x-api-key": KEY, "Content-Type": "application/json"})
    try:
        urllib.request.urlopen(req, timeout=20).read()
        ok += 1
    except Exception as e:
        print(f"  {method} {path} -> {type(e).__name__}")
print(f"{PROFILE}: {ok}/{len(SEQ)} requests")
