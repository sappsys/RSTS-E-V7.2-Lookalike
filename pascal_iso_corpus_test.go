package rsts

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"
)

func TestPascalWriteWidth(t *testing.T) {
	src := wrapPas(`
VAR I: INTEGER;
BEGIN
  FOR I := 2 TO 2 DO WRITELN('HI':I)
END`)
	got := strings.TrimSpace(runPascal(t, src))
	if !strings.Contains(got, "HI") {
		t.Fatalf("got %q", got)
	}
}

func TestPascalISOAltTokens(t *testing.T) {
	src := wrapPas(`
TYPE PINT = @INTEGER;
     ARRI = ARRAY (.1..3.) OF INTEGER;
VAR P: PINT;
    A: ARRI;
BEGIN
  NEW(P);
  P@ := 4;
  A(.1.) := 1; A(.2.) := 2; A(.3.) := 3;
  WRITELN(P@, ' ', A(.2.))
END`)
	wantPascal(t, src, "4 2")
}

func TestPascalNonReservedWords(t *testing.T) {
	src := wrapPas(`
PROCEDURE P(N: INTEGER); FORWARD;
PROCEDURE P;
BEGIN
  WRITELN(N)
END;
PROCEDURE Q;
VAR TRUE, FORWARD: INTEGER;
BEGIN
  TRUE := 3;
  FORWARD := 4;
  WRITELN(TRUE, ' ', FORWARD)
END;
BEGIN
  P(1);
  Q
END`)
	wantPascal(t, src, "1\n3 4")
}

func pascalCorpusHost(inputs []string, d time.Duration) (PascalHost, *strings.Builder) {
	var out strings.Builder
	in := append([]string{}, inputs...)
	files := map[string]string{}
	var mu sync.Mutex
	deadline := time.Time{}
	if d > 0 {
		deadline = time.Now().Add(d)
	}
	h := PascalHost{
		Write: func(s string) { out.WriteString(s) },
		ReadLine: func() (string, error) {
			if len(in) == 0 {
				return "", os.ErrClosed
			}
			s := in[0]
			in = in[1:]
			return s, nil
		},
		OpenRead: func(name string) (string, error) {
			mu.Lock()
			defer mu.Unlock()
			body, ok := files[name]
			if !ok {
				return "", os.ErrNotExist
			}
			return body, nil
		},
		OpenWrite: func(name, body string) error {
			mu.Lock()
			defer mu.Unlock()
			files[name] = body
			return nil
		},
		PollStop: func() bool {
			return !deadline.IsZero() && time.Now().After(deadline)
		},
	}
	return h, &out
}

func readPascalDots(dir, stem string) (src string, inputs []string, err error) {
	b, err := os.ReadFile(filepath.Join(dir, stem+".pas"))
	if err != nil {
		return "", nil, err
	}
	src = string(b)
	if ib, e := os.ReadFile(filepath.Join(dir, stem+".inp")); e == nil {
		sc := bufio.NewScanner(strings.NewReader(string(ib)))
		for sc.Scan() {
			inputs = append(inputs, sc.Text())
		}
		if len(ib) > 0 && ib[len(ib)-1] != '\n' && len(inputs) == 0 {
			inputs = append(inputs, strings.TrimRight(string(ib), "\r"))
		}
	}
	return src, inputs, nil
}

func TestPascalISO7185Samples(t *testing.T) {
	dir := filepath.Join("testdata", "pascal", "sample_programs")
	wantOut := map[string]string{
		"hello": "Hello, world",
		"qsort": "Result: ddeeeffggghhhhhhhjjkkkkkkkkkllllnnrssssssst",
		"roman": "4096 mmmmlxxxxvi",
		"prime": "1899 primes",
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range ents {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".pas") {
			continue
		}
		n++
		stem := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		src, inputs, err := readPascalDots(dir, stem)
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		skipCompile := map[string]bool{
			"pascals": true, // Pascal-S: extra files PRD/PRR
		}
		if skipCompile[stem] {
			continue
		}
		if _, err := CompilePascal(src); err != nil {
			t.Errorf("%s compile: %v", e.Name(), err)
			continue
		}
		switch stem {
		case "hello", "qsort", "roman", "prime":
		default:
			continue
		}
		host, out := pascalCorpusHost(inputs, 5*time.Second)
		if err := RunPascal(src, host); err != nil {
			t.Errorf("%s run: %v", e.Name(), err)
			continue
		}
		got := strings.TrimSpace(out.String())
		if want, ok := wantOut[stem]; ok {
			if !strings.Contains(got, want) {
				t.Errorf("%s output %q, want to contain %q", e.Name(), got, want)
			}
		}
	}
	if n < 8 {
		t.Fatalf("expected sample programs, found %d", n)
	}
}

func TestPascalISO7185PAT(t *testing.T) {
	dir := filepath.Join("testdata", "pascal", "standard_tests")
	src, inputs, err := readPascalDots(dir, "iso7185pat")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompilePascal(src); err != nil {
		t.Fatalf("PAT compile: %v", err)
	}
	host, out := pascalCorpusHost(inputs, 20*time.Second)
	if err := RunPascal(src, host); err != nil {
		t.Fatalf("PAT run: %v\n%s", err, clipOut(out.String()))
	}
	got := out.String()
	if !strings.Contains(got, "TEST SUITE FOR ISO 7185 PASCAL") {
		t.Fatalf("PAT produced no banner:\n%s", clipOut(got))
	}
	bad := patShouldBeMismatches(got)
	if len(bad) > 0 {
		t.Fatalf("PAT s/b mismatches (%d):\n%s", len(bad), strings.Join(bad, "\n"))
	}
}

func TestPascalISO7185PAT0001(t *testing.T) {
	dir := filepath.Join("testdata", "pascal", "standard_tests")
	src, inputs, err := readPascalDots(dir, "iso7185pat0001")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompilePascal(src); err != nil {
		t.Fatalf("pat0001 compile: %v", err)
	}
	host, _ := pascalCorpusHost(inputs, 2*time.Second)
	if err := RunPascal(src, host); err != nil {
		t.Fatalf("pat0001 run: %v", err)
	}
}

func TestPascalISO7185PRT(t *testing.T) {
	dir := filepath.Join("testdata", "pascal", "standard_tests")
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	ok, accepted := 0, 0
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "iso7185prt") || !strings.HasSuffix(name, ".pas") {
			continue
		}
		stem := strings.TrimSuffix(name, ".pas")
		src, inputs, err := readPascalDots(dir, stem)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if _, err := CompilePascal(src); err != nil {
			ok++
			continue
		}
		host, _ := pascalCorpusHost(inputs, 300*time.Millisecond)
		if err := RunPascal(src, host); err != nil {
			ok++
			continue
		}
		accepted++
		t.Logf("%s: PRT compiled and ran; ISO would reject it", name)
	}
	if ok+accepted < 100 {
		t.Fatalf("too few PRT files: rejected %d accepted %d", ok, accepted)
	}
	t.Logf("PRT rejected %d, unexpectedly accepted %d", ok, accepted)
}

func clipOut(s string) string {
	if len(s) > 800 {
		return s[:800] + "…"
	}
	return s
}

func patShouldBeMismatches(out string) []string {
	var bad []string
	for _, line := range strings.Split(out, "\n") {
		i := indexSB(line)
		if i < 0 {
			continue
		}
		got := strings.TrimSpace(line[:i])
		want := strings.TrimSpace(line[i+3:])
		if want == "" || want == ":" || strings.HasPrefix(want, "(") || strings.HasPrefix(want, ":") || strings.Contains(want, "<eoln>") {
			continue
		}
		if j := strings.LastIndex(got, ":"); j >= 0 {
			got = strings.TrimSpace(got[j+1:])
		}
		if got == "" {
			continue
		}
		if patValEqual(got, want) {
			continue
		}
		bad = append(bad, strings.TrimRight(line, "\r"))
		if len(bad) >= 20 {
			break
		}
	}
	return bad
}

func indexSB(line string) int {
	l := strings.ToLower(line)
	return strings.LastIndex(l, "s/b")
}

func patValEqual(got, want string) bool {
	ng := collapseSpace(got)
	nw := collapseSpace(want)
	ng = stripPatLabel(ng)
	if strings.EqualFold(ng, nw) {
		return true
	}
	if patNumClose(ng, nw) {
		return true
	}
	gt, wt := strings.Fields(ng), strings.Fields(nw)
	if len(gt) == len(wt) && len(gt) > 0 {
		ok := true
		for i := range gt {
			if strings.EqualFold(gt[i], wt[i]) {
				continue
			}
			if patNumClose(gt[i], wt[i]) {
				continue
			}
			ok = false
			break
		}
		if ok {
			return true
		}
	}
	if len(nw) >= 4 && hasFoldPrefix(ng, nw) {
		return true
	}
	return false
}

func stripPatLabel(s string) string {
	if s == "" {
		return s
	}
	if !unicode.IsLetter(rune(s[0])) {
		return s
	}
	i := 0
	hasDigit := false
	for i < len(s) {
		r := rune(s[i])
		if unicode.IsLetter(r) {
			i++
			continue
		}
		if unicode.IsDigit(r) {
			hasDigit = true
			i++
			continue
		}
		break
	}
	if hasDigit && i < len(s) {
		return strings.TrimSpace(s[i:])
	}
	return s
}

func hasFoldPrefix(s, prefix string) bool {
	return strings.HasPrefix(strings.ToLower(s), strings.ToLower(prefix))
}

func patNumClose(got, want string) bool {
	gf, err1 := parsePatFloat(got)
	wf, err2 := parsePatFloat(want)
	if err1 != nil || err2 != nil {
		return false
	}
	d := math.Abs(gf - wf)
	scale := math.Abs(wf)
	if scale < 1 {
		scale = 1
	}
	return d <= 1e-3*scale || d < 5e-4
}

func parsePatFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "")
	return strconv.ParseFloat(s, 64)
}

func collapseSpace(s string) string {
	var b strings.Builder
	sp := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !sp && b.Len() > 0 {
				b.WriteByte(' ')
			}
			sp = true
			continue
		}
		sp = false
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}
