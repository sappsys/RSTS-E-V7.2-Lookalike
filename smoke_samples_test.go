package rsts

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"
)

func TestChainLineWithoutLINE(t *testing.T) {
	m := NewMachine(IO{})
	if err := m.LoadSource(`10 CHAIN "A" 20
20 END
`, "T"); err != nil {
		t.Fatal(err)
	}
	if err := m.LoadSource(`10 CLOSE 1,2,3:CHAIN N$ S0
20 END
`, "T"); err != nil {
		t.Fatal(err)
	}
	if err := m.LoadSource(`10 PRINT CVT$%(A$);CVT%$(1);CVT$F(A$);CVTF$(1);CVT$$("AB")
20 END
`, "T"); err != nil {
		t.Fatal(err)
	}
	if err := m.LoadSource(`10 IF 1 THEN CHAIN F$ ELSE CHAIN F$ 32727
20 END
`, "T"); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("samples", "100,100", "EDIT8.BAS"))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.LoadSource(string(src), "EDIT8"); err != nil {
		t.Fatal(err)
	}
	src, err = os.ReadFile(filepath.Join("samples", "100,100", "CORR.BAS"))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.LoadSource(string(src), "CORR"); err != nil {
		t.Fatal(err)
	}
	src, err = os.ReadFile(filepath.Join("samples", "100,100", "PAMSTD.BAS"))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.LoadSource(string(src), "PAMSTD"); err != nil {
		t.Fatal(err)
	}
}

func TestCloseListAndStop(t *testing.T) {
	kind, msg := smokeRun(`10 OPEN "A.DAT" FOR OUTPUT AS FILE 1
20 OPEN "B.DAT" FOR OUTPUT AS FILE 2
30 CLOSE 1,2:STOP
40 PRINT "NO"
50 END
`)
	if kind != "ended" {
		t.Fatalf("CLOSE 1,2:STOP: %s %s", kind, msg)
	}
}

func TestPRTMSTStops(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("samples", "100,100", "PRTMST.BAS"))
	if err != nil {
		t.Fatal(err)
	}
	kind, msg := smokeRun(string(src))
	if kind == "error" && strings.Contains(msg, "RETURN without GOSUB") {
		t.Fatalf("PRTMST fell into the heading GOSUB: %s", msg)
	}
	if kind != "ended" && kind != "file" {
		t.Fatalf("PRTMST: %s %s", kind, msg)
	}
}

func TestSmokeGuestPrograms(t *testing.T) {
	if os.Getenv("SMOKE_SAMPLES") == "" {
		t.Skip("set SMOKE_SAMPLES=1 to classify guest program RUN behavior")
	}
	root := filepath.Join("samples", "100,100")
	ents, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	outPath := filepath.Join(t.TempDir(), "smoke.tsv")
	// Write next to samples so we can read it after... actually TempDir is gone.
	outPath = "/tmp/rsts-sample-smoke.tsv"
	f, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, e := range ents {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".BAS") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, e.Name()))
		if err != nil {
			t.Error(err)
			continue
		}
		kind, msg := smokeRun(string(src))
		blurb := programBlurb(string(src))
		counts[kind]++
		msg = strings.ReplaceAll(msg, "\t", " ")
		blurb = strings.ReplaceAll(blurb, "\t", " ")
		_, _ = f.WriteString(e.Name() + "\t" + kind + "\t" + msg + "\t" + blurb + "\n")
	}
	t.Logf("wrote %s", outPath)
	t.Logf("ended=%d input=%d file=%d error=%d hang=%d load=%d",
		counts["ended"], counts["input"], counts["file"], counts["error"], counts["hang"], counts["load"])
}

func TestSmokeLibraryAndDemoPrograms(t *testing.T) {
	roots := []string{
		filepath.Join("demos"),
		filepath.Join("cusps"),
		filepath.Join("samples", "200,200"),
	}
	for _, root := range roots {
		ents, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".BAS") {
				continue
			}
			src, err := os.ReadFile(filepath.Join(root, e.Name()))
			if err != nil {
				t.Errorf("%s/%s: %v", root, e.Name(), err)
				continue
			}
			kind, msg := smokeRun(string(src))
			if kind == "load" {
				t.Errorf("%s/%s load: %s", root, e.Name(), msg)
			}
			t.Logf("%s/%s\t%s\t%s", root, e.Name(), kind, msg)
		}
	}
}

func smokeRun(src string) (kind, msg string) {
	dir, err := os.MkdirTemp("", "rsts-smoke-")
	if err != nil {
		return "load", err.Error()
	}
	defer os.RemoveAll(dir)
	deadline := time.Now().Add(800 * time.Millisecond)
	m := NewMachine(IO{
		Write: func(string, bool) {},
		Read:  func(string) (string, error) { return "", os.ErrClosed },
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
		return "load", err.Error()
	}
	err = m.RunProgram()
	if err == nil {
		return "ended", ""
	}
	if errors.Is(err, os.ErrClosed) {
		return "input", ""
	}
	if errors.Is(err, ErrInterrupt) {
		return "hang", ""
	}
	es := err.Error()
	if strings.Contains(es, "Can't find file") || strings.Contains(es, "End of file") {
		return "file", es
	}
	return "error", es
}

func smokeName(dir, path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	if i := strings.LastIndex(path, ":"); i >= 0 {
		path = path[i+1:]
	}
	if i := strings.LastIndex(path, "]"); i >= 0 {
		path = path[i+1:]
	}
	path = strings.Trim(path, " \t\"'")
	if path == "" || path == "." || path == "/" {
		path = "FILE.DAT"
	}
	return filepath.Join(dir, filepath.Base(path))
}

func smokeOpen(m *Machine, dir string, ch int, path, mode string) error {
	real := smokeName(dir, path)
	var (
		f   *os.File
		err error
	)
	switch strings.ToUpper(mode) {
	case "INPUT":
		f, err = os.OpenFile(real, os.O_RDWR, 0)
		if err != nil {
			f, err = os.Open(real)
		}
		if err != nil {
			return basicErrCode("Can't find file or account", 5)
		}
	case "OUTPUT":
		f, err = os.Create(real)
	case "APPEND":
		f, err = os.OpenFile(real, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	default:
		f, err = os.OpenFile(real, os.O_RDWR|os.O_CREATE, 0o644)
	}
	if err != nil {
		return basicErr("I/O error")
	}
	m.Files[ch] = &chanFile{file: f, path: real, mode: mode, class: devDisk}
	return nil
}

func programBlurb(src string) string {
	for _, raw := range strings.Split(unfoldBasicSource(src), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		i := 0
		for i < len(line) && unicode.IsDigit(rune(line[i])) {
			i++
		}
		rest := strings.TrimSpace(line[i:])
		if rest == "" {
			continue
		}
		up := strings.ToUpper(rest)
		if strings.HasPrefix(up, "REMARK") {
			if t := cleanBlurb(rest[6:]); t != "" {
				return t
			}
			continue
		}
		if strings.HasPrefix(up, "REM") {
			if t := cleanBlurb(rest[3:]); t != "" {
				return t
			}
			continue
		}
		if strings.HasPrefix(rest, "!") {
			if t := cleanBlurb(rest[1:]); t != "" {
				return t
			}
			continue
		}
		if strings.HasPrefix(rest, "&") {
			rest = strings.TrimSpace(rest[1:])
		}
		if strings.HasPrefix(up, "PRINT") {
			rest = strings.TrimSpace(rest[5:])
		}
		if len(rest) > 1 && (rest[0] == '"' || rest[0] == '\'') {
			q := rest[0]
			j := 1
			for j < len(rest) && rest[j] != q {
				j++
			}
			if t := cleanBlurb(rest[1:j]); t != "" {
				return t
			}
		}
	}
	return ""
}

func cleanBlurb(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "*-=#")
	s = strings.TrimSpace(s)
	if len(s) < 6 {
		return ""
	}
	if strings.Count(s, "=") > 8 || strings.Count(s, "*") > 8 {
		return ""
	}
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return s
}
