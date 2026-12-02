//go:build wasm

package lang

var explicitlySet bool

// WASM is single-threaded: no mutex needed
func setDefaultLang(l lang) {
	defLang = l
	explicitlySet = true
	markPage(l)
}

func getCurrentLang() lang {
	if !explicitlySet {
		setDefaultLang(appLang())
	}
	return defLang
}
