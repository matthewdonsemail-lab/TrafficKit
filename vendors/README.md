# vendors

Reference copies of outside libraries. They are cloned here so the Blood code can follow their
logic; nothing in this folder is executed by TrafficKit.

| Folder | Source | Used for |
|---|---|---|
| `curl_cffi` | https://github.com/lexiforest/curl_cffi (shallow clone, commit 2526739) | Browser targets, TLS/HTTP2 impersonation profiles, header order, the list of `impersonate` names mirrored in `src/tls/tls.blood` and `src/fingerprint/catalog.blood`. |

curl_cffi itself is MIT licensed; its `LICENSE` file stays in the clone. New clones should also
be shallow (`git clone --depth 1`). See `DOCS/libraries/NON_BLOOD_LIBRARIES.md` for other
libraries that exist outside Blood and would map onto these modules.
