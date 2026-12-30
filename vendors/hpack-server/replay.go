package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strconv"

	"golang.org/x/net/http2/hpack"
)

var dumpFields bool

var splitRE = regexp.MustCompile(`(?:CONN (\d+) )?SPLIT-HEAD .*payload=(\d+)`)
var dataRE = regexp.MustCompile(`(?:CONN (\d+) )?DATA stream=\d+ len=(\d+)`)

var lineRE = regexp.MustCompile(`(?:CONN (\d+) )?REQ \d+ .*flags=0x([0-9a-fA-F]{2}) hpack=([0-9a-fA-F]+)`)

// replay re-scores a saved server log offline. Useful for re-running a capture
// through a changed policy definition without touching the browsers again.
func replay(path string) {
	fh, err := os.Open(path)
	if err != nil {
		fmt.Println("replay:", err)
		os.Exit(1)
	}
	defer fh.Close()

	type conn struct {
		fp  *fprint
		dec *hpack.Decoder
	}
	conns := map[int]*conn{}
	order := []int{}

	// recover what the server advertised from its own startup line
	offered := uint32(8192)
	if b, err := os.ReadFile(path); err == nil {
		if m := regexp.MustCompile(`HEADER_TABLE_SIZE=(\d+)`).FindSubmatch(b); m != nil {
			if v, err := strconv.ParseUint(string(m[1]), 10, 32); err == nil {
				offered = uint32(v)
			}
		}
	}

	// A capture holds the split evidence in its SPLIT-HEAD lines, so replay can
	// score `hs` too. We don't know what MAX_FRAME_SIZE was advertised, but a
	// DATA frame larger than 16384 proves it was more than the default, which is
	// enough to avoid calling a legitimate large frame an over-limit.
	advertisedFrame := uint32(16384)
	if b, err := os.ReadFile(path); err == nil {
		for _, m := range dataRE.FindAllSubmatch(b, -1) {
			if v, err := strconv.Atoi(string(m[2])); err == nil && v > 16384 {
				advertisedFrame = 1 << 20
				break
			}
		}
	}

	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if sm := splitRE.FindStringSubmatch(sc.Text()); sm != nil {
			id := 1
			if sm[1] != "" {
				id, _ = strconv.Atoi(sm[1])
			}
			if c, ok := conns[id]; ok {
				if p, err := strconv.Atoi(sm[2]); err == nil {
					c.fp.noteSplit(p, advertisedFrame)
				}
			}
			continue
		}
		m := lineRE.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		id := 1
		if m[1] != "" {
			id, _ = strconv.Atoi(m[1])
		}
		f64, _ := strconv.ParseUint(m[2], 16, 8)
		block, err := hex.DecodeString(m[3])
		if err != nil {
			continue
		}
		c, ok := conns[id]
		if !ok {
			d := hpack.NewDecoder(65536, nil)
			d.SetAllowedMaxDynamicTableSize(65536)
			c = &conn{fp: newFprint(offered), dec: d}
			conns[id] = c
			order = append(order, id)
		}
		if dumpFields {
			fmt.Printf("--- CONN %d flags=0x%02x\n", id, f64)
			reps, sizes := scanReps(block)
			for _, sz := range sizes {
				fmt.Printf("      TABLE SIZE UPDATE %d\n", sz)
			}
			fields, derr := c.dec.DecodeFull(block) // the only decode of this block
			if derr != nil {
				fmt.Println("      decode error:", derr)
			}
			for i, fl := range fields {
				if i >= len(reps) {
					break
				}
				r := reps[i]
				h := "raw"
				if r.huff {
					h = "huff"
				}
				tie := ""
				if r.isLit && fl.Value != "" {
					hl := int(hpack.HuffmanEncodeLength(fl.Value))
					switch {
					case hl == len(fl.Value):
						tie = "  <-- TIE (huff==raw)"
					case hl > len(fl.Value):
						tie = "  (huff longer)"
					}
				}
				if r.isLit {
					nm := ""
					if r.litName {
						nm = " name=raw"
						if r.nameHuff {
							nm = " name=huff"
						}
					}
					fmt.Printf("      %-9s idx=%-3d %-4s%s  %s: %s%s\n", r.kind, r.idx, h, nm, fl.Name, fl.Value, tie)
				} else {
					fmt.Printf("      %-9s idx=%-3d       %s: %s\n", r.kind, r.idx, fl.Name, fl.Value)
				}
			}
			c.fp.fold(reps, fields, sizes, byte(f64), derr)
			continue
		}
		c.fp.observe(block, byte(f64), c.dec)
	}

	for _, id := range order {
		c := conns[id]
		fmt.Printf("CONN %d  %d request(s)\n", id, c.fp.reqs)
		c.fp.report(id)
		fmt.Println()
	}
}
