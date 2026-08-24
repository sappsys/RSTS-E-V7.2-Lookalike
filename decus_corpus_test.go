package rsts

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"unicode"
)

func TestDecusCorpus(t *testing.T) {
	root := filepath.Join("samples", "100,100")
	ents, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range ents {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".BAS") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatal("samples/100,100 has no .BAS files")
	}
	ok := 0
	for _, name := range files {
		src, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		text := unfoldBasicSource(string(src))
		if !looksLikeBasicPlus(text) {
			t.Errorf("%s: not BASIC-PLUS", name)
			continue
		}
		m := NewMachine(IO{})
		if err := m.LoadSource(text, strings.TrimSuffix(name, filepath.Ext(name))); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if _, err := compileProgram(m.Program); err != nil {
			t.Errorf("%s: compile: %v", name, err)
			continue
		}
		ok++
	}
	t.Logf("%d guest BASIC-PLUS programs compiled", ok)
}

func looksLikeBasicPlus(src string) bool {
	n := 0
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(strings.TrimRight(raw, "\r"))
		if line == "" {
			continue
		}
		i := 0
		for i < len(line) && unicode.IsDigit(rune(line[i])) {
			i++
		}
		if i == 0 {
			return false
		}
		n++
		if n >= 3 {
			return true
		}
	}
	return n > 0
}
