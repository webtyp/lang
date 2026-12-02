//go:build !wasm

// Package offered_test runs in its own binary: lang.Load accumulates, and the
// first dictionary's default wins for the whole process.
package offered_test

import (
	"slices"
	"testing"

	"webtyp.com/lang"
)

func TestOffered_WithoutDictionaryIsOnlyEnglish(t *testing.T) {
	if got := lang.Offered(); !slices.Equal(got, []string{"en"}) {
		t.Fatalf("Offered() without a dictionary = %v, want [en]", got)
	}
}

// An app that declares only Spanish still offers English: every key is the
// English text. The default comes first.
func TestOffered_DefaultFirstThenDictionaryThenEnglish(t *testing.T) {
	if err := lang.Load([]byte(`{"default":"fr","languages":["es","fr"],"keys":{}}`)); err != nil {
		t.Fatal(err)
	}
	if got, want := lang.Offered(), []string{"fr", "es", "en"}; !slices.Equal(got, want) {
		t.Fatalf("Offered() = %v, want %v", got, want)
	}
	if got := lang.Supported(); len(got) != 9 {
		t.Fatalf("Supported() must stay every language lang knows, got %v", got)
	}
}

// With a dictionary the app's default decides, whatever the system's
// language: the app declared who it is for (P5 of LANGUAGE_SWITCHER).
func TestOutLang_AppDefaultWinsOverSystem(t *testing.T) {
	t.Setenv("LANGUAGE", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	for _, system := range []string{"es_CL.UTF-8", "de_DE.UTF-8", "en_US.UTF-8"} {
		t.Setenv("LANG", system)
		if got := lang.OutLang(); got != "FR" {
			t.Errorf("system %s → %s, want the app default FR", system, got)
		}
	}
}

func TestNativeName(t *testing.T) {
	for code, want := range map[string]string{"es": "Español", "en": "English", "fr": "Français", "zh": "中文", "xx": "xx"} {
		if got := lang.NativeName(code); got != want {
			t.Errorf("NativeName(%q) = %q, want %q", code, got, want)
		}
	}
}
