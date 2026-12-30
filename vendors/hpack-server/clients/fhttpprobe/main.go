// fhttp (github.com/bogdanfinn/fhttp) over HTTP/2.
//
// fhttp vendors its own http2 and hpack rather than using golang.org/x/net, and
// that vendored encoder is what this measures. It is a separate Go module on
// purpose: the server itself depends on nothing but x/net, and a probe for a
// third-party client should not change that.
//
// PseudoHeaderOrder has to be set explicitly. In fhttp v0.6.8, http2/transport.go
// does this:
//
//	pHeaderOrder, ok := req.Header[http.PHeaderOrderKey]
//	if !ok {
//		pHeaderOrder = cc.t.PseudoHeaderOrder
//		ok = true
//	}
//
// so with neither set, ok is forced true with a nil order, the loop over it runs
// zero times, and the else branch that emits :authority/:method/:path/:scheme is
// unreachable. The request then goes out with NO pseudo-headers, which RFC 9113
// 8.3 makes malformed. This server is lenient and answers it; a real origin would
// not. The order used below is the one that dead else branch intended, so this
// stays as close to "out of the box" as a valid request can get.
//
// HeaderOrderKey is deliberately left unset: ordering is not one of the axes.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"

	http "github.com/bogdanfinn/fhttp"
	tls "github.com/bogdanfinn/utls"
)

func main() {
	tr := &http.Transport{
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true, NextProtos: []string{"h2"}},
		ForceAttemptHTTP2: true,
		PseudoHeaderOrder: []string{":authority", ":method", ":path", ":scheme"},
	}
	c := &http.Client{Transport: tr}
	server := os.Getenv("SERVER_URL")
	if server == "" {
		server = "https://127.0.0.1:8443"
	}
	huff, auth := "{}{}{}{}{}{}", "Bearer servertoken123"
	short, long := "a=1", "r=012345678901234567"
	seq := []struct {
		m, p string
		h    map[string]string
	}{
		{"GET", "/p/probe", nil}, {"GET", "/", nil},
		{"PUT", "/v/PUT", nil}, {"PUT", "/r/1", nil}, {"PUT", "/r/2", nil},
		{"GET", "/a/1", map[string]string{"authorization": auth}},
		{"GET", "/a/2", map[string]string{"authorization": auth}},
		{"GET", "/h/1", map[string]string{"x-server-huff": huff}},
		{"GET", "/h/2", map[string]string{"x-server-huff": huff}},
		{"GET", "/k/1", map[string]string{"cookie": short}},
		{"GET", "/k/2", map[string]string{"cookie": short}},
		{"GET", "/k/3", map[string]string{"cookie": long}},
		{"GET", "/k/4", map[string]string{"cookie": long}},
		{"GET", "/n/1", map[string]string{"x-^^^^^^^^": "v"}},
		{"GET", "/n/2", map[string]string{"x-^^^^^^^^": "v"}},
	}
	pad := map[string]string{}
	const cs = "abcdefghijklmnopqrstuvwxyz0123456789"
	for i := 0; i < 40; i++ {
		b := make([]byte, 1000)
		for j := range b {
			b[j] = cs[(i*7919+j*31)%36]
		}
		pad[fmt.Sprintf("x-pad-%d", i)] = string(b)
	}
	seq = append(seq, struct {
		m, p string
		h    map[string]string
	}{"GET", "/bigheaders", pad})
	n := 0
	for _, s := range seq {
		req, _ := http.NewRequest(s.m, server+s.p, nil)
		for k, v := range s.h {
			req.Header.Set(k, v)
		}
		resp, err := c.Do(req)
		if err != nil {
			fmt.Println("  err", s.p, err)
			continue
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		n++
	}
	// DATA frame size. Last, on a warm connection: a client only honours our
	// MAX_FRAME_SIZE once our SETTINGS have been processed, so an upload issued
	// as the FIRST request on a connection reads as the 16384 default instead.
	if r, err := c.Post(server+"/upload", "application/octet-stream",
		bytes.NewReader(bytes.Repeat([]byte("x"), 400000))); err != nil {
		fmt.Println("  upload err:", err)
	} else {
		io.Copy(io.Discard, r.Body)
		r.Body.Close()
	}
	fmt.Println("FHTTP done:", n, "requests")
}
