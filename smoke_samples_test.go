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

func smokeRun(src string) (kind, msg string) {
	deadline := time.Now().Add(1500 * time.Millisecond)
	m := NewMachine(IO{
		Write: func(string, bool) {},
		Read:  func(string) (string, error) { return "", os.ErrClosed },
		Open: func(*Machine, int, string, string) error {
			return basicErrCode("Can't find file or account", 5)
		},
		PollInterrupt: func() bool { return time.Now().After(deadline) },
	})
	if err := m.LoadSource(src, "T"); err != nil {
		return "load", err.Error()
	}
	err := m.RunProgram()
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
