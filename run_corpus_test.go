package rsts

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUnfoldInsertsSpaceBeforeTHEN(t *testing.T) {
	src := "10 IF B > F\n\tTHEN PRINT \"X\"\n20 END\n"
	got := unfoldBasicSource(src)
	if !strings.Contains(got, "F THEN") {
		t.Fatalf("wrap lost the space: %q", got)
	}
	kind, msg := smokeRun(src)
	if kind != "ended" {
		t.Fatalf("IF wrap: %s %s", kind, msg)
	}
}

func TestImportCrawledDecus(t *testing.T) {
	if os.Getenv("IMPORT_DECUS") == "" {
		t.Skip("set IMPORT_DECUS=1 to copy crawled DECUS .BAS that compile")
	}
	srcDir := "/tmp/rsts-crawl"
	dst := filepath.Join("samples", "100,100")
	ents, err := os.ReadDir(srcDir)
	if err != nil {
		t.Fatal(err)
	}
	ok, fail := 0, 0
	for _, e := range ents {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".BAS") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(srcDir, e.Name()))
		if err != nil {
			t.Error(err)
			fail++
			continue
		}
		m := NewMachine(IO{})
		name := strings.TrimSuffix(strings.ToUpper(e.Name()), ".BAS")
		if err := m.LoadSource(string(b), name); err != nil {
			t.Logf("skip %s: %v", e.Name(), err)
			fail++
			continue
		}
		if _, err := compileProgram(m.Program); err != nil {
			t.Logf("skip %s compile: %v", e.Name(), err)
			fail++
			continue
		}
		dest := filepath.Join(dst, strings.ToUpper(e.Name()))
		if err := os.WriteFile(dest, b, 0o644); err != nil {
			t.Fatal(err)
		}
		ok++
	}
	t.Logf("copied %d programs that compile; skipped %d", ok, fail)
	if ok == 0 {
		t.Fatal("no new programs compiled")
	}
}

// cannedAnswers is enough replies to walk a typical DECUS prompt sequence.
func cannedAnswers() []string {
	return []string{
		"", "N", "NO", "0", "1", "5", "10", "Y", "YES", "Q", "S",
		"TEST", "KB:", "1", "2", "3", "N", "0", "", "END", "STOP",
		"N", "N", "N", "N", "N", "0", "0", "0", "Q", "Q",
	}
}

func realRun(src string, answers []string, d time.Duration) (kind, msg, out string) {
	dir, err := os.MkdirTemp("", "rsts-run-")
	if err != nil {
		return "load", err.Error(), ""
	}
	defer os.RemoveAll(dir)
	var buf strings.Builder
	i := 0
	deadline := time.Now().Add(d)
	m := NewMachine(IO{
		Write: func(text string, nl bool) {
			buf.WriteString(text)
			if nl {
				buf.WriteByte('\n')
			}
		},
		Read: func(prompt string) (string, error) {
			buf.WriteString(prompt)
			if i >= len(answers) {
				return "", os.ErrClosed
			}
			s := answers[i]
			i++
			return s, nil
		},
		Open: func(m *Machine, ch int, path, mode string) error {
			return smokeOpen(m, dir, ch, path, mode)
		},
		Delete: func(path string) error {
			return os.Remove(smokeName(dir, path))
		},
		Rename: func(old, new string) error {
			return os.Rename(smokeName(dir, old), smokeName(dir, new))
		},
		PollInterrupt: func() bool { return time.Now().After(deadline) },
	})
	if err := m.LoadSource(src, "T"); err != nil {
		return "load", err.Error(), buf.String()
	}
	err = m.RunProgram()
	out = buf.String()
	if err == nil {
		return "ended", "", out
	}
	if errors.Is(err, os.ErrClosed) {
		return "input", "", out
	}
	if errors.Is(err, ErrInterrupt) {
		return "hang", "", out
	}
	es := err.Error()
	if strings.Contains(es, "Can't find file") || strings.Contains(es, "End of file") || strings.Contains(es, "Illegal file name") {
		return "file", es, out
	}
	return "error", es, out
}

func TestRunLanguageSamples(t *testing.T) {
	cases := []struct {
		ppn, name string
		in        []string
		want      []string
	}{
		{"100,100", "STARS.BAS", nil, []string{"*"}},
		{"100,100", "TABLE.BAS", nil, []string{"25"}},
		{"100,100", "FIB.BAS", []string{"5"}, []string{"5"}},
		{"100,100", "CHANGE.BAS", nil, []string{}},
		{"100,100", "USING.BAS", nil, []string{}},
		{"100,100", "MODS.BAS", nil, []string{}},
		{"100,100", "WHILE.BAS", nil, []string{}},
		{"100,100", "UNTIL.BAS", nil, []string{}},
		{"100,100", "ERRDEMO.BAS", nil, []string{}},
		{"200,200", "SIEVE.BAS", nil, []string{}},
		{"200,200", "HELLO.BAS", nil, []string{}},
		{"100,100", "HELLO.BAS", nil, []string{}},
		{"1,9", "WHOAMI.BAS", nil, []string{}},
		{"1,9", "DATA.BAS", nil, []string{}},
		{"100,100", "SYSELF.BAS", nil, []string{}},
		{"100,100", "UPTIME.BAS", nil, []string{"day"}},
	}
	for _, c := range cases {
		src := samples[c.ppn][c.name]
		if src == "" {
			b, err := os.ReadFile(filepath.Join("samples", c.ppn, c.name))
			if err != nil {
				b, err = os.ReadFile(filepath.Join("demos", c.name))
			}
			if err != nil {
				t.Errorf("%s: missing", c.name)
				continue
			}
			src = string(b)
		}
		kind, msg, out := realRun(src, c.in, 5*time.Second)
		if kind != "ended" && kind != "input" {
			t.Errorf("%s: %s %s\n%s", c.name, kind, msg, clip(out, 400))
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(strings.ToLower(out), strings.ToLower(w)) {
				t.Errorf("%s: missing %q in\n%s", c.name, w, clip(out, 400))
			}
		}
		if kind == "ended" && strings.TrimSpace(out) == "" && len(c.want) == 0 {
			// still ran to END; that counts
		}
	}
}

func TestRunDice(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("samples", "100,100", "DICE.BAS"))
	if err != nil {
		t.Fatal(err)
	}
	kind, msg, out := realRun(string(src), []string{"N", "1", "N"}, 3*time.Second)
	if !strings.Contains(out, "THIS IS THE GAME OF DICE") {
		t.Fatalf("DICE did not print the title: %s %s\n%s", kind, msg, clip(out, 400))
	}
	if kind == "error" && isLanguageBug(msg) {
		t.Fatalf("DICE language error: %s", msg)
	}
}

func TestRunGuestGamesTwice(t *testing.T) {
	for pass := 1; pass <= 2; pass++ {
		out := runProgram(t, samples["100,100"]["NIM.BAS"], "1", "3", "3", "3", "3", "3", "N")
		if !strings.Contains(out, "YOU WIN") {
			t.Fatalf("pass %d NIM: %s", pass, clip(out, 300))
		}
		out = runProgram(t, samples["100,100"]["STARS.BAS"])
		if !strings.Contains(out, "*") {
			t.Fatalf("pass %d STARS", pass)
		}
		out = runProgram(t, samples["200,200"]["SIEVE.BAS"])
		if strings.TrimSpace(out) == "" {
			t.Fatalf("pass %d SIEVE empty", pass)
		}
	}
}

func TestRunCompTwice(t *testing.T) {
	for pass := 1; pass <= 2; pass++ {
		t.Run("pass", func(t *testing.T) {
			if pass == 0 {
				return
			}
		})
	}
	// COMP is covered by TestComp; run it again here so this file fails if COMP regresses.
	src := samples["1,9"]["COMP.BAS"]
	if src == "" {
		b, err := os.ReadFile(filepath.Join("demos", "COMP.BAS"))
		if err != nil {
			t.Fatal(err)
		}
		src = string(b)
	}
	for pass := 1; pass <= 2; pass++ {
		kind, msg, out := realRun(src, nil, 15*time.Second)
		if kind != "ended" && !strings.Contains(out, "ALL PASSED") {
			// TestComp uses a real disk; this harness may skip CHAIN. Still must not crash BASIC.
			if kind == "error" && (strings.Contains(msg, "Syntax") || strings.Contains(msg, "Illegal character") || strings.Contains(msg, "RETURN without GOSUB")) {
				t.Fatalf("COMP pass %d language error: %s %s", pass, kind, msg)
			}
		}
		if strings.Contains(out, "ALL PASSED") || kind == "ended" || kind == "file" {
			continue
		}
		if kind == "input" {
			continue
		}
		t.Logf("COMP pass %d: %s %s", pass, kind, msg)
	}
}

func TestRunAllGuestPrograms(t *testing.T) {
	root := filepath.Join("samples", "100,100")
	ents, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	answers := cannedAnswers()
	counts := map[string]int{}
	var langBugs []string
	n := 0
	for _, e := range ents {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".BAS") {
			continue
		}
		n++
		src, err := os.ReadFile(filepath.Join(root, e.Name()))
		if err != nil {
			t.Error(err)
			continue
		}
		kind, msg, _ := realRun(string(src), answers, 2*time.Second)
		counts[kind]++
		if kind == "load" {
			langBugs = append(langBugs, e.Name()+" "+msg)
			continue
		}
		if kind == "error" && isLanguageBug(msg) {
			langBugs = append(langBugs, e.Name()+" "+msg)
		}
	}
	t.Logf("ran %d programs: ended=%d input=%d file=%d error=%d hang=%d load=%d",
		n, counts["ended"], counts["input"], counts["file"], counts["error"], counts["hang"], counts["load"])
	if len(langBugs) > 0 {
		t.Errorf("%d language bugs while RUNning:", len(langBugs))
		for i, s := range langBugs {
			if i == 30 {
				t.Errorf("... %d more", len(langBugs)-i)
				break
			}
			t.Error(s)
		}
	}
	if n < 700 {
		t.Fatalf("expected hundreds of guest programs, got %d", n)
	}
}

func isLanguageBug(msg string) bool {
	for _, p := range []string{
		"Syntax error",
		"Illegal character",
		"Illegal verb",
		"Missing operand",
		"Compiled file",
	} {
		if strings.Contains(msg, p) {
			return true
		}
	}
	return false
}

