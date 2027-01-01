//go:build js && wasm

package main

import (
	"syscall/js"
)

// main exposes the codec workshop to JavaScript:
// netlabs.tlvEncode(text, mode) / netlabs.tlvDecode(hex)
// netlabs.tftpBuild(reqJSON) / netlabs.tftpParse(hex)
// All calls cross as JSON strings; the pure logic lives in codec.go
// (host-tested by codec_test.go).
func main() {
	netlabs := js.Global().Get("Object").New()
	netlabs.Set("tlvEncode", js.FuncOf(func(this js.Value, args []js.Value) any {
		return TlvEncode(arg(args, 0), arg(args, 1))
	}))
	netlabs.Set("tlvDecode", js.FuncOf(func(this js.Value, args []js.Value) any {
		return TlvDecode(arg(args, 0))
	}))
	netlabs.Set("tftpBuild", js.FuncOf(func(this js.Value, args []js.Value) any {
		return TftpBuild(arg(args, 0))
	}))
	netlabs.Set("tftpParse", js.FuncOf(func(this js.Value, args []js.Value) any {
		return TftpParse(arg(args, 0))
	}))
	js.Global().Set("netlabs", netlabs)

	// signal readiness to app.js
	if cb := js.Global().Get("onNetlabsReady"); cb.Type() == js.TypeFunction {
		cb.Invoke()
	}

	select {}
}

func arg(args []js.Value, i int) string {
	if i < len(args) && args[i].Type() == js.TypeString {
		return args[i].String()
	}
	return ""
}
