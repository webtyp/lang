//go:build wasm

package lang

import "webtyp.com/js"

// markPage tells the browser the language the page is in (<html lang>), so
// screen readers, spell checking and the browser's own translation offer
// follow the language in effect, not a guess.
func markPage(l lang) {
	doc := js.Global().Get("document")
	if doc.IsUndefined() || doc.IsNull() {
		return
	}
	if root := doc.Get("documentElement"); !root.IsUndefined() && !root.IsNull() {
		root.Set("lang", l.code())
	}
}
