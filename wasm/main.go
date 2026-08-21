//go:build js && wasm

// Command wasm exposes the horoofchin engine to the browser.
// It registers globalThis.horoofchin and then blocks forever, because a Go
// wasm module that returns from main has its exported callbacks torn down.
package main

import (
	"iter"
	"syscall/js"

	"github.com/Serajian/horoofchin/horoofchin"
)

// maxLetters bounds the rack. Beyond twenty letters the arrangement count
// overflows int64, and no game deals a rack that large.
const maxLetters = 20

func main() {
	js.Global().Set("horoofchin", js.ValueOf(map[string]any{
		"maxLetters":  maxLetters,
		"letters":     js.FuncOf(letters),
		"loadWords":   js.FuncOf(loadWords),
		"solve":       js.FuncOf(solve),
		"count":       js.FuncOf(count),
		"arrange":     js.FuncOf(arrange),
		"arrangeMore": js.FuncOf(arrangeMore),
	}))
	select {}
}

// letters splits input into its normalized tiles.
func letters(_ js.Value, args []js.Value) any {
	return toJS(horoofchin.Letters(arg(args, 0)))
}

// loadWords takes the gzipped word list the page fetched and indexes it.
// The browser runs Go on the main thread, so this blocks; the page calls it
// once, after painting a message, rather than paying the cost inside the
// first search.
func loadWords(_ js.Value, args []js.Value) any {
	if len(args) == 0 || args[0].Type() != js.TypeObject {
		return js.ValueOf(map[string]any{"error": "no word list given"})
	}
	gz := make([]byte, args[0].Get("byteLength").Int())
	js.CopyBytesToGo(gz, args[0])
	horoofchin.SetWordList(gz)

	d, err := horoofchin.Default()
	if err != nil {
		return js.ValueOf(map[string]any{"error": err.Error()})
	}
	return js.ValueOf(map[string]any{"words": d.Len()})
}

// solve returns the dictionary words playable from the rack.
func solve(_ js.Value, args []js.Value) any {
	words, err := horoofchin.Solve(arg(args, 0), argInt(args, 1, 3))
	if err != nil {
		return js.ValueOf(map[string]any{"error": err.Error()})
	}
	return js.ValueOf(map[string]any{"words": toJS(words)})
}

// count reports how many arrangements the rack has at or above minLen.
func count(_ js.Value, args []js.Value) any {
	tiles := horoofchin.Letters(arg(args, 0))
	return horoofchin.Count(tiles, argInt(args, 1, 3), len(tiles))
}

// pager holds a partly-consumed arrangement generator so that paging through
// millions of arrangements never builds more than the page on screen.
var pager struct {
	next func() (string, bool)
	stop func()
}

// arrange starts a fresh walk over the rack's arrangements and returns the
// first page. Restarting is always the caller's decision: inferring it from a
// changed rack meant searching the same letters twice silently resumed from
// where the last search stopped.
func arrange(_ js.Value, args []js.Value) any {
	input, minLen, limit := arg(args, 0), argInt(args, 1, 3), argInt(args, 2, 200)
	tiles := horoofchin.Letters(input)

	if pager.stop != nil {
		pager.stop()
	}
	var seq iter.Seq[string] = horoofchin.Arrangements(tiles, minLen, len(tiles))
	pager.next, pager.stop = iter.Pull(seq)

	return page(limit)
}

// arrangeMore continues the walk arrange started.
func arrangeMore(_ js.Value, args []js.Value) any {
	if pager.next == nil {
		return js.ValueOf(map[string]any{"words": js.ValueOf([]any{}), "done": true})
	}
	return page(argInt(args, 0, 200))
}

func page(limit int) any {
	words := make([]any, 0, limit)
	for len(words) < limit {
		word, ok := pager.next()
		if !ok {
			break
		}
		words = append(words, word)
	}
	return js.ValueOf(map[string]any{
		"words": js.ValueOf(words),
		"done":  len(words) < limit,
	})
}

func arg(args []js.Value, i int) string {
	if i >= len(args) || args[i].Type() != js.TypeString {
		return ""
	}
	return args[i].String()
}

func argInt(args []js.Value, i, fallback int) int {
	if i >= len(args) || args[i].Type() != js.TypeNumber {
		return fallback
	}
	return args[i].Int()
}

func toJS(items []string) any {
	out := make([]any, len(items))
	for i, s := range items {
		out[i] = s
	}
	return js.ValueOf(out)
}
