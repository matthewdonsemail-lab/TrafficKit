package main

import (
	"fmt"
	"strings"
)

// Engine baselines for the numeric axes.
//
// The vector answers "which engine family could have produced this". The
// budgets answer "is it actually that engine". A client that reproduces all
// seven positions and then indexes an entry its claimed engine would refuse has
// told you it is a reproduction, and this file is what lets the server say so
// instead of leaving the operator to eyeball a table.
//
// Every value here carries its provenance, because the two kinds are not worth
// the same. A wire measurement is one build on one day. A source line is the
// rule itself, and it stays true for every build compiled from it. RFC 7541
// specifies NONE of this, 6.2 leaves the indexing decision entirely to the
// encoder, so there is no third grade above source.

type prov uint8

const (
	provNone   prov = iota // not established; cannot agree or disagree
	provWire               // measured on the wire, this build, this capture set
	provSource             // read in the implementation's own source
)

func (p prov) String() string {
	switch p {
	case provWire:
		return "wire"
	case provSource:
		return "source"
	}
	return "-"
}

// DATA frame cap classes. A fixed cap is a positive number of bytes.
const (
	dataHonours = -1 // splits at whatever MAX_FRAME_SIZE we advertise
	dataDefault = 0  // ignores a larger advertisement, sits on the 16384 default
)

type baseline struct {
	// ixRatio is the largest entry the encoder will incrementally index, as a
	// fraction of its own table maximum. 0 means no bound at all: it will index
	// an entry too large to fit, which the decoder then answers by emptying the
	// table (RFC 7541 4.4).
	ixRatio float64
	ixProv  prov
	ixCite  string

	dataCap  int // bytes, or dataHonours / dataDefault
	dataProv prov

	// split is the HEADERS payload a block split across CONTINUATION lands on.
	split     int
	splitProv prov

	// cookieMin is the crumb length below which the engine will not index.
	// 0 means no threshold: every crumb is indexed.
	cookieMin  int
	cookieProv prov
}

// Keyed by the engine name in fp.go's engines table. An engine absent from this
// map simply has no baselines, and no budget can contradict it.
var baselines = map[string]baseline{
	"Chromium": {
		ixRatio: 0, ixProv: provWire,
		ixCite:  "indexes a 10,000 byte value into an 8192 table",
		dataCap: 16375, dataProv: provWire,
		split: 16374, splitProv: provWire,
		cookieMin: 0, cookieProv: provWire,
	},
	"Gecko": {
		ixRatio: 0.50, ixProv: provSource,
		ixCite:  "Http2Compression.cpp, ProcessHeader: newSize > (mMaxBuffer / 2)",
		dataCap: 16000, dataProv: provWire,
		split: 16384, splitProv: provWire,
		cookieMin: 20, cookieProv: provSource,
	},
	"WebKit": {
		// Inferred from nghttp2 agreement. This one can never be provSource:
		// Safari's HTTP/2 is CFNetwork's, not WebKit's, and CFNetwork is closed.
		// That it agrees with nghttp2 on every axis but DATA frame size is at
		// least consistent with CFNetwork wrapping nghttp2, but that is a guess
		// and not something the wire can settle.
		ixRatio: 0.75, ixProv: provWire,
		ixCite:  "3072 incr / 3073 without at a 4096 table",
		dataCap: 16374, dataProv: provWire,
		split: 16384, splitProv: provWire,
		cookieMin: 20, cookieProv: provWire,
	},
	"nghttp2 (Node, curl-impersonate)": {
		ixRatio: 0.75, ixProv: provSource,
		ixCite:  "nghttp2_hd.c, hd_deflate_decide_indexing: entry_room(...) > hd_table_bufsize_max * 3 / 4",
		dataCap: dataDefault, dataProv: provWire,
		split: 16384, splitProv: provWire,
		cookieMin: 20, cookieProv: provSource,
	},
	"Go net/http": {
		dataCap: dataHonours, dataProv: provWire,
		cookieMin: 0, cookieProv: provWire,
	},
	"httpx (python hpack)": {
		ixRatio: 0, ixProv: provWire,
		ixCite:  "indexed a 10,037 byte entry",
		dataCap: dataHonours, dataProv: provWire,
		split: 16384, splitProv: provWire,
		cookieMin: 20, cookieProv: provWire,
	},
}

// agreement is the result of comparing one measured budget against a baseline.
// unknown is the common case and is NOT a mismatch: an axis we did not probe
// cannot contradict anything, the same rule the vector already uses.
type agreement uint8

const (
	agUnknown agreement = iota
	agAgree
	agDisagree
)

// checkIx compares the measured indexing bound against a baseline ratio. The
// measurement is a range, largest indexed, smallest declined, so it agrees
// when the baseline's threshold falls inside that range.
func (f *fprint) checkIx(b baseline) (agreement, string) {
	if b.ixProv == provNone || (f.idxMax == 0 && f.decMin == 0) {
		return agUnknown, ""
	}
	// A decline below something already indexed is a name policy, not a bound.
	if !f.ixCoherent() {
		return agUnknown, ""
	}
	tm := f.tableMax()

	if b.ixRatio == 0 { // baseline: no bound
		if int64(f.idxMax) > tm {
			return agAgree, ""
		}
		if f.decMin > 0 {
			return agDisagree, fmt.Sprintf("declined %d, baseline has no bound", f.decMin)
		}
		return agUnknown, ""
	}

	threshold := int64(float64(tm) * b.ixRatio)
	switch {
	case int64(f.idxMax) > threshold:
		return agDisagree, fmt.Sprintf("indexed %d, over the %.2f bound of %d",
			f.idxMax, b.ixRatio, threshold)
	case f.decMin > 0 && int64(f.decMin) <= threshold:
		return agDisagree, fmt.Sprintf("declined %d, under the %.2f bound of %d",
			f.decMin, b.ixRatio, threshold)
	case f.decMin > 0:
		return agAgree, ""
	}
	return agUnknown, ""
}

// checkSplit compares the measured header-block split payload. An OVER-LIMIT
// payload is already a protocol violation and is reported regardless of engine,
// so this only catches a split that is legal but at the wrong size.
func (f *fprint) checkSplit(b baseline) (agreement, string) {
	if b.splitProv == provNone || f.splitPayload == 0 {
		return agUnknown, ""
	}
	if f.splitPayload == b.split {
		return agAgree, ""
	}
	return agDisagree, fmt.Sprintf("split at %d, not %d", f.splitPayload, b.split)
}

// budgetVerdict reports which baselines the measurements contradict for a given
// engine. An empty result means nothing we probed disagrees, which is not the
// same as a match, since most axes go unprobed on a passive capture.
func (f *fprint) budgetVerdict(engineName string) []string {
	b, ok := baselines[engineName]
	if !ok {
		return nil
	}
	var out []string
	for _, c := range []func(baseline) (agreement, string){f.checkIx, f.checkSplit} {
		if ag, why := c(b); ag == agDisagree {
			out = append(out, why)
		}
	}
	return out
}

// baselineLine renders an engine's baselines with their provenance, for the
// operator to read next to the measured budgets.
func baselineLine(engineName string) string {
	b, ok := baselines[engineName]
	if !ok {
		return ""
	}
	var p []string

	if b.ixProv != provNone {
		if b.ixRatio == 0 {
			p = append(p, fmt.Sprintf("ix=none(%s)", b.ixProv))
		} else {
			p = append(p, fmt.Sprintf("ix=%.2f(%s)", b.ixRatio, b.ixProv))
		}
	}
	if b.dataProv != provNone {
		switch b.dataCap {
		case dataHonours:
			p = append(p, fmt.Sprintf("data=honours(%s)", b.dataProv))
		case dataDefault:
			p = append(p, fmt.Sprintf("data=16384(%s)", b.dataProv))
		default:
			p = append(p, fmt.Sprintf("data=%d(%s)", b.dataCap, b.dataProv))
		}
	}
	if b.splitProv != provNone {
		p = append(p, fmt.Sprintf("hs=%d(%s)", b.split, b.splitProv))
	}
	if b.cookieProv != provNone {
		if b.cookieMin == 0 {
			p = append(p, fmt.Sprintf("cookie=all(%s)", b.cookieProv))
		} else {
			p = append(p, fmt.Sprintf("cookie=<%d(%s)", b.cookieMin, b.cookieProv))
		}
	}
	return strings.Join(p, " ")
}
