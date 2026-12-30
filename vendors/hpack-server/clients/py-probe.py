# Python clients: httpx (pure-python `h2`/`hpack`) and curl_cffi (libcurl + nghttp2)
import sys, warnings
warnings.filterwarnings("ignore")
import os
SERVER_URL = os.environ.get("SERVER_URL", "https://127.0.0.1:8443")
HUFF = "{}{}{}{}{}{}"
AUTH = "Bearer servertoken123"
SHORT, LONG = "a=1", "r=012345678901234567"
CS = "abcdefghijklmnopqrstuvwxyz0123456789"
PAD = {f"x-pad-{i}": "".join(CS[(i*7919 + j*31) % 36] for j in range(1000)) for i in range(40)}
# A client only honours our MAX_FRAME_SIZE once our SETTINGS have been processed,
# so an upload issued as the FIRST request on a connection reads as the 16384
# default instead. httpx is seen switching frame size mid-body when they land.
# The upload therefore runs LAST, as it does in the page the server serves.
# Pass --cold to issue it first and measure that case instead.
COLD = "--cold" in sys.argv

def upload(fn, who):
    try: fn()
    except Exception as e: print(f"  {who} upload err", type(e).__name__)

SEQ = [
    ("GET", "/p/probe", {}), ("GET", "/", {}),
    ("PUT", "/v/PUT", {}), ("PUT", "/r/1", {}), ("PUT", "/r/2", {}),
    ("GET", "/a/1", {"authorization": AUTH}), ("GET", "/a/2", {"authorization": AUTH}),
    ("GET", "/h/1", {"x-server-huff": HUFF}), ("GET", "/h/2", {"x-server-huff": HUFF}),
    ("GET", "/k/1", {"cookie": SHORT}), ("GET", "/k/2", {"cookie": SHORT}),
    ("GET", "/k/3", {"cookie": LONG}),  ("GET", "/k/4", {"cookie": LONG}),
    ("GET", "/n/1", {"x-^^^^^^^^": "v"}), ("GET", "/n/2", {"x-^^^^^^^^": "v"}),
    ("GET", "/bigheaders", PAD),
    ("GET", "/px/1", {"proxy-authorization": "Basic cmlnOnRva2Vu"}),
    ("GET", "/px/2", {"proxy-authorization": "Basic cmlnOnRva2Vu"}),
    ("GET", "/sz/1000", {"x-big": "y"*1000}),
    ("GET", "/sz/2011", {"x-big": "y"*2011}),
    ("GET", "/sz/2012", {"x-big": "y"*2012}),
    ("GET", "/sz/3035", {"x-big": "y"*3035}),
    ("GET", "/sz/3036", {"x-big": "y"*3036}),
    ("GET", "/sz/4059", {"x-big": "y"*4059}),
    ("GET", "/sz/4060", {"x-big": "y"*4060}),
    ("GET", "/sz/6107", {"x-big": "y"*6107}),
    ("GET", "/sz/6108", {"x-big": "y"*6108}),
    ("GET", "/sz/9000", {"x-big": "y"*9000}),
    ("GET", "/bigheaders", PAD),

]

def run_httpx():
    import httpx
    n = 0
    with httpx.Client(http2=True, verify=False, timeout=60) as c:
        send = lambda: c.post(SERVER_URL + "/upload", content=b"x" * 400000)
        if COLD: upload(send, "httpx")
        for m, p, h in SEQ:
            try:
                c.request(m, SERVER_URL + p, headers=h); n += 1
            except Exception as e:
                print("  httpx err", p, type(e).__name__)
        if not COLD: upload(send, "httpx")
    print("HTTPX done:", n, "requests")

def run_curlcffi(profile):
    from curl_cffi import requests as cr
    n = 0
    with cr.Session(impersonate=profile, verify=False, timeout=60) as s:
        send = lambda: s.post(SERVER_URL + "/upload", data=b"x" * 400000)
        if COLD: upload(send, "curl_cffi")
        for m, p, h in SEQ:
            try:
                s.request(m, SERVER_URL + p, headers=h); n += 1
            except Exception as e:
                print("  curl_cffi err", p, type(e).__name__, str(e)[:60])
        if not COLD: upload(send, "curl_cffi")
    print(f"CURL_CFFI({profile}) done:", n, "requests")

EVICT = [
    ("GET", "/e/1", {}), ("GET", "/e/2", {}),
    ("GET", "/e/3", {"x-big": "y" * 9000}),   # entry 9037, too big for an 8192 table
    ("GET", "/e/4", {}), ("GET", "/e/5", {}),
]

if __name__ == "__main__":
    which = sys.argv[1]
    if "evict" in sys.argv:
        SEQ[:] = EVICT
    if which == "httpx": run_httpx()
    else: run_curlcffi(sys.argv[2] if len(sys.argv) > 2 else "chrome")
