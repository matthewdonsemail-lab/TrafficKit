/-!
# HPACK `:path` representation model

A small Lean 4 model of the `:path` branch in `src/h2/hpack.blood` (`encode_header`),
tied to the h2e1 policy table in `src/h2/hpack.blood` (Chromium, Gecko, WebKit, nghttp2).

The Scraping Enthusiasts finding (Hendrvxx, 20 Dec 2026): fhttp/tls-client encoded
`:path` as "Literal with Incremental Indexing" at name index 5 (`0x45`) on every
request. Chrome sends "Literal without Indexing" at static index 4 (`0x04`), and
Firefox uses index 5 only on sub-paths (correction, 23 Dec 2026).

The lemmas below show the first byte our policy table selects for each engine and
that the fhttp byte `0x45` is unreachable for every engine and path in this model.
The model covers the representation choice only; the Blood implementation is tied
to it by the byte-level tests in `src/h2/hpack.blood`.
-/

namespace TrafficKit.H2.HpackPath

/-- The four encoder engines mirrored from `traffickit.h2.policy`. -/
inductive Engine where
  | chromium
  | gecko
  | webkit
  | nghttp2
  deriving DecidableEq, Repr

/-- `exact_indexed` in `HpackPolicy`: an exact static match (`:path /`) is sent as an
indexed field. Chromium, WebKit and nghttp2 do; Gecko sends it as a literal. -/
def exactIndexed : Engine → Bool
  | .chromium => true
  | .gecko => false
  | .webkit => true
  | .nghttp2 => true

/-- `index_path` in `HpackPolicy`: incremental indexing of `:path`. No measured engine
sets this; httpx and Go do, but TrafficKit does not model them. -/
def indexPath : Engine → Bool
  | _ => false

/-- Static name index for `:path` when it is not sent as an exact match.
Chromium, WebKit and nghttp2 resolve duplicate static names first (4). Gecko resolves
them last (5) on sub-paths. A root request is the static entry 4 in every engine. -/
def nameIndex (e : Engine) (path : String) : Nat :=
  if path = "/" then 4
  else match e with
    | .gecko => 5
    | _ => 4

/-- First byte of the HPACK representation of `:path`.
Integer prefixes here are all below 127, so the first byte is the whole prefix.
- Exact `/` on an exact-indexing engine: indexed static entry 4 = `0x84`.
- Otherwise: literal without indexing (`0x00` prefix) + name index.
- The incremental-indexing branch (`0x40` prefix) is never taken while `indexPath` is false. -/
def pathFirstByte (e : Engine) (path : String) : Nat :=
  if path = "/" && exactIndexed e then 0x84
  else if indexPath e then 0x40 + nameIndex e path
  else 0x00 + nameIndex e path

/-- Chromium and WebKit index the root path and send sub-paths literal at name index 4.
Chromium (and WebKit, nghttp2) index `/` as static entry 4. Matches
`src/h2/hpack.blood` test `Chromium and WebKit index :path / ...` (`root[1] == 0x84`). -/
theorem chromium_root_path : pathFirstByte .chromium "/" = 0x84 := by decide

/-- Chromium sends every sub-path as literal without indexing, name index 4 (`0x04`).
Matches the Blood test (`chrome_sub[1] == 0x04`). -/
theorem chromium_sub_path (p : String) (h : p ≠ "/") : pathFirstByte .chromium p = 0x04 := by
  simp [pathFirstByte, exactIndexed, indexPath, nameIndex, h]

/-- Gecko sends the root path at index 4 and sub-paths at last static name index 5.
Gecko sends `/` as literal without indexing with name index 4 (`0x04`).
Matches the Blood test (`g[1] == 0x04`). -/
theorem gecko_root_path : pathFirstByte .gecko "/" = 0x04 := by decide

/-- Gecko sends sub-paths as literal without indexing with the last duplicate static
name index 5 (`0x05`). This is the correction from 23 Dec 2026; matches the Blood test
(`s[1] == 0x05`). -/
theorem gecko_sub_path (p : String) (h : p ≠ "/") : pathFirstByte .gecko p = 0x05 := by
  simp [pathFirstByte, exactIndexed, indexPath, nameIndex, h]

/-- No modelled engine ever emits the fhttp incremental-indexing byte for the path header.
The fhttp/tls-client tell: incremental indexing of `:path` at index 5 (`0x45`).
No TrafficKit engine and no path produce that byte. -/
theorem never_incremental_index_five (e : Engine) (p : String) : pathFirstByte e p ≠ 0x45 := by
  cases e <;> by_cases h : p = "/" <;>
    simp [pathFirstByte, exactIndexed, indexPath, nameIndex, h]

/-- The policy table never turns on incremental indexing for `:path`. -/
theorem path_never_incrementally_indexed (e : Engine) : indexPath e = false := by
  cases e <;> rfl

#print axioms chromium_root_path
#print axioms chromium_sub_path
#print axioms gecko_root_path
#print axioms gecko_sub_path
#print axioms never_incremental_index_five
#print axioms path_never_incrementally_indexed

end TrafficKit.H2.HpackPath
