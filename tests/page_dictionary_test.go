//go:build wasm

package lang_test

import (
	"webtyp.com/js"
	"testing"

	"webtyp.com/fmt"
	"webtyp.com/lang"
)

func TestMain(m *testing.M) {
	// A lookup before the page carries the dictionary (as a package init or
	// a consumer's TestMain may do) must not disable translations for good.
	_ = lang.Translate("Delete").String()

	payload := `{"default":"es","languages":["es","fr"],"keys":{"Delete":["Eliminar","Supprimer"],"This":["Este","Ce"],"action":["acción","action"],"Pick a conversation":["Elige una conversación","Choisissez une conversation"],"name":["nombre","nom"],"Name":["Nombre","Nom"],"Prefix":["Prefijo","Préfixe"],"prefix":["prefijo","préfixe"],"Price":["Precio","Prix"],"price":["precio","prix"],"required":["requerido","requis"],"Send":["",""]}}`
	parsed := js.Global().Get("JSON").Call("parse", payload)
	js.Global().Set(lang.GlobalDictKey, parsed)

	m.Run()
}

func TestPageDictionaryLoading(t *testing.T) {
	// A dictionary may hold the same word twice, differing only in case: a field Label ("Prefix")
	// and an args field Name ("prefix"). The exact key must win; the case-insensitive search used
	// to return whichever of the two it reached first.
	t.Run("exact case wins over a key differing only in case", func(t *testing.T) {
		cases := [][2]string{{"Prefix", "Prefijo"}, {"prefix", "prefijo"}, {"Name", "Nombre"}, {"name", "nombre"}, {"Price", "Precio"}, {"price", "precio"}}
		for _, c := range cases {
			if got := lang.Translate("es", c[0]).String(); got != c[1] {
				t.Errorf("Translate(%q) = %q, want %q", c[0], got, c[1])
			}
		}
	})

	t.Run("a key that exists only in another case still matches", func(t *testing.T) {
		if got := lang.Translate("es", "DELETE").String(); got != "Eliminar" {
			t.Errorf("Translate(DELETE) = %q, want Eliminar", got)
		}
	})

	t.Run("basic lookup in ES", func(t *testing.T) {
		got := lang.Translate("es", "Delete").String()
		if got != "Eliminar" {
			t.Errorf("expected 'Eliminar', got %q", got)
		}
	})

	t.Run("lang.Text lookup in ES", func(t *testing.T) {
		got := lang.Translate("es", lang.Text("Delete")).String()
		if got != "Eliminar" {
			t.Errorf("expected 'Eliminar', got %q", got)
		}
	})

	t.Run("separate arguments are separate keys", func(t *testing.T) {
		got := lang.Translate("es", "This", "action").String()
		if got != "Este acción" {
			t.Errorf("expected 'Este acción', got %q", got)
		}
	})

	t.Run("empty slot passes through as English", func(t *testing.T) {
		if got := lang.Translate("es", "Send").String(); got != "Send" {
			t.Errorf("expected 'Send', got %q", got)
		}
	})

	t.Run("unit phrase lookup", func(t *testing.T) {
		got := lang.Translate("es", "Pick a conversation").String()
		if got != "Elige una conversación" {
			t.Errorf("expected 'Elige una conversación', got %q", got)
		}
	})

	t.Run("no key returns English", func(t *testing.T) {
		got := lang.Translate("es", "Pick a chat").String()
		if got != "Pick a chat" {
			t.Errorf("expected 'Pick a chat', got %q", got)
		}
	})

	t.Run("fmt.Err translates correctly", func(t *testing.T) {
		lang.OutLang("es")
		err := fmt.Err("name", "required").Error()
		if err != "nombre requerido" {
			t.Errorf("expected 'nombre requerido', got %q", err)
		}
	})

	// The app's default decides while nobody chose: the browser's language
	// does not (P5 of LANGUAGE_SWITCHER).
	t.Run("the page opens in the app default, whatever the browser says", func(t *testing.T) {
		if got := lang.OutLang(); got != "ES" {
			t.Errorf("OutLang() = %q, want the app default ES", got)
		}
		if got := js.Global().Get("document").Get("documentElement").Get("lang").String(); got != "es" {
			t.Errorf("<html lang> = %q, want es: the browser must know the page language", got)
		}
	})
}

// The page offers its default first, its other languages, then English; the
// app shell switches to a person's choice only among those.
func TestOfferedAndChooseLanguage(t *testing.T) {
	got, want := lang.Offered(), []string{"es", "fr", "en"}
	if len(got) != len(want) {
		t.Fatalf("Offered() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Offered()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	defer lang.OutLang("es") // leave the default for the other tests

	if err := lang.ChooseLanguage("fr"); err != nil {
		t.Fatal(err)
	}
	if got := lang.Current(); got != "FR" {
		t.Fatalf("ChooseLanguage(fr): Current() = %s, want FR", got)
	}
	if got := js.Global().Get("document").Get("documentElement").Get("lang").String(); got != "fr" {
		t.Fatalf("<html lang> = %q, want fr", got)
	}
	if err := lang.ChooseLanguage("de"); err == nil {
		t.Fatal("ChooseLanguage must refuse a language the page does not offer")
	}
	if got := lang.Current(); got != "FR" {
		t.Fatalf("a refused language changes nothing: Current() = %s, want FR", got)
	}
}
