//go:build !wasm

package lang_test

import (
	"os"
	"path/filepath"
	"testing"

	"webtyp.com/lang/langc"
)

// A library with a lang.json in a sub-package (no build reads it) and another
// that a package embeds on purpose.
func strayLibrary(t *testing.T) (string, fakeModules) {
	lib := filepath.Join(t.TempDir(), "lib")
	write(t, filepath.Join(lib, "go.mod"), "module example.com/lib\nrequire webtyp.com/lang v0.0.0\n")
	write(t, filepath.Join(lib, "lang.json"), `{"languages":["es"],"keys":{"Save":["Guardar"],"Close":[""]}}`)
	write(t, filepath.Join(lib, "lib.go"), "package lib\nimport tr \"webtyp.com/lang\"\nvar _ = tr.Text(\"Save\")\n")
	write(t, filepath.Join(lib, "sub", "lang.json"), `{"languages":["es"],"keys":{"Save":["Grabar"],"Close":["Cerrar"],"Delete":["Borrar"]}}`)
	write(t, filepath.Join(lib, "sub", "sub.go"), "package sub\nimport tr \"webtyp.com/lang\"\nvar _ = tr.Text(\"Delete\")\n")
	write(t, filepath.Join(lib, "own", "lang.json"), `{"languages":["es"],"keys":{"Mine":["Mío"]}}`)
	write(t, filepath.Join(lib, "own", "own.go"), "package own\nimport _ \"embed\"\n//go:embed lang.json\nvar Dict []byte\n")
	return lib, fakeModules{{Path: "example.com/lib", Dir: lib, LocalDir: lib, IsMain: true}}
}

func TestSync_StrayLangJSONMovesToTheRoot(t *testing.T) {
	lib, mods := strayLibrary(t)
	if err := langc.New(mods, nil).SyncTranslations(lib); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(lib, "sub", "lang.json")); !os.IsNotExist(err) {
		t.Errorf("sub/lang.json must be removed after the merge (stat err=%v)", err)
	}
	if _, err := os.Stat(filepath.Join(lib, "own", "lang.json")); err != nil {
		t.Errorf("an embedded lang.json is read on purpose and must stay: %v", err)
	}
	d, _ := readDict(t, filepath.Join(lib, "lang.json"))
	es := func(key string) string {
		for i, c := range d.Languages {
			if c == "es" && i < len(d.Keys[key]) {
				return d.Keys[key][i]
			}
		}
		return ""
	}
	if got := es("Save"); got != "Guardar" {
		t.Errorf("Save = %q, a translation the root has is never overwritten", got)
	}
	if got := es("Close"); got != "Cerrar" {
		t.Errorf("Close = %q, an empty root value takes the stray one", got)
	}
	if got := es("Delete"); got != "Borrar" {
		t.Errorf("Delete = %q, a key only the stray file had moves to the root", got)
	}
	if _, ok := d.Keys["Mine"]; ok {
		t.Error("an embedded dictionary's keys are not merged")
	}
}
