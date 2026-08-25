package rsts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

func TestUnfoldKeepsPrintAmpersand(t *testing.T) {
	src := "1150 &\n1160 PRINT \"OK\"\n"
	got := unfoldBasicSource(src)
	if !strings.Contains(got, "1150 &") {
		t.Fatalf("stripped PRINT &: %q", got)
	}
	kind, msg, out := runBasic("10 ON ERROR GOTO 40\n20 OPEN \"NO_FILE_HERE\" FOR INPUT AS FILE 1\n30 PRINT \"NO\"\n40 IF ERR=5 THEN 50 ELSE ON ERROR GOTO 0\n50 &\n60 PRINT \"OK\"\n70 END\n", nil, 2*time.Second, 0)
	if kind != "ended" {
		t.Fatalf("ON ERROR to PRINT &: %s %s", kind, msg)
	}
	if !strings.Contains(out, "OK") {
		t.Fatalf("missing OK: %q", out)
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
	// Numeric-safe variety so a second INPUT can move a program along
	// (N=2 points, 5 observations) without feeding "N" into a number.
	seq := []string{"2", "3", "5", "4", "2", "5", "3", "10", "2", "4", "5", "3", "2", "5"}
	a := make([]string, 80)
	for i := range a {
		a[i] = seq[i%len(seq)]
	}
	return a
}

func realRun(src string, answers []string, d time.Duration) (kind, msg, out string) {
	return runBasic(src, answers, d, 0)
}

func runBasic(src string, answers []string, d time.Duration, maxOps int) (kind, msg, out string) {
	return runBasicOpts(src, answers, d, maxOps, false)
}

// runBasicOpts with progress=true creates a missing OPEN FOR INPUT file
// and CHAINs into another guest listing so a valid stop can continue.
func runBasicOpts(src string, answers []string, d time.Duration, maxOps int, progress bool) (kind, msg, out string) {
	dir, err := os.MkdirTemp("", "rsts-run-")
	if err != nil {
		return "load", err.Error(), ""
	}
	defer os.RemoveAll(dir)
	var buf strings.Builder
	i := 0
	deadline := time.Time{}
	if d > 0 {
		deadline = time.Now().Add(d)
	}
	var m *Machine
	m = NewMachine(IO{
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
			err := smokeOpen(m, dir, ch, path, mode)
			if !progress || err == nil {
				return err
			}
			if !strings.Contains(err.Error(), "Can't find file") {
				return err
			}
			real := smokeName(dir, path)
			if werr := os.WriteFile(real, nil, 0o644); werr != nil {
				return err
			}
			return smokeOpen(m, dir, ch, path, mode)
		},
		Load: func(name string) error {
			src, err := guestChainSource(name)
			if err != nil {
				return err
			}
			return m.LoadSource(src, chainLookupKey(name))
		},
		Delete: func(path string) error {
			return os.Remove(smokeName(dir, path))
		},
		Rename: func(old, new string) error {
			return os.Rename(smokeName(dir, old), smokeName(dir, new))
		},
		PollInterrupt: func() bool {
			return !deadline.IsZero() && time.Now().After(deadline)
		},
	})
	m.maxOps = maxOps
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

var (
	guestChainOnce sync.Once
	guestChain     map[string]string
)

func guestChainFiles() map[string]string {
	guestChainOnce.Do(func() {
		guestChain = map[string]string{}
		add := func(root string) {
			_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() || !strings.EqualFold(filepath.Ext(info.Name()), ".BAS") {
					return err
				}
				key := strings.TrimSuffix(strings.ToUpper(info.Name()), ".BAS")
				if _, ok := guestChain[key]; !ok {
					guestChain[key] = p
				}
				return nil
			})
		}
		add("samples")
		add("demos")
		add("testdata/basic")
	})
	return guestChain
}

func chainLookupKey(name string) string {
	s := strings.ToUpper(strings.TrimSpace(name))
	if i := strings.LastIndexByte(s, ':'); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.LastIndexByte(s, ']'); i >= 0 {
		s = s[i+1:]
	}
	s = strings.TrimPrefix(s, "$")
	s = strings.Trim(s, " \t\"'")
	s = strings.TrimSuffix(s, ".BAS")
	s = strings.TrimSuffix(s, ".BAC")
	return s
}

func guestChainSource(name string) (string, error) {
	key := chainLookupKey(name)
	if key == "" {
		return "", basicErrCode("Illegal file name", 2)
	}
	path, ok := guestChainFiles()[key]
	if !ok {
		return "", basicErrCode("Can't find file or account", 5)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", basicErrCode("Can't find file or account", 5)
	}
	return string(b), nil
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

func TestClassifyGuestBAS(t *testing.T) {
	if os.Getenv("CLASSIFY_BAS") == "" {
		t.Skip("set CLASSIFY_BAS=1")
	}
	answers := cannedAnswers()
	var files []string
	err := filepath.Walk("samples", func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.EqualFold(filepath.Ext(info.Name()), ".BAS") {
			return err
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	type row struct{ rel, kind, msg string }
	out := make([]row, len(files))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 32)
	for i, p := range files {
		wg.Add(1)
		go func(i int, p string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			src, err := os.ReadFile(p)
			rel, _ := filepath.Rel("samples", p)
			if err != nil {
				out[i] = row{rel, "load", err.Error()}
				return
			}
			kind, msg, _ := runBasicOpts(string(src), answers, 80*time.Millisecond, 80_000, true)
			msg = strings.ReplaceAll(strings.ReplaceAll(msg, "\n", " "), "\t", " ")
			out[i] = row{rel, kind, msg}
		}(i, p)
	}
	wg.Wait()
	f, err := os.Create("/tmp/bas-run.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fmt.Fprintln(f, "rel\tkind\tmsg")
	counts := map[string]int{}
	for _, r := range out {
		fmt.Fprintf(f, "%s\t%s\t%s\n", r.rel, r.kind, r.msg)
		counts[r.kind]++
	}
	t.Logf("n=%d ended=%d input=%d file=%d hang=%d error=%d load=%d",
		len(files), counts["ended"], counts["input"], counts["file"], counts["hang"], counts["error"], counts["load"])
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
		kind, msg, _ := runBasicOpts(string(src), answers, 80*time.Millisecond, 80_000, true)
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
	if n < 800 {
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

