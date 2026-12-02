package lang

import "webtyp.com/fmt"

// MetaName is the <meta name="..."> emitted by sitec pointing to the external dictionary JSON file.
const MetaName = "webtyp-lang"

// GlobalDictKey is the globalThis property where the page bootstrap stores the parsed dictionary JSON
// before starting the WASM binary.
const GlobalDictKey = "__webtypLang"

// Private global configuration
var defLang lang = EN

// Language enumeration for supported languages
type lang uint8

// String devuelve el nombre del lenguaje como string (ej: EN => "EN")
func (l lang) String() string {
	switch l {
	case EN:
		return "EN"
	case ES:
		return "ES"
	case ZH:
		return "ZH"
	case HI:
		return "HI"
	case AR:
		return "AR"
	case PT:
		return "PT"
	case FR:
		return "FR"
	case DE:
		return "DE"
	case RU:
		return "RU"
	default:
		return "EN" // fallback
	}
}

const (
	// Group 1: Core Essential Languages (Maximum Global Reach)
	EN lang = iota // 0 - English (default)
	ES             // 1 - Spanish
	ZH             // 2 - Chinese
	HI             // 3 - Hindi
	AR             // 4 - Arabic

	// Group 2: Extended Reach Languages (Europe & Americas)
	PT // 5 - Portuguese
	FR // 6 - French
	DE // 7 - German
	RU // 8 - Russian
)

// Supported returns the language codes lang can show, in the order offered
// to people: "en", "es", "zh", "hi", "ar", "pt", "fr", "de", "ru".
func Supported() []string {
	return []string{"en", "es", "zh", "hi", "ar", "pt", "fr", "de", "ru"}
}

// Offered returns the languages this page offers people, as lowercase codes:
// the dictionary's default first, then the other languages it translates, and
// English, which every key already is. Without a dictionary it is only "en":
// a language picker with one language has nothing to offer.
// Supported() is every language lang knows; Offered() is the ones this page has.
func Offered() []string {
	loadFromPage()
	out := make([]string, 0, len(pageLangs)+2)
	add := func(l lang) {
		code := l.code()
		for _, c := range out {
			if c == code {
				return
			}
		}
		out = append(out, code)
	}
	if pageSet {
		add(pageDef)
	}
	for _, l := range pageLangs {
		add(l)
	}
	add(EN)
	return out
}

// NativeName returns a language's name written in that language ("es" →
// "Español"), the way a person looks for their own language in a list. A code
// lang does not know is returned as it is, like an untranslated key.
func NativeName(code string) string {
	l, ok := mapLangCode(code)
	if !ok {
		return code
	}
	switch l {
	case ES:
		return "Español"
	case ZH:
		return "中文"
	case HI:
		return "हिन्दी"
	case AR:
		return "العربية"
	case PT:
		return "Português"
	case FR:
		return "Français"
	case DE:
		return "Deutsch"
	case RU:
		return "Русский"
	default:
		return "English"
	}
}

// code is the lowercase code of l, as Offered and Supported spell it.
func (l lang) code() string { return fmt.Convert(l.String()).ToLower().String() }

// isOffered reports whether this page offers l (see Offered).
func isOffered(l lang) bool {
	if l == EN || (pageSet && l == pageDef) {
		return true
	}
	for _, pl := range pageLangs {
		if pl == l {
			return true
		}
	}
	return false
}

// ChooseLanguage switches to code, one of Offered(), from now on. It keeps
// nothing and draws nothing again: who remembers a person's choice is
// webtyp.com/preferences (preferences.Language), and the app shell calls this
// before drawing the page.
//
//	err := lang.ChooseLanguage("en")
func ChooseLanguage(code string) error {
	l, ok := mapLangCode(code)
	if !ok || !isOffered(l) {
		return fmt.Err("language", "not", "offered:", code)
	}
	setDefaultLang(l)
	return nil
}

// appLang is the language without a choice. An app that declared a default
// gets it: it declared who it is for, and on a shared device the browser's
// language says how the machine was bought, not what the person wants.
// Without a declared default (a backend tool, a bare page) the first of the
// system's languages this page offers decides, else the dictionary's own.
func appLang() lang {
	loadFromPage()
	if defaultDeclared {
		return pageDef
	}
	for _, l := range systemLangs() {
		if !pageSet || isOffered(l) {
			return l
		}
	}
	if pageSet {
		return pageDef
	}
	return EN
}

// Current returns the active output language code ("EN", "ES", …) without
// changing it. Use it to read the language; OutLang() with no arguments
// re-detects and sets it.
func Current() string { return getCurrentLang().String() }

// OutLang sets and returns the current output language as a string.
func OutLang(l ...any) string {
	if len(l) == 0 {
		l := appLang()
		setDefaultLang(l)
		return l.String()
	}

	var newLang lang
	switch v := l[0].(type) {
	case lang:
		newLang = v
	case string:
		newLang = langParser(v)
	default:
		return getCurrentLang().String()
	}

	setDefaultLang(newLang)
	return newLang.String()
}

// langParser returns the first language found in langStrings, or EN.
func langParser(langStrings ...string) lang {
	if found := parseLangs(langStrings...); len(found) > 0 {
		return found[0]
	}
	return EN
}

// parseLangs maps locale strings ("es-CL", "en_US.UTF-8") to languages, in
// order, skipping the empty and the unknown.
func parseLangs(langStrings ...string) []lang {
	var found []lang
	for _, langStr := range langStrings {
		if langStr == "" {
			continue
		}
		parts := fmt.Split(langStr, ".")
		code := parts[0]
		parts = fmt.Split(code, "_")
		code = parts[0]
		parts = fmt.Split(code, "-")
		code = parts[0]
		if code == "" {
			continue
		}
		if l, ok := mapLangCode(code); ok {
			found = append(found, l)
		}
	}
	return found
}

func mapLangCode(strVal string) (lang, bool) {
	// Use fmt.Convert(s).ToLower().String() instead of c.changeCase
	code := fmt.Convert(strVal).ToLower().String()
	switch code {
	case "en":
		return EN, true
	case "es":
		return ES, true
	case "zh":
		return ZH, true
	case "hi":
		return HI, true
	case "ar":
		return AR, true
	case "pt":
		return PT, true
	case "fr":
		return FR, true
	case "de":
		return DE, true
	case "ru":
		return RU, true
	}
	return EN, false
}
