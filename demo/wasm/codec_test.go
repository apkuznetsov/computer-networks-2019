package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// Host tests: the exact byte sequences the browser workshop will render,
// produced through the same exported codec methods as in main.wasm.

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("bad JSON %q: %v", s, err)
	}
	return m
}

func TestTlvEncodeString(t *testing.T) {
	m := decode(t, TlvEncode("hi", "string"))
	if got := m["hex"]; got != "02000000026869" {
		t.Fatalf("hex = %v, want 02000000026869", got)
	}
	if got := m["total"].(float64); got != 7 {
		t.Fatalf("total = %v, want 7", got)
	}
	segs := m["segs"].([]any)
	if first := segs[0].(map[string]any)["role"]; first != "type" {
		t.Fatalf("seg0 role = %v, want type", first)
	}
}

func TestTlvEncodeBinary(t *testing.T) {
	m := decode(t, TlvEncode("hi", "binary"))
	if got := m["hex"]; got != "01000000026869" {
		t.Fatalf("hex = %v, want 01000000026869", got)
	}
}

func TestTlvRoundTrip(t *testing.T) {
	enc := decode(t, TlvEncode("payload.png", "string"))
	dec := decode(t, TlvDecode(enc["hex"].(string)))
	if dec["ok"] != true {
		t.Fatalf("decode failed: %v", dec["error"])
	}
	if dec["value"] != "payload.png" || dec["typeName"] != "string" {
		t.Fatalf("round trip mismatch: %v", dec)
	}
	if dec["length"].(float64) != 11 {
		t.Fatalf("length = %v, want 11", dec["length"])
	}
}

func TestTlvDecodeUnknownType(t *testing.T) {
	dec := decode(t, TlvDecode("ff0000000141"))
	if dec["ok"] == true || !strings.Contains(dec["error"].(string), "unknown type 255") {
		t.Fatalf("want unknown type error, got %v", dec)
	}
}

func TestTftpBuildAck(t *testing.T) {
	m := decode(t, TftpBuild(`{"kind":"ack","block":3}`))
	if m["hex"] != "00040003" {
		t.Fatalf("ACK hex = %v, want 00040003", m["hex"])
	}
}

func TestTftpBuildRRQ(t *testing.T) {
	// 0001 "payload.png" 00 "octet" 00
	want := "0001" + hexof("payload.png") + "00" + hexof("octet") + "00"
	m := decode(t, TftpBuild(`{"kind":"rrq","filename":"payload.png"}`))
	if m["hex"] != want {
		t.Fatalf("RRQ hex = %v, want %v", m["hex"], want)
	}
	// role runs: filename then mode, NUL bytes separate them
	segs := m["segs"].([]any)
	if segs[6].(map[string]any)["role"] != "str1" {
		t.Fatalf("seg6 role = %v, want str1", segs[6].(map[string]any)["role"])
	}
	if last := segs[len(segs)-1].(map[string]any)["role"]; last != "nul" {
		t.Fatalf("last seg role = %v, want nul", last)
	}
}

func TestTftpBuildDataTruncation(t *testing.T) {
	long := strings.Repeat("A", 600)
	m := decode(t, TftpBuild(`{"kind":"data","block":0,"payload":"`+long+`"}`))
	if m["total"].(float64) != 4+512 {
		t.Fatalf("DATA total = %v, want 516", m["total"])
	}
	if !strings.Contains(m["note"].(string), "truncated to BlockSize (512 bytes)") {
		t.Fatalf("note = %v, want truncation notice", m["note"])
	}
	if !strings.Contains(m["note"].(string), "block on the wire: 1") {
		t.Fatalf("note = %v, want pre-increment notice", m["note"])
	}
}

func TestTftpBuildErr(t *testing.T) {
	want := "0005" + "0001" + hexof("File not found") + "00"
	m := decode(t, TftpBuild(`{"kind":"err","code":1,"message":"File not found"}`))
	if m["hex"] != want {
		t.Fatalf("ERR hex = %v, want %v", m["hex"], want)
	}
}

func TestTftpParseRoundTrips(t *testing.T) {
	cases := []struct {
		req  string
		kind string
	}{
		{`{"kind":"ack","block":7}`, "ACK"},
		{`{"kind":"rrq","filename":"a.txt","mode":"octet"}`, "RRQ"},
		{`{"kind":"data","block":1,"payload":"chunk"}`, "DATA"},
		{`{"kind":"err","code":2,"message":"denied"}`, "ERROR"},
	}
	for _, c := range cases {
		built := decode(t, TftpBuild(c.req))
		parsed := decode(t, TftpParse(built["hex"].(string)))
		if parsed["ok"] != true {
			t.Fatalf("parse %s: %v", c.kind, parsed["error"])
		}
		if parsed["kind"] != c.kind {
			t.Fatalf("kind = %v, want %s", parsed["kind"], c.kind)
		}
	}

	// field-level checks
	p := decode(t, TftpParse("00017061796c6f61642e706e67006f6374657400"))
	f := p["fields"].(map[string]any)
	if f["filename"] != "payload.png" || f["mode"] != "octet" {
		t.Fatalf("RRQ fields = %v", f)
	}
	p = decode(t, TftpParse("0005000146696c65206e6f7420666f756e6400"))
	f = p["fields"].(map[string]any)
	if f["name"] != "not found" || f["message"] != "File not found" {
		t.Fatalf("ERROR fields = %v", f)
	}
}

func TestTftpParseBadInputs(t *testing.T) {
	if m := decode(t, TftpParse("00")); m["ok"] == true {
		t.Fatal("want error on short buffer")
	}
	if m := decode(t, TftpParse("zz")); m["ok"] == true {
		t.Fatal("want error on non-hex")
	}
	if m := decode(t, TftpParse("0002 00")); m["ok"] == true {
		t.Fatal("want error on WRQ (unsupported)")
	}
}

func hexof(s string) string {
	const digits = "0123456789abcdef"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		b.WriteByte(digits[c>>4])
		b.WriteByte(digits[c&0xf])
	}
	return b.String()
}
