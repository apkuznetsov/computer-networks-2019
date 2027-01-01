// Package main implements the pure-Go side of the browser workshop.
// Every byte on screen is produced by the same exported codec methods that
// the lab modules (tlv, tftp) use in their own tests — nothing is re-implemented here.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/apkuznetsov/computer-networks-2019/tftp"
	"github.com/apkuznetsov/computer-networks-2019/tlv"
)

// Segment is one byte of a wire buffer with its semantic role, for colouring.
type Segment struct {
	Hex  string `json:"hex"`
	Role string `json:"role"`
}

type encoded struct {
	Hex   string    `json:"hex"`
	Segs  []Segment `json:"segs,omitempty"`
	Total int       `json:"total"`
	Note  string    `json:"note,omitempty"`
}

type tlvDecoded struct {
	Ok        bool   `json:"ok"`
	Error     string `json:"error,omitempty"`
	TypeName  string `json:"typeName,omitempty"`
	TypeByte  string `json:"typeByte,omitempty"`
	Length    uint32 `json:"length,omitempty"`
	Value     string `json:"value,omitempty"`
	IsText    bool   `json:"isText,omitempty"`
	ValueHex  string `json:"valueHex,omitempty"`
	BytesRead int    `json:"bytesRead,omitempty"`
}

type tftpParsed struct {
	Ok     bool              `json:"ok"`
	Error  string            `json:"error,omitempty"`
	Kind   string            `json:"kind,omitempty"`
	Fields map[string]string `json:"fields,omitempty"`
	Segs   []Segment         `json:"segs,omitempty"`
	Hex    string            `json:"hex,omitempty"`
	Note   string            `json:"note,omitempty"`
}

type buildRequest struct {
	Kind     string `json:"kind"`
	Filename string `json:"filename"`
	Mode     string `json:"mode"`
	Block    uint16 `json:"block"`
	Payload  string `json:"payload"`
	Code     uint16 `json:"code"`
	Message  string `json:"message"`
}

type roleFunc func(i int, b byte) string

func segs(p []byte, role roleFunc) []Segment {
	out := make([]Segment, 0, len(p))
	for i, b := range p {
		out = append(out, Segment{Hex: fmt.Sprintf("%02x", b), Role: role(i, b)})
	}
	return out
}

func errNote(err error) string {
	return toJSON(encoded{Note: err.Error()})
}

func encodeResult(p []byte, role roleFunc, note string) string {
	return toJSON(encoded{
		Hex:   hex.EncodeToString(p),
		Segs:  segs(p, role),
		Total: len(p),
		Note:  note,
	})
}

// TlvEncode serialises text as a TLV frame (1-byte type, big-endian uint32
// length, payload) via tlv.String.WriteTo / tlv.Binary.WriteTo.
func TlvEncode(text, mode string) string {
	var buf bytes.Buffer
	if mode == "binary" {
		if _, err := tlv.Binary(text).WriteTo(&buf); err != nil {
			return errNote(err)
		}
	} else {
		if _, err := tlv.String(text).WriteTo(&buf); err != nil {
			return errNote(err)
		}
	}

	role := func(i int, _ byte) string {
		switch {
		case i == 0:
			return "type"
		case i < 5:
			return "len"
		default:
			return "payload"
		}
	}
	return encodeResult(buf.Bytes(), role, "")
}

// TlvDecode parses a TLV frame back using the exported ReadFrom methods,
// mirroring the module's internal decode: the type byte is re-fed to
// ReadFrom via io.MultiReader exactly as decode() does.
func TlvDecode(hexIn string) string {
	raw, err := parseHex(hexIn)
	if err != nil {
		return toJSON(tlvDecoded{Error: err.Error()})
	}
	if len(raw) == 0 {
		return toJSON(tlvDecoded{Error: "empty input"})
	}

	r := bytes.NewReader(raw)
	var typ uint8
	if err := binary.Read(r, binary.BigEndian, &typ); err != nil {
		return toJSON(tlvDecoded{Error: "truncated header"})
	}

	var payload tlv.Payloader
	name := ""
	isText := false
	switch typ {
	case tlv.BinaryType:
		payload = new(tlv.Binary)
		name = "binary"
	case tlv.StringType:
		payload = new(tlv.String)
		name = "string"
		isText = true
	default:
		return toJSON(tlvDecoded{Error: fmt.Sprintf("unknown type %d", typ)})
	}

	n, err := payload.ReadFrom(io.MultiReader(bytes.NewReader([]byte{typ}), r))
	if err != nil {
		if errors.Is(err, tlv.ErrMaxPayloadSize) {
			return toJSON(tlvDecoded{Error: "maximum payload size exceeded"})
		}
		return toJSON(tlvDecoded{Error: err.Error()})
	}

	out := tlvDecoded{
		Ok:        true,
		TypeName:  name,
		TypeByte:  fmt.Sprintf("%02x", typ),
		Length:    uint32(len(payload.Bytes())),
		IsText:    isText,
		Value:     payload.String(),
		ValueHex:  hex.EncodeToString(payload.Bytes()),
		BytesRead: int(n),
	}
	if isText && !printable(out.Value) {
		out.IsText = false
	}
	return toJSON(out)
}

// TftpBuild marshals one TFTP packet via the exported MarshalBinary methods.
func TftpBuild(reqJSON string) string {
	var req buildRequest
	if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
		return errNote(err)
	}

	switch req.Kind {
	case "rrq":
		mode := req.Mode
		if mode == "" {
			mode = "octet"
		}
		q := tftp.ReadReq{Filename: req.Filename, Mode: mode}
		p, err := q.MarshalBinary()
		if err != nil {
			return errNote(err)
		}
		return encodeResult(p, cStringRoles(p, 2, "str1", "str2"), "")
	case "ack":
		p, err := tftp.Ack(req.Block).MarshalBinary()
		if err != nil {
			return errNote(err)
		}
		return encodeResult(p, fixedRoles(2, "op", 2, "block"), "")
	case "data":
		d := &tftp.Data{Block: req.Block, Payload: strings.NewReader(req.Payload)}
		p, err := d.MarshalBinary()
		if err != nil {
			return errNote(err)
		}
		var notes []string
		if len(req.Payload) > tftp.BlockSize {
			notes = append(notes, fmt.Sprintf("payload truncated to BlockSize (%d bytes)", tftp.BlockSize))
		}
		notes = append(notes, fmt.Sprintf("block on the wire: %d (MarshalBinary pre-increments)", d.Block))
		return encodeResult(p, fixedRoles(2, "op", 2, "block", len(p)-4, "payload"), strings.Join(notes, "; "))
	case "err":
		e := tftp.Err{Error: tftp.ErrCode(req.Code), Message: req.Message}
		p, err := e.MarshalBinary()
		if err != nil {
			return errNote(err)
		}
		return encodeResult(p, errRoles(len(p)), "")
	default:
		return errNote(errors.New("unknown packet kind"))
	}
}

// TftpParse parses raw bytes, dispatching on the opcode via the exported
// UnmarshalBinary methods.
func TftpParse(hexIn string) string {
	raw, err := parseHex(hexIn)
	if err != nil {
		return toJSON(tftpParsed{Error: err.Error()})
	}
	if len(raw) < 2 {
		return toJSON(tftpParsed{Error: "need at least 2 bytes"})
	}

	var code tftp.OpCode
	if err := binary.Read(bytes.NewReader(raw[:2]), binary.BigEndian, &code); err != nil {
		return toJSON(tftpParsed{Error: "bad opcode"})
	}

	ok := func(kind string, fields map[string]string, role roleFunc, note string) string {
		return toJSON(tftpParsed{
			Ok: true, Kind: kind, Fields: fields,
			Segs: segs(raw, role), Hex: hex.EncodeToString(raw), Note: note,
		})
	}

	switch code {
	case tftp.OpRRQ:
		var q tftp.ReadReq
		if err := q.UnmarshalBinary(raw); err != nil {
			return toJSON(tftpParsed{Error: err.Error()})
		}
		return ok("RRQ", map[string]string{"filename": q.Filename, "mode": q.Mode},
			cStringRoles(raw, 2, "str1", "str2"), "")
	case tftp.OpAck:
		var a tftp.Ack
		if err := a.UnmarshalBinary(raw); err != nil {
			return toJSON(tftpParsed{Error: err.Error()})
		}
		if len(raw) > 4 {
			return toJSON(tftpParsed{Error: fmt.Sprintf("ACK is 4 bytes, got %d", len(raw))})
		}
		return ok("ACK", map[string]string{"block": fmt.Sprint(uint16(a))},
			fixedRoles(2, "op", 2, "block"), "")
	case tftp.OpData:
		var d tftp.Data
		if err := d.UnmarshalBinary(raw); err != nil {
			return toJSON(tftpParsed{Error: err.Error()})
		}
		body, err := io.ReadAll(d.Payload)
		if err != nil {
			return toJSON(tftpParsed{Error: err.Error()})
		}
		note := ""
		if len(body) == tftp.BlockSize {
			note = "full block: more packets follow"
		}
		return ok("DATA", map[string]string{
			"block":   fmt.Sprint(d.Block),
			"bytes":   fmt.Sprint(len(body)),
			"payload": displayBytes(body),
		}, fixedRoles(2, "op", 2, "block", len(raw)-4, "payload"), note)
	case tftp.OpErr:
		var e tftp.Err
		if err := e.UnmarshalBinary(raw); err != nil {
			return toJSON(tftpParsed{Error: err.Error()})
		}
		return ok("ERROR", map[string]string{
			"code":    fmt.Sprint(uint16(e.Error)),
			"name":    errCodeName(e.Error),
			"message": e.Message,
		}, errRoles(len(raw)), "")
	default:
		return toJSON(tftpParsed{Error: fmt.Sprintf("unsupported opcode %d", uint16(code))})
	}
}

// fixedRoles returns a role function with byte-run labels: (len,role) pairs.
func fixedRoles(pairs ...any) roleFunc {
	type run struct {
		from, to int
		role     string
	}
	var runs []run
	i := 0
	for k := 0; k+2 < len(pairs); k += 2 {
		n, _ := pairs[k].(int)
		role, _ := pairs[k+1].(string)
		runs = append(runs, run{from: i, to: i + n, role: role})
		i += n
	}
	return func(idx int, _ byte) string {
		for _, r := range runs {
			if idx < r.to {
				return r.role
			}
		}
		return "rest"
	}
}

// cStringRoles labels [opcode][NUL string][NUL string]: bytes after off are
// str1 until the first NUL (NUL included), then str2 (its NUL included).
func cStringRoles(p []byte, off int, first, second string) roleFunc {
	end1 := len(p)
	for i := off; i < len(p); i++ {
		if p[i] == 0 {
			end1 = i + 1
			break
		}
	}
	return func(i int, b byte) string {
		switch {
		case i < off:
			return "op"
		case b == 0:
			return "nul"
		case i < end1:
			return first
		default:
			return second
		}
	}
}

// errRoles labels [op][code][message+NUL].
func errRoles(total int) roleFunc {
	return func(i int, b byte) string {
		switch {
		case i < 2:
			return "op"
		case i < 4:
			return "errcode"
		case b == 0:
			return "nul"
		default:
			return "message"
		}
	}
}

func errCodeName(c tftp.ErrCode) string {
	switch c {
	case tftp.ErrNotFound:
		return "not found"
	case tftp.ErrAccessViolation:
		return "access violation"
	case tftp.ErrDiskFull:
		return "disk full"
	case tftp.ErrIllegalOp:
		return "illegal operation"
	case tftp.ErrUnknownID:
		return "unknown id"
	case tftp.ErrFileExists:
		return "file exists"
	case tftp.ErrNoUser:
		return "no such user"
	default:
		return "not defined"
	}
}

func parseHex(s string) ([]byte, error) {
	s = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' || r == ':' {
			return -1
		}
		return r
	}, s)
	if len(s)%2 != 0 {
		return nil, errors.New("odd number of hex digits")
	}
	return hex.DecodeString(s)
}

func printable(s string) bool {
	for _, r := range s {
		if r < 0x20 && r != '\n' && r != '\t' && r != '\r' {
			return false
		}
		if r > 0x7e && r < 0xa0 {
			return false
		}
	}
	return true
}

func displayBytes(b []byte) string {
	if printable(string(b)) && len(b) <= 256 {
		return string(b)
	}
	if len(b) > 64 {
		return hex.EncodeToString(b[:64]) + "…"
	}
	return hex.EncodeToString(b)
}

func toJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf(`{"error":%q}`, err.Error())
	}
	return string(data)
}
