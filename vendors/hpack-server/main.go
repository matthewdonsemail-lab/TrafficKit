package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"

	"golang.org/x/net/http2/hpack"
	"time"
)

var noRFC7540Pri bool
var bigFrames bool
var sizeDance bool
var tableSizeFlag uint32

const preface = "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"

// respHdr = :status 200 (static 8) + content-type: text/html (incr indexing, name idx 31)
var respHdr = append([]byte{0x88, 0x5f, 0x09}, []byte("text/html")...)

var page = []byte(`<!doctype html><meta charset=utf-8><title>hpack-server probe</title>
<body style="font:16px -apple-system,sans-serif;padding:1em"><h3>hpack-server</h3><pre id=o>running...</pre>
<script>(async()=>{const o=document.getElementById('o'),out=[];
const go=async(l,u,opt)=>{try{const r=await fetch(u,Object.assign({cache:'no-store'},opt||{}));out.push(l+': '+r.status);}
catch(e){out.push(l+': ERR '+e.message);}o.textContent=out.join('\n');};
// axis 1. root path, where an exact static match exists
await go('root','/');
// axis 3 + the method values Huffman decision, distinct methods
for(const m of ['PUT','DELETE','PATCH']) await go(m,'/v/'+m,{method:m});
// validity check. repeat a method, does it reuse its dynamic entry?
await go('PUT again','/r/1',{method:'PUT'});
// axis 5, three states. {}{}{}{}{}{} is 12 bytes raw and 24 Huffman coded, so compressing it proves always compress rather than equal or shorter. Only the VALUE matters here. the name carries its own Huffman decision
const H='{}{}{}{}{}{}';
await go('huff-longer','/h/1',{headers:{'x-server-huff':H}});
await go('huff-longer 2','/h/2',{headers:{'x-server-huff':H}});
// axis 7. Never Indexed applied to authorization. Twice, because the second request is what proves whether the first went into the dynamic table
const A='Bearer servertoken123';
await go('auth','/a/1',{headers:{authorization:A}});
await go('auth 2','/a/2',{headers:{authorization:A}});
// cookie crumb length threshold, under 20 bytes, then 20 exactly
document.cookie='a=1; path=/';
await go('cookie 3B','/c/1');
document.cookie='r=012345678901234567; path=/';
await go('cookie 20B','/c/2');
// --- budget axes ---
// Indexing size bound. Entry size is name + value + 32, so the value straddles
// every candidate bound: half and three quarters of a 4096 and an 8192 table.
for(const L of [1000,2011,2012,3035,3036,4059,4060,6107,6108,9000])
  await go('ix '+L,'/sz/'+L,{headers:{'x-big':'y'.repeat(L)}});
// Header block split. ~40 KB of poorly compressible headers forces CONTINUATION.
{const h={};const cs='abcdefghijklmnopqrstuvwxyz0123456789';
 for(let i=0;i<40;i++){let v='';for(let j=0;j<1000;j++)v+=cs[(i*7919+j*31)%36];h['x-pad-'+i]=v;}
 await go('split','/bigheaders',{headers:h});}
// DATA frame size. Last, so a 400 KB body cannot perturb any axis above it.
// At the default MAX_FRAME_SIZE a client applying its own cap shows it here:
// Chromium 16375, Gecko 16000, nghttp2 16384. Start the server with bigframes
// to tell a client that honours our advertisement from one sitting on the
// default -- but that also stops the split probe above from splitting.
await go('upload','/upload',{method:'POST',body:new Uint8Array(400000)});
o.textContent=out.join('\n')+'\n\nDONE - check the server log';})();</script>`)

// self signed cert (also a CA so iOS can fully trust it)
func makeCert(ips []string) tls.Certificate {
	// Reuse an existing cert/key so a device only has to trust it once
	if cb, e1 := os.ReadFile("server-ca.crt"); e1 == nil {
		if kb, e2 := os.ReadFile("server-key.pem"); e2 == nil {
			if c, e3 := tls.X509KeyPair(cb, kb); e3 == nil {
				fmt.Println("reusing existing server-ca.crt / server-key.pem (delete both to regenerate)")
				return c
			}
		}
	}
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: "hpack-server"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(1, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              []string{"localhost", "hpack-server.local"},
	}
	for _, s := range ips {
		if ip := net.ParseIP(s); ip != nil {
			tpl.IPAddresses = append(tpl.IPAddresses, ip)
		}
	}
	der, _ := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	os.WriteFile("server-ca.crt", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0644)
	kb, _ := x509.MarshalECPrivateKey(key)
	os.WriteFile("server-key.pem", pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), 0600)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// HPACK representation scanner (we need the choices, not just the headers)
type rep struct {
	kind     string // indexed | incr | without | never
	idx      uint64
	huff     bool // value Huffman coded
	isLit    bool
	litName  bool // name sent as a literal (idx == 0)
	nameHuff bool // name Huffman coded (a SEPARATE decision from the value)
}

func rdint(b []byte, i int, n uint) (uint64, int) {
	mask := uint64(1)<<n - 1
	v := uint64(b[i]) & mask
	i++
	if v < mask {
		return v, i
	}
	var sh uint
	for {
		x := b[i]
		i++
		v += uint64(x&0x7f) << sh
		sh += 7
		if x&0x80 == 0 {
			break
		}
	}
	return v, i
}

func rdstr(b []byte, i int) (bool, int) {
	h := b[i]&0x80 != 0
	l, j := rdint(b, i, 7)
	return h, j + int(l)
}

func scanReps(b []byte) (out []rep, sizes []uint64) {
	defer func() { recover() }()
	i := 0
	for i < len(b) {
		c := b[i]
		switch {
		case c&0x80 != 0:
			var idx uint64
			idx, i = rdint(b, i, 7)
			out = append(out, rep{kind: "indexed", idx: idx})
		case c&0xc0 == 0x40:
			var idx uint64
			idx, i = rdint(b, i, 6)
			var nh, litName bool
			if idx == 0 {
				litName = true
				nh, i = rdstr(b, i)
			}
			var h bool
			h, i = rdstr(b, i)
			out = append(out, rep{kind: "incr", idx: idx, huff: h, isLit: true, litName: litName, nameHuff: nh})
		case c&0xe0 == 0x20:
			// Dynamic table size update, carries no header field, but it is the clients answer to the HEADER_TABLE_SIZE we advertised
			var sz uint64
			sz, i = rdint(b, i, 5)
			sizes = append(sizes, sz)
		default:
			k := "without"
			if c&0xf0 == 0x10 {
				k = "never"
			}
			var idx uint64
			idx, i = rdint(b, i, 4)
			var nh, litName bool
			if idx == 0 {
				litName = true
				nh, i = rdstr(b, i)
			}
			var h bool
			h, i = rdstr(b, i)
			out = append(out, rep{kind: k, idx: idx, huff: h, isLit: true, litName: litName, nameHuff: nh})
		}
	}
	return out, sizes
}

// frame helpers
func wrFrame(w io.Writer, typ byte, flags byte, sid uint32, payload []byte) {
	h := make([]byte, 9)
	h[0], h[1], h[2] = byte(len(payload)>>16), byte(len(payload)>>8), byte(len(payload))
	h[3], h[4] = typ, flags
	binary.BigEndian.PutUint32(h[5:], sid)
	w.Write(h)
	w.Write(payload)
}

func handle(c net.Conn, tableSize uint32, connID int) {
	defer c.Close()
	ua := ""
	buf := make([]byte, len(preface))
	if _, err := io.ReadFull(c, buf); err != nil || string(buf) != preface {
		return
	}
	// our SETTINGS, advertise HEADER_TABLE_SIZE so the client  signals if it raises its encoder table
	var st []byte
	st = append(st, 0, 1)
	st = binary.BigEndian.AppendUint32(st, tableSize) // HEADER_TABLE_SIZE
	st = append(st, 0, 3)
	st = binary.BigEndian.AppendUint32(st, 100) // MAX_CONCURRENT_STREAMS
	st = append(st, 0, 4)
	st = binary.BigEndian.AppendUint32(st, 1048576) // INITIAL_WINDOW_SIZE, big so flow control is not the limit
	if bigFrames {
		// Advertise a large MAX_FRAME_SIZE. A client that still caps DATA below this is applying its own policy rather than honouring ours
		st = append(st, 0, 5)
		st = binary.BigEndian.AppendUint32(st, 1048576)
	}
	if noRFC7540Pri {
		// RFC 9218 SETTINGS_NO_RFC7540_PRIORITIES, tells the peer not to bother with the 7540 priority signals at all.
		st = append(st, 0, 9)
		st = binary.BigEndian.AppendUint32(st, 1)
	}
	wrFrame(c, 0x4, 0, 0, st)
	// Connection level flow control: SETTINGS_INITIAL_WINDOW_SIZE only covers streams, so without this a large upload stalls at the default 65535
	wrFrame(c, 0x8, 0, 0, []byte{0x3f, 0xff, 0xff, 0xff})

	n := 0
	var pending []byte
	var frag []int
	var pendFlags byte // flags of the HEADERS frame that began a split block
	dec := hpack.NewDecoder(65536, nil)
	dec.SetAllowedMaxDynamicTableSize(65536)
	fpr := newFprint(tableSize)
	lastFP := ""
	hdr := make([]byte, 9)
	for {
		c.SetReadDeadline(time.Now().Add(30 * time.Second))
		if _, err := io.ReadFull(c, hdr); err != nil {
			return
		}
		ln := int(hdr[0])<<16 | int(hdr[1])<<8 | int(hdr[2])
		typ, flags := hdr[3], hdr[4]
		sid := binary.BigEndian.Uint32(hdr[5:]) & 0x7fffffff
		pay := make([]byte, ln)
		if _, err := io.ReadFull(c, pay); err != nil {
			return
		}
		switch typ {
		case 0x4: // SETTINGS
			if flags&0x1 == 0 {
				names := map[uint16]string{1: "HEADER_TABLE_SIZE", 2: "ENABLE_PUSH",
					3: "MAX_CONCURRENT_STREAMS", 4: "INITIAL_WINDOW_SIZE", 5: "MAX_FRAME_SIZE",
					6: "MAX_HEADER_LIST_SIZE", 8: "ENABLE_CONNECT_PROTOCOL", 9: "NO_RFC7540_PRIORITIES"}
				for k := 0; k+6 <= len(pay); k += 6 {
					id := binary.BigEndian.Uint16(pay[k:])
					v := binary.BigEndian.Uint32(pay[k+2:])
					n := names[id]
					if n == "" {
						n = "UNKNOWN"
					}
					fmt.Printf("CONN %d CLIENT-SETTING 0x%x %s = %d\n", connID, id, n, v)
				}
				wrFrame(c, 0x4, 0x1, 0, nil) // ACK
			}
		case 0x6: // PING
			if flags&0x1 == 0 {
				wrFrame(c, 0x6, 0x1, 0, pay)
			}
		case 0x0: // DATA (the clients chosen payload size per frame)
			fmt.Printf("CONN %d DATA stream=%d len=%d flags=0x%02x\n", connID, sid, ln, flags)
			if ln > 0 {
				inc := make([]byte, 4)
				binary.BigEndian.PutUint32(inc, uint32(ln))
				wrFrame(c, 0x8, 0, 0, inc)
				wrFrame(c, 0x8, 0, sid, inc)
			}
		case 0x2: // PRIORITY frame (RFC 7540 only)
			fmt.Printf("CONN %d PRIORITY-FRAME stream=%d len=%d\n", connID, sid, ln)
		case 0x9: // CONTINUATION  (a fragment of a header block too big for one frame)
			frag = append(frag, ln)
			pending = append(pending, pay...)
			if flags&0x4 != 0 { // END_HEADERS: the block is whole again
				fmt.Printf("CONN %d BLOCK-SPLIT stream=%d fragments=%d sizes=%v total=%d\n",
					connID, sid, len(frag), frag, len(pending))
				// Decode it. Skipping a reassembled block would leave our
				// decoder's dynamic table out of step with the client's for
				// every block after it.
				n++
				fmt.Printf("CONN %d REQ %d stream=%d reassembled flags=0x%02x hpack=%s\n",
					connID, n, sid, pendFlags, hex.EncodeToString(pending))
				fpr.observe(pending, pendFlags, dec)
				if cur := fpr.String() + fpr.budgets(); cur != lastFP {
					lastFP = cur
					fpr.report(connID)
				}
				wrFrame(c, 0x1, 0x4, sid, respHdr)
				wrFrame(c, 0x0, 0x1, sid, page)
				pending, frag = nil, nil
			}
		case 0x1: // HEADERS
			block := pay
			if flags&0x20 != 0 && len(block) >= 5 { // PRIORITY flag, strip 5 byte priority field
				block = block[5:]
			}
			if pad := 0; flags&0x8 != 0 && len(block) > 0 { // PADDED
				pad = int(block[0])
				block = block[1:]
				if len(block) >= pad {
					block = block[:len(block)-pad]
				}
			}
			if flags&0x4 == 0 { // no END_HEADERS, CONTINUATION frames follow
				pending = append(pending[:0], block...)
				frag = []int{len(block)}
				pendFlags = flags
				adv := uint32(16384) // the RFC default, unless we advertised otherwise
				if bigFrames {
					adv = 1048576
				}
				fpr.noteSplit(ln, adv)
				fmt.Printf("CONN %d SPLIT-HEAD stream=%d flags=0x%02x payload=%d block=%d frame=%d\n",
					connID, sid, flags, ln, len(block), ln+9)
				continue
			}
			n++
			fmt.Printf("CONN %d REQ %d stream=%d flags=0x%02x hpack=%s\n", connID, n, sid, flags, hex.EncodeToString(block))
			fpr.observe(block, flags, dec)
			if cur := fpr.String() + fpr.budgets(); cur != lastFP {
				lastFP = cur
				fpr.report(connID)
			}
			_ = ua
			if sizeDance && n == 2 {
				var z []byte
				z = append(z, 0, 1)
				z = binary.BigEndian.AppendUint32(z, 0)
				wrFrame(c, 0x4, 0, 0, z) // HEADER_TABLE_SIZE = 0
				var b []byte
				b = append(b, 0, 1)
				b = binary.BigEndian.AppendUint32(b, 8192)
				wrFrame(c, 0x4, 0, 0, b) // ... and back up to 8192
				fmt.Printf("CONN %d SIZE-DANCE sent 0 then 8192\n", connID)
			}
			// minimal response, :status 200 (static idx 8 -> 0x88), then empty DATA w/ END_STREAM
			wrFrame(c, 0x1, 0x4, sid, respHdr)
			wrFrame(c, 0x0, 0x1, sid, page)
		}
	}
}

func main() {
	if len(os.Args) > 2 && (os.Args[1] == "-replay" || os.Args[1] == "-dump") {
		dumpFields = os.Args[1] == "-dump"
		replay(os.Args[2])
		return
	}
	tableSize := uint32(8192)
	addr := ":8443"
	ips := []string{"127.0.0.1"}
	for _, a := range os.Args[1:] {
		if a == "nopri" {
			noRFC7540Pri = true
			continue
		}
		if a == "bigframes" {
			bigFrames = true
			continue
		}
		if a == "sizedance" {
			sizeDance = true
			continue
		}
		if a == "bigtable" {
			tableSizeFlag = 65536
			continue
		}
		if a == "smalltable" {
			tableSizeFlag = 2048
			continue
		}
		if a == "zerotable" {
			tableSizeFlag = 1 // sentinel, 0 means "unset", so use 1 and map below
			continue
		}
		ips = append(ips, a)
	}
	if tableSizeFlag != 0 { // flags are parsed above, so apply after the loop
		tableSize = tableSizeFlag
		if tableSize == 1 {
			tableSize = 0 // advertise HEADER_TABLE_SIZE = 0, no dynamic table at all
		}
	}
	cert := makeCert(ips)
	klw, _ := os.OpenFile("server-keys.log", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: []string{"h2"}, MinVersion: tls.VersionTLS12, KeyLogWriter: klw}
	ln, err := tls.Listen("tcp", addr, cfg)
	if err != nil {
		panic(err)
	}
	fmt.Printf("hpack-server listening on %s (h2, HEADER_TABLE_SIZE=%d); CA at server-ca.crt\n", addr, tableSize)
	connN := 0
	for {
		c, err := ln.Accept()
		if err != nil {
			continue
		}
		connN++
		go handle(c, tableSize, connN)
	}
}
