package langc

import (
	"bufio"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"webtyp.com/lang"
	"webtyp.com/msgtype"
)

// strayDicts lists every lang.json of the module at rootDir that is not its
// dictionary: no build reads one (a library has one dictionary, at its root),
// so its texts would be lost without a word. A directory that embeds its own
// lang.json (//go:embed lang.json) reads it on purpose and is not stray, nor is
// config/ (an app's dictionary), a nested module or a skipped directory.
func strayDicts(rootDir, dictPath string) []string {
	var out []string
	_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path == rootDir {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".") || contains(skipDirs, name) || name == "config" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
				return filepath.SkipDir // nested module
			}
			return nil
		}
		if d.Name() != fileName || path == dictPath || embedsDict(filepath.Dir(path)) {
			return nil
		}
		out = append(out, path)
		return nil
	})
	sort.Strings(out)
	return out
}

// embedsDict reports whether a Go file of dir embeds its lang.json.
func embedsDict(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil || !bytes.Contains(src, []byte(fileName)) {
			continue
		}
		sc := bufio.NewScanner(bytes.NewReader(src))
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if strings.HasPrefix(line, "//go:embed") && strings.Contains(line, fileName) {
				return true
			}
		}
	}
	return false
}

// mergeDict copies into dst every value of src that dst lacks, by language:
// a translation dst already has is never overwritten. A language only src
// carries is added.
func mergeDict(dst *langFile, src langFile) {
	for _, code := range src.Languages {
		found := false
		for _, have := range dst.Languages {
			if have == code {
				found = true
				break
			}
		}
		if !found {
			dst.Languages = append(dst.Languages, code)
		}
	}
	n := len(dst.Languages)
	for key, vals := range src.Keys {
		cur := pad(dst.Keys[key], n)
		for i, code := range src.Languages {
			if i >= len(vals) || vals[i] == "" {
				continue
			}
			for j, have := range dst.Languages {
				if have == code && cur[j] == "" {
					cur[j] = vals[i]
				}
			}
		}
		dst.Keys[key] = cur
	}
}

// absorbStrays merges every stray lang.json of rootDir into dict and returns
// their paths, to remove once dict is written. A broken one fails the sync.
func absorbStrays(rootDir string, dict *langFile, dictPath string) ([]string, error) {
	paths := strayDicts(rootDir, dictPath)
	for _, p := range paths {
		d, _, _, err := readDict(p, false)
		if err != nil {
			return nil, err
		}
		mergeDict(dict, d)
	}
	return paths, nil
}

// removeStrays deletes the stray dictionaries already merged and written.
func removeStrays(paths []string) error {
	for _, p := range paths {
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}

// noteStrays says each stray dictionary moved. t.mu must be held.
func (t *Translations) noteStrays(st state, paths []string) {
	for _, p := range paths {
		t.note(msgtype.Warning, p, lang.Text("merged into"), st.path, lang.Text("and removed: no build reads a lang.json outside the module root"))
	}
}
