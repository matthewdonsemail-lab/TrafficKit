package main

import (
	"fmt"
	"strings"

	"golang.org/x/net/http2/hpack"
)

// ============================================================================
// The 6-axis HPACK policy fingerprint.
//
//   1  exact name+value match -> indexed?        i / l
//   2  name-only fallback with duplicates        f / l   (first / last)
//   3  incrementally index :method?              y / n
//   4  incrementally index :path?                y / n
//   5  Huffman tie-break                         s / e   (strictly-shorter / equal-or-shorter)
//   6  PRIORITY flag on HEADERS                  p / n
//
// Plus the table-size response: what the client did with our advertised
// HEADER_TABLE_SIZE. An unobserved position stays '-'; we never guess.
// ============================================================================

const versionTag = "h2e1"

// Axis indices into fprint.a, 0-based.
const (
	axExact = iota
	axFallback
	axIdxMethod
	axIdxPath
	axHuffman
	axPriority
	axNeverIdx
)

// What each access tier can see. Tier 2 and 3 additionally carry table size.
// Axis 5 sits at tier 0, not tier 3: the tie-break shows up on any value whose
// Huffman form is the same length as its raw form, and ordinary requests carry
// them (upgrade-insecure-requests: 1, sec-fetch-user: ?1, accept: */*). Page
// control makes it certain rather than likely.
var tierAxes = [4][]int{
	0: {axFallback, axIdxPath, axHuffman, axPriority},
	1: {axFallback, axIdxPath, axHuffman, axPriority, axExact},
	2: {axFallback, axIdxPath, axHuffman, axPriority, axExact},
	3: {axFallback, axIdxPath, axHuffman, axPriority, axExact, axIdxMethod, axNeverIdx},
}

// Known policies. A client is "consistent with" one when every position we have
// actually observed agrees; positions we have not seen can't disagree.
// browser marks a real engine -- the whole point is to answer "is this vector
// reachable by any browser engine", not "which library is it".
var engines = []struct {
	name    string
	vec     string
	browser bool
}{
	{"Chromium", "ifnnspn", true},
	{"Gecko", "llynapy", true},
	{"WebKit", "ifynsny", true},
	{"fhttp/tls-client", "ilynspn", false},
	// Raw fhttp, with no tls-client configuration, is Go's vector exactly: it is
	// a net/http fork and its hpack is Go's. Only the table-size response tells
	// them apart -- Go caps at its own 4096, fhttp never signals at all. Listing
	// it makes the verdict say "either" instead of naming Go outright.
	{"fhttp (raw)", "ilyysnn", false},
	{"nghttp2 (Node, curl-impersonate)", "ifynsny", false},
	{"Go net/http", "ilyysnn", false},
	{"httpx (python hpack)", "ifyyany", false},
}

type fprint struct {
	a [7]byte
	// Budget axes. Numeric, reported alongside the vector rather than inside it.
	idxMax       int    // largest entry the client was seen to index
	decMin       int    // smallest entry it was seen to decline
	splitPayload int    // HEADERS payload of a split block, 0 = none seen
	peerMaxFrame uint32 // what we advertised as MAX_FRAME_SIZE
	offered      uint32 // what we advertised as HEADER_TABLE_SIZE

	// huffTentative marks axis 5 as recorded from a tie case only. A tie sent
	// Huffman-coded cannot distinguish equal-or-shorter from always-compress,
	// so 'e' stays compatible with 'a' until a huff-longer value resolves it.
	huffTentative bool
	ts            int64 // dynamic table size update seen; -1 = none seen yet
	reqs          int
}

func newFprint(offeredTable uint32) *fprint {
	return &fprint{ts: -1, offered: offeredTable}
}

func (f *fprint) set(ax int, v byte) {
	if f.a[ax] == 0 {
		f.a[ax] = v
	}
}

// setHuffman resolves axis 5's three states. A tie sent raw proves strictly-
// shorter outright. A tie sent Huffman-coded is ambiguous between equal-or-
// shorter and always, so it records 'e' tentatively; seeing a value whose
// Huffman form is LONGER sent compressed upgrades that to 'a'.
// resolveHuffman records that a value Huffman would ENLARGE was sent raw. That
// rules out always-compress, but 's' and 'e' both decline such a value, so it
// never writes a letter of its own -- it only confirms a tentative 'e'. Writing
// 's' here would pin the first equal-or-shorter client ever found to the wrong
// state whenever the enlarging value arrives before any tie.
func (f *fprint) resolveHuffman() {
	if f.a[axHuffman] != 0 {
		f.huffTentative = false
	}
}

func (f *fprint) setHuffman(v byte, tentative bool) {
	if v == 'a' || f.a[axHuffman] == 0 {
		f.a[axHuffman] = v
		f.huffTentative = tentative
	} else if !tentative {
		f.huffTentative = false // a huff-longer case resolves the tie reading
	}
}

// tsKnown reports whether the table-size answer has settled. A client sends its
// size update in the first header block after our SETTINGS arrives, so "no
// update" is only a real answer once we've seen a second request.
func (f *fprint) tsKnown() bool { return f.ts >= 0 || f.reqs >= 2 }

// tsString renders the table-size RESPONSE, not the number. The number moves
// when we change our own advertisement, which is the defect this replaced.
//
//	t  took whatever was offered
//	c  capped below the offer, at its own default
//	n  never emitted a size update
//	-  not yet determined
//
// `c` is decisive. `t` is only decisive if you offered above 4096, since a
// client capping at 4096 against a 4096 offer is indistinguishable from one
// taking it; separating those two needs a second, larger advertisement.
func (f *fprint) tsString() string {
	if f.ts < 0 {
		if f.reqs >= 2 {
			return "n"
		}
		return "-"
	}
	if f.offered > 0 && f.ts < int64(f.offered) {
		return "c"
	}
	return "t"
}

// vector renders the policy string, masked to the axes a given tier can reach.
// tier < 0 means "everything observed, unmasked".
func (f *fprint) vector(tier int) string {
	allow := [7]bool{}
	if tier < 0 {
		allow = [7]bool{true, true, true, true, true, true, true}
	} else {
		for _, ax := range tierAxes[tier] {
			allow[ax] = true
		}
	}
	var b strings.Builder
	for i, c := range f.a {
		if c == 0 || !allow[i] {
			b.WriteByte('-')
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// String is the wire format: h2e1_<vector>_<table size>.
func (f *fprint) String() string {
	return versionTag + "_" + f.vector(-1) + "_" + f.tsString()
}

// tierString renders what an observer at that tier would have recorded.
func (f *fprint) tierString(tier int) string {
	s := f.vector(tier)
	if tier >= 2 {
		s += "_" + f.tsString()
	}
	return s
}

// tier reports the highest tier whose observations are all in hand.
func (f *fprint) tier() int {
	best := -1
	for t := 0; t < 4; t++ {
		ok := true
		for _, ax := range tierAxes[t] {
			if f.a[ax] == 0 {
				ok = false
			}
		}
		if t >= 2 && !f.tsKnown() {
			ok = false
		}
		if ok {
			best = t
		}
	}
	return best
}

// match returns the known policies still consistent with what we've observed,
// split into browser engines and everything else.
func (f *fprint) match() (browsers, others []string) {
	for _, e := range engines {
		ok := true
		for i, c := range f.a {
			if c == 0 || c == e.vec[i] {
				continue
			}
			// a tentative 'e' on axis 5 is still consistent with 'a'
			if i == axHuffman && c == 'e' && f.huffTentative && e.vec[i] == 'a' {
				continue
			}
			ok = false
			break
		}
		if !ok {
			continue
		}
		if e.browser {
			browsers = append(browsers, e.name)
		} else {
			others = append(others, e.name)
		}
	}
	return browsers, others
}

// verdict is the detection output. The question is not "which client is this"
// but "could any single browser engine have produced this vector". A client
// that takes the exact match like Chromium and falls back last-wins like Gecko
// answers no -- and no amount of user-agent spoofing changes that.
func (f *fprint) verdict() string {
	browsers, others := f.match()
	switch {
	case len(browsers) == 1:
		// The vector says this family could have produced the block. A budget
		// that contradicts the same engine says it did not: that is the whole
		// point of carrying the numeric axes alongside the vector.
		if why := f.budgetVerdict(browsers[0]); len(why) > 0 {
			return browsers[0] + " VECTOR, NOT " + browsers[0] + " -- " + strings.Join(why, "; ")
		}
		return browsers[0]
	case len(browsers) > 1:
		return "ambiguous: " + strings.Join(browsers, " | ")
	case len(others) > 0:
		return "NOT A BROWSER ENGINE (known: " + strings.Join(others, " | ") + ")"
	default:
		return "NOT A BROWSER ENGINE (unknown policy)"
	}
}

// observe folds one header block into the policy. flags carries the frame flags
// (for axis 6); dec must be the per-connection decoder so dynamic references and
// Huffman-coded values resolve correctly.
func (f *fprint) observe(block []byte, flags byte, dec *hpack.Decoder) {
	reps, sizes := scanReps(block)
	// Decode unconditionally: the decoder's dynamic table must stay in sync
	// with the client's even on a block we can't line up with the scanner.
	// Exactly ONE DecodeFull per block per decoder -- decoding a block twice
	// inserts its entries twice and silently drifts every dynamic index.
	fields, err := dec.DecodeFull(block)
	f.fold(reps, fields, sizes, flags, err)
}

// fold applies an already-decoded block. Callers that need the decoded fields
// themselves (the dump path) decode once and call this directly.
func (f *fprint) fold(reps []rep, fields []hpack.HeaderField, sizes []uint64, flags byte, err error) {
	f.reqs++

	if flags&0x20 != 0 {
		f.set(axPriority, 'p')
	} else {
		f.set(axPriority, 'n')
	}

	for _, v := range sizes {
		if int64(v) > f.ts {
			f.ts = int64(v)
		}
	}
	if err != nil || len(fields) != len(reps) {
		return
	}

	for i, fl := range fields {
		r := reps[i]

		switch fl.Name {
		case ":path":
			// Static 4 is ":path: /", static 5 is ":path: /index.html".
			if fl.Value == "/" {
				// An exact name+value match exists. Taking it or not is axis 1.
				// Scoped to :path deliberately: ":method: GET" is also an exact
				// match but every client indexes it, and Gecko indexes GET while
				// refusing to index ":path: /" -- so a global reading of axis 1
				// makes Gecko self-contradictory.
				if r.kind == "indexed" {
					f.set(axExact, 'i')
				} else {
					f.set(axExact, 'l')
				}
				break
			}
			// Non-root path: only the name matches, so this is the fallback.
			if r.isLit {
				switch r.idx {
				case 4:
					f.set(axFallback, 'f')
				case 5:
					f.set(axFallback, 'l')
				}
				if r.kind == "incr" {
					f.set(axIdxPath, 'y')
				} else {
					f.set(axIdxPath, 'n')
				}
			}

		case ":method":
			// GET and POST are exact matches (static 2 and 3) with no decision
			// to make. Only an elicited verb exposes the policy.
			if fl.Value == "GET" || fl.Value == "POST" || !r.isLit {
				break
			}
			// Static 2 is ":method: GET", static 3 is ":method: POST". A larger
			// index is a dynamic entry the client created earlier on this
			// connection (Gecko's walk), not a static fallback -- ignore it here.
			switch r.idx {
			case 2:
				f.set(axFallback, 'f')
			case 3:
				f.set(axFallback, 'l')
			}
			if r.kind == "incr" {
				f.set(axIdxMethod, 'y')
			} else {
				f.set(axIdxMethod, 'n')
			}
		}

		// Axis 5, three states. A tie (Huffman length == raw length) separates
		// strictly-shorter from the other two; a value Huffman makes LONGER
		// separates always-compress from equal-or-shorter.
		if r.isLit && fl.Value != "" {
			hl := int(hpack.HuffmanEncodeLength(fl.Value))
			switch {
			case hl == len(fl.Value):
				if r.huff {
					f.setHuffman('e', true) // ambiguous: 'e' or 'a'
				} else {
					f.setHuffman('s', false) // decisive: only 's' declines a tie
				}
			case hl > len(fl.Value):
				if r.huff {
					f.setHuffman('a', false) // decisive: compressed a string this enlarges
				} else {
					// Raw here rules out always-compress but does NOT separate
					// 's' from 'e': both decline a compression that loses.
					f.resolveHuffman()
				}
			}
		}

		// Indexing size bound. Entry size is name + value + 32 (RFC 7541 4.1).
		// Only ordinary headers count: pseudo-headers, authorization and cookie
		// all have policies of their own, so a `without` on those says nothing
		// about size. For the rest, an `incr` is a lower bound on what the
		// client will index and a `without` is an upper bound.
		if r.isLit && !strings.HasPrefix(fl.Name, ":") &&
			fl.Name != "authorization" && fl.Name != "cookie" &&
			!neverIndexedByName[fl.Name] {
			entry := len(fl.Name) + len(fl.Value) + 32
			switch r.kind {
			case "incr":
				if entry > f.idxMax {
					f.idxMax = entry
				}
			case "without":
				if f.decMin == 0 || entry < f.decMin {
					f.decMin = entry
				}
			}
		}

		// Axis 7: Never Indexed (0x10) applied to authorization. Measured as a
		// single exact name -- Gecko protects authorization and nothing else.
		if fl.Name == "authorization" {
			if r.kind == "never" {
				f.set(axNeverIdx, 'y')
			} else {
				f.set(axNeverIdx, 'n')
			}
		}
	}
}

// neverIndexedByName are header names an encoder may refuse to index at ANY
// size, so a `without` on one of them says nothing about a size bound. The list
// is nghttp2's, read from nghttp2_hd.c, hd_deflate_decide_indexing -- the same
// conditional that carries the 3/4 ratio. WebKit declines `content-length` for
// this reason, and measuring a bound from it reads a name policy as a size one.
// `:path` is already excluded as a pseudo-header.
var neverIndexedByName = map[string]bool{
	"age":               true,
	"content-length":    true,
	"etag":              true,
	"if-modified-since": true,
	"if-none-match":     true,
	"location":          true,
	"set-cookie":        true,
}

// ixCoherent reports whether the size measurement can be read as a bound at all.
// An entry declined while a LARGER one was indexed is not a size decision: it is
// a name policy this server does not know about, and dividing it by the table
// max produces a backwards ratio.
func (f *fprint) ixCoherent() bool {
	return f.decMin == 0 || f.idxMax == 0 || f.decMin > f.idxMax
}

// noteSplit records the first HEADERS frame of a block the client had to split
// across CONTINUATION frames. MAX_FRAME_SIZE bounds the PAYLOAD (RFC 9113 4.2),
// so a payload above what we advertised is a protocol violation, not a choice.
func (f *fprint) noteSplit(payload int, advertised uint32) {
	if f.splitPayload == 0 {
		f.splitPayload = payload
	}
	f.peerMaxFrame = advertised
}

// tableMax is the client's own dynamic table maximum, which the ratio is
// expressed against. Absent a size update, the RFC default applies.
func (f *fprint) tableMax() int64 {
	if f.ts > 0 {
		return f.ts
	}
	return 4096
}

// budgets renders the numeric axes. The indexing bound is a ratio of the
// client's table maximum, so it reads the same whatever we advertise.
func (f *fprint) budgets() string {
	var b strings.Builder
	tm := float64(f.tableMax())

	b.WriteString("ix=")
	switch {
	case f.idxMax == 0 && f.decMin == 0:
		b.WriteString("-")
	case int64(f.idxMax) > f.tableMax():
		// indexed an entry that cannot fit: no bound at all. Decisive, and a
		// decline elsewhere cannot undo it.
		b.WriteString("none")
	case !f.ixCoherent():
		// declined something smaller than it indexed: a name policy, not a size
		// bound. Reporting a ratio here would be a fabrication.
		b.WriteString("mixed")
	case f.decMin == 0:
		fmt.Fprintf(&b, ">%.2f", float64(f.idxMax)/tm)
	case f.idxMax == 0:
		fmt.Fprintf(&b, "<=%.2f", float64(f.decMin)/tm)
	default:
		fmt.Fprintf(&b, "%.2f..%.2f", float64(f.idxMax)/tm, float64(f.decMin)/tm)
	}

	if f.ts >= 0 {
		fmt.Fprintf(&b, " tbl=%d/%d", f.ts, f.offered)
	}

	b.WriteString(" hs=")
	if f.splitPayload == 0 {
		b.WriteString("-")
	} else {
		fmt.Fprintf(&b, "%d", f.splitPayload)
		limit := int(f.peerMaxFrame)
		if limit == 0 {
			limit = 16384
		}
		if f.splitPayload > limit {
			fmt.Fprintf(&b, " OVER-LIMIT(+%d)", f.splitPayload-limit)
		}
	}
	return b.String()
}

// report prints the fingerprint and the tier ladder beneath it.
func (f *fprint) report(connID int) {
	fmt.Printf("CONN %d   fp %s  (tier %d)  %s\n", connID, f.String(), f.tier(), f.verdict())
	fmt.Printf("CONN %d   budgets %s\n", connID, f.budgets())
	if browsers, _ := f.match(); len(browsers) == 1 {
		if bl := baselineLine(browsers[0]); bl != "" {
			fmt.Printf("CONN %d   %s baseline %s\n", connID, browsers[0], bl)
		}
	}
	reached := f.tier()
	for t := 0; t < 4; t++ {
		mark := "  "
		if t == reached {
			mark = "->"
		}
		fmt.Printf("CONN %d   %s tier %d  %s\n", connID, mark, t, f.tierString(t))
	}
}
