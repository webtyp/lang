//go:build wasm

package lang

import (
	"webtyp.com/js"
)

// systemLangs reads the browser's languages in the person's order of
// preference (navigator.languages), then navigator.language.
func systemLangs() []lang {
	navigator := js.Global().Get("navigator")
	if navigator.IsUndefined() || navigator.IsNull() {
		return nil
	}
	var raw []string
	if list := navigator.Get("languages"); !list.IsUndefined() && !list.IsNull() {
		for i := 0; i < list.Length(); i++ {
			raw = append(raw, list.Index(i).String())
		}
	}
	if one := navigator.Get("language"); !one.IsUndefined() && !one.IsNull() {
		raw = append(raw, one.String())
	}
	return parseLangs(raw...)
}
