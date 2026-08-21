//go:build js && wasm

// Command wasm exposes the horoofchin engine to the browser.
// It registers globalThis.horoofchin and then blocks forever, because a Go
// wasm module that returns from main has its exported callbacks torn down.
package main

import (
	"syscall/js"

	"github.com/Serajian/horoofchin/horoofchin"
)

func main() {
	js.Global().Set("horoofchin", js.ValueOf(map[string]any{
		"words": js.FuncOf(words),
		"split": js.FuncOf(split),
	}))
	select {}
}

// words takes one string argument and returns a JS array of permutations.
func words(_ js.Value, args []js.Value) any {
	if len(args) == 0 {
		return js.ValueOf([]any{})
	}
	return toJSArray(horoofchin.Words(args[0].String()))
}

// split takes one string argument and returns its characters as a JS array.
func split(_ js.Value, args []js.Value) any {
	if len(args) == 0 {
		return js.ValueOf([]any{})
	}
	return toJSArray(horoofchin.Letters(args[0].String()))
}

func toJSArray(items []string) any {
	out := make([]any, len(items))
	for i, s := range items {
		out[i] = s
	}
	return js.ValueOf(out)
}
