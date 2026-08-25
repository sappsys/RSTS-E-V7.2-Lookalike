package rsts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var guestGames = []string{
	"GUESS.BAS", "NIM.BAS", "HANGMN.BAS", "TICTAC.BAS",
	"LANDER.BAS", "WUMPUS.BAS", "BLACKJ.BAS", "SLOTS.BAS", "ACEY.BAS",
}

var decusPrograms = []string{
	"BLKJK.BAS", "BUNNY.BAS", "CUKALK.BAS", "PICTUR.BAS", "THEORM.BAS",
}

func decusSource(t *testing.T, name string) string {
	t.Helper()
	if src := samples["100,100"][name]; src != "" {
		return src
	}
	b, err := os.ReadFile(filepath.Join("disk", "SY", "100,100", name))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(b)
}

func TestDecusProgramsLoad(t *testing.T) {
	for _, name := range decusPrograms {
		src := decusSource(t, name)
		m := NewMachine(IO{})
		if err := m.LoadSource(src, strings.TrimSuffix(name, ".BAS")); err != nil {
			t.Errorf("%s load: %v", name, err)
			continue
		}
		if _, err := compileProgram(m.Program); err != nil {
			t.Errorf("%s compile: %v", name, err)
		}
	}
}

func TestIfGotoWithoutThen(t *testing.T) {
	out := runProgram(t, "10 X=0\n20 IF X=0 GOTO 40\n30 PRINT \"NO\"\n40 PRINT \"YES\"\n50 END\n")
	if strings.TrimSpace(out) != "YES" {
		t.Fatalf("IF GOTO: %q", out)
	}
	out = runProgram(t, "10 X=2\n20 IF X=1 GOTO 50 ELSE IF X=2 GOTO 70 ELSE GOTO 90\n50 PRINT \"A\"\n60 END\n70 PRINT \"B\"\n80 END\n90 PRINT \"C\"\n100 END\n")
	if strings.TrimSpace(out) != "B" {
		t.Fatalf("ELSE IF GOTO: %q", out)
	}
}

func TestInputLineKeepsCRLF(t *testing.T) {
	out := runProgram(t, "10 INPUT LINE A$\n20 PRINT LEN(A$); INSTR(1,A$,CHR$(13)+CHR$(10))\n30 END\n", "HI")
	fields := strings.Fields(out)
	if len(fields) < 2 || fields[0] != "4" || fields[1] != "3" {
		t.Fatalf("INPUT LINE CR/LF: %q", out)
	}
	// SUN.BAS line 121: integer start and CHR$(13%)+CHR$(10%).
	out = runProgram(t, "120 PRINT \"Q\"\n121 INPUT LINE V$ : I%=INSTR(1%,V$,CHR$(13%)+CHR$(10%)) :\n    GO TO 120 UNLESS I% : PRINT \"OK\"\n130 END\n", "HELLO")
	if strings.Count(out, "Q") != 1 {
		t.Fatalf("line 121 re-asked: %q", out)
	}
	if !strings.Contains(out, "OK") {
		t.Fatalf("line 121 did not accept the line: %q", out)
	}
}

func TestDecusProgramsRun(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")

	run := func(name string, inputs []string, want ...string) {
		t.Helper()
		var out strings.Builder
		sh.out = &out
		c := &capture{inputs: append([]string{}, inputs...)}
		sh.Basic.IO.Read = c.read
		sh.Basic.IO.Write = sh.write
		if err := sh.Basic.LoadSource(decusSource(t, name), strings.TrimSuffix(name, ".BAS")); err != nil {
			t.Errorf("%s load: %v", name, err)
			return
		}
		if err := sh.Basic.RunProgram(); err != nil {
			t.Errorf("%s run: %v\n%s", name, err, out.String())
			return
		}
		got := out.String()
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in\n%s", name, w, got)
			}
		}
	}

	run("BLKJK.BAS", []string{"1", "N", "N", "N", "N"}, "BLACKJACK", "YOUR TOTAL")
	run("CUKALK.BAS", []string{"NO", "1", "0", "1", "NO"}, "CHUCK-A-LUCK", "QUITTING")
	run("PICTUR.BAS", []string{"TEST", ""}, "WHAT IS YOUR NAME", "TEST")
	run("THEORM.BAS", []string{"0", "0", "0", "0"}, "SUAN-CHING", "CHOSEN WAS")
	run("BUNNY.BAS", []string{"", ""}, "WHERE DO YOU WANT", "*0*0")
}

func TestBunnyRuns(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	var out strings.Builder
	sh.out = &out
	c := &capture{inputs: []string{"", ""}}
	sh.Basic.IO.Read = c.read
	if err := sh.Basic.LoadSource(samples["100,100"]["BUNNY.BAS"], "BUNNY"); err != nil {
		t.Fatal(err)
	}
	if err := sh.Basic.RunProgram(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "WHERE DO YOU WANT") {
		t.Fatalf("no prompt:\n%s", got)
	}
	if !strings.Contains(got, "*0*0") {
		t.Fatalf("no picture:\n%s", got)
	}
}

func TestSunVirtualInputLine(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	var out strings.Builder
	sh.out = &out
	c := &capture{inputs: []string{"HELLO"}}
	sh.Basic.IO.Read = c.read
	sh.Basic.IO.Write = sh.write
	src := `10 DIM #2%, N$(50%)=8%,M1$(50%)=64%,O%(50%),P%(50%),D$(50%)=8%,T(50%),D(10000%)
20 OPEN "T.DAT" FOR OUTPUT AS FILE 2% : O%(0%)=0% : P%(0%)=1% : CLOSE 2%
30 OPEN "T.DAT" FOR INPUT AS FILE 2%
120 PRINT "Q"
121 INPUT LINE V$ : I%=INSTR(1%,V$,CHR$(13%)+CHR$(10%)) : PRINT "LEN";LEN(V$);"I";I% : GO TO 120 UNLESS I%
122 PRINT "OK"
130 END
`
	if err := sh.Basic.LoadSource(src, "T"); err != nil {
		t.Fatal(err)
	}
	_ = sh.Basic.RunProgram()
	got := out.String()
	if !strings.Contains(got, "OK") {
		t.Fatalf("virtual+INPUT LINE: %q", got)
	}
}

func TestVirtualWriteAfterOpenInput(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	var out strings.Builder
	sh.out = &out
	src := `10 DIM #1%, A$(10%)=16%
20 OPEN "V.DAT" FOR OUTPUT AS FILE 1% : A$(0%)="X" : CLOSE 1%
30 OPEN "V.DAT" FOR INPUT AS FILE 1%
40 A$(0%)="HELLO" : CLOSE 1%
50 OPEN "V.DAT" FOR INPUT AS FILE 1%
60 PRINT A$(0%)
70 END
`
	if err := sh.Basic.LoadSource(src, "V"); err != nil {
		t.Fatal(err)
	}
	if err := sh.Basic.RunProgram(); err != nil {
		t.Fatalf("run: %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "HELLO") {
		t.Fatalf("virtual write after OPEN FOR INPUT: %q", out.String())
	}
}

func TestSunReachesPrompt(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	var out strings.Builder
	sh.out = &out
	c := &capture{inputs: []string{"NEW", "TESTBANK", "STATS CLASS 101", "END"}}
	sh.Basic.IO.Read = c.read
	sh.Basic.IO.Write = sh.write
	deadline := time.Now().Add(8 * time.Second)
	sh.Basic.IO.PollInterrupt = func() bool { return time.Now().After(deadline) }
	src := samples["100,100"]["SUN.BAS"]
	if src == "" {
		t.Fatal("SUN.BAS not seeded")
	}
	if err := sh.Basic.LoadSource(src, "SUN"); err != nil {
		t.Fatal(err)
	}
	_ = sh.Basic.RunProgram()
	got := out.String()
	if !strings.Contains(got, "NEW DATA OR OLD DATA") {
		t.Fatalf("did not reach the SUN prompt:\n%s", got)
	}
	n := strings.Count(got, "DESCRIPTION OF DATABANK")
	if n == 0 {
		t.Fatalf("did not reach the description question:\n%s", got)
	}
	if n > 1 {
		t.Fatalf("INPUT LINE at 121 kept re-asking (%d times):\n%s", n, got)
	}
	if !strings.Contains(got, "PROCEDURE") {
		t.Fatalf("accepted the description but did not reach PROCEDURE:\n%s", got)
	}
}

func TestReduceRuns(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	var out strings.Builder
	sh.out = &out
	sh.term = &quietTerm{in: []string{"BOB"}, bytes: []byte("X\rQ\r")}
	deadline := time.Now().Add(8 * time.Second)
	sh.Basic.IO.PollInterrupt = func() bool { return time.Now().After(deadline) }
	src := samples["100,100"]["REDUCE.BAS"]
	if src == "" {
		t.Fatal("REDUCE.BAS not seeded")
	}
	if err := sh.Basic.LoadSource(src, "REDUCE"); err != nil {
		t.Fatal(err)
	}
	_ = sh.Basic.RunProgram()
	got := out.String()
	if !strings.Contains(got, "LET'S START WITH EASY ONES") {
		t.Fatalf("did not reach the first drill:\n%s", got)
	}
	if !strings.Contains(got, "REDUCE!") {
		t.Fatalf("did not print a problem:\n%s", got)
	}
}

func TestStepwiNoFalseReturn(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	var out strings.Builder
	sh.out = &out
	c := &capture{}
	sh.Basic.IO.Read = c.read
	sh.Basic.IO.Write = sh.write
	src := samples["100,100"]["STEPWI.BAS"]
	if src == "" {
		t.Fatal("STEPWI.BAS not seeded")
	}
	if err := sh.Basic.LoadSource(src, "STEPWI"); err != nil {
		t.Fatal(err)
	}
	err = sh.Basic.RunProgram()
	got := out.String()
	if !strings.Contains(got, "STEP-WISE REGRESSION") {
		t.Fatalf("did not print the banner:\n%s", got)
	}
	if err != nil && strings.Contains(err.Error(), "RETURN without GOSUB") {
		t.Fatalf("ON ERROR GOTO 0 fell through to line 10000: %v\n%s", err, got)
	}
}

func TestRemAllowsPunctuation(t *testing.T) {
	out := runProgram(t, "10 REM WRITTEN BY P. M. DONINI\n20 PRINT \"OK\"\n30 END\n")
	if strings.TrimSpace(out) != "OK" {
		t.Fatalf("REM: %q", out)
	}
	out = runProgram(t, "10 REM HI \\ PRINT \"YES\"\n20 END\n")
	if !strings.Contains(out, "YES") {
		t.Fatalf("REM then statement: %q", out)
	}
}

func TestIllegalCharacterReportsLine(t *testing.T) {
	m := NewMachine(IO{})
	err := m.StoreLine(20, "PRINT @")
	if err == nil {
		t.Fatal("expected illegal character")
	}
	if !strings.Contains(err.Error(), "Illegal character") || !strings.Contains(err.Error(), "line 20") {
		t.Fatalf("want line 20: %v", err)
	}
	err = m.LoadSource("10 PRINT 1\n20 PRINT @\n30 END\n", "T")
	if err == nil {
		t.Fatal("expected load error")
	}
	if !strings.Contains(err.Error(), "line 20") {
		t.Fatalf("LoadSource line: %v", err)
	}
}

func TestGuestGamesCompile(t *testing.T) {
	for _, name := range guestGames {
		src := samples["100,100"][name]
		if src == "" {
			t.Fatalf("missing sample %s", name)
		}
		if err := NewMachine(IO{}).LoadSource(src, strings.TrimSuffix(name, ".BAS")); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestGuestGamesQuit(t *testing.T) {
	cases := []struct {
		name   string
		inputs []string
		want   string
	}{
		{"NIM.BAS", []string{"0"}, "ENOUGH"},
		{"HANGMN.BAS", []string{"*"}, "ENOUGH"},
		{"TICTAC.BAS", []string{"0"}, "ENOUGH"},
		{"LANDER.BAS", []string{"-1"}, "ENOUGH"},
		{"WUMPUS.BAS", []string{"M", "0"}, "ENOUGH"},
		{"BLACKJ.BAS", []string{"0"}, "YOU LEAVE WITH"},
		{"SLOTS.BAS", []string{"0"}, "YOU WALK AWAY WITH"},
		{"ACEY.BAS", []string{"0"}, "YOU LEAVE WITH"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := runProgram(t, samples["100,100"][c.name], c.inputs...)
			if !strings.Contains(out, c.want) {
				t.Fatalf("output %q, want %q", out, c.want)
			}
		})
	}
}

func TestTictacPlaysASquare(t *testing.T) {
	out := runProgram(t, samples["100,100"]["TICTAC.BAS"], "5", "0")
	if strings.Contains(out, "Subscript out of range") || strings.Contains(out, "Illegal number") {
		t.Fatalf("TICTAC crashed:\n%s", out)
	}
	if !strings.Contains(out, "X") {
		t.Fatalf("expected a board with X:\n%s", out)
	}
	if !strings.Contains(out, "ENOUGH") && !strings.Contains(out, "I WIN") && !strings.Contains(out, "YOU WIN") && !strings.Contains(out, "A DRAW") {
		t.Fatalf("expected a move or a result:\n%s", out)
	}
}

func TestNimPlayerWins(t *testing.T) {
	// 21 matches, last wins. Take 1 leaving 20, then always answer 4 minus
	// whatever the computer took.
	out := runProgram(t, samples["100,100"]["NIM.BAS"],
		"1", "3", "3", "3", "3", "3", "N")
	if !strings.Contains(out, "YOU WIN") {
		t.Fatalf("expected a player win:\n%s", out)
	}
}

func TestGuestGamesSeededOnDisk(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	for _, name := range guestGames {
		spec, err := ParseFileSpec(name, "")
		if err != nil {
			t.Fatal(err)
		}
		got, err := sh.Disk.ReadText(spec, 100, 100, false)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got != samples["100,100"][name] {
			t.Errorf("%s on disk does not match the sample", name)
		}
	}
}
