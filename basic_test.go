package rsts

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type capture struct {
	out    strings.Builder
	inputs []string
}

func (c *capture) write(text string, newline bool) {
	c.out.WriteString(text)
	if newline {
		c.out.WriteByte('\n')
	}
}

func (c *capture) read(prompt string) (string, error) {
	c.out.WriteString(prompt)
	if len(c.inputs) == 0 {
		return "", os.ErrClosed
	}
	s := c.inputs[0]
	c.inputs = c.inputs[1:]
	return s, nil
}

func runProgram(t *testing.T, source string, inputs ...string) string {
	t.Helper()
	c := &capture{inputs: inputs}
	m := NewMachine(IO{Write: c.write, Read: c.read})
	if err := m.LoadSource(source, "TEST"); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := m.RunProgram(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return c.out.String()
}

func immediate(t *testing.T, line string) string {
	t.Helper()
	c := &capture{}
	m := NewMachine(IO{Write: c.write, Read: c.read})
	if err := m.ExecImmediate(line); err != nil {
		t.Fatalf("immediate %q: %v", line, err)
	}
	return c.out.String()
}

func TestExpressions(t *testing.T) {
	if got := strings.TrimSpace(immediate(t, "PRINT 1+2*3")); got != "7" {
		t.Fatalf("arith: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, `PRINT 7\2`)); got != "3" {
		t.Fatalf("idiv: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, "PRINT 7%/2%")); got != "3" {
		t.Fatalf("int /: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, "PRINT 7/2")); got != "3.5" {
		t.Fatalf("float /: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, "PRINT 15%/6%*6%")); got != "12" {
		t.Fatalf("divisibility idiom: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, "PRINT (2+3)^2")); got != "25" {
		t.Fatalf("pow: %q", got)
	}
	if !strings.Contains(immediate(t, `PRINT "AB"+"CD"`), "ABCD") {
		t.Fatal("concat")
	}
	if got := strings.TrimSpace(immediate(t, "PRINT 1=1")); got != "-1" {
		t.Fatalf("true: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, "PRINT 1=2")); got != "0" {
		t.Fatalf("false: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, "PRINT INT(3.9)")); got != "3" {
		t.Fatalf("int: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, `PRINT LEN("ABCD")`)); got != "4" {
		t.Fatalf("len: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, `PRINT LEFT$("ABCD",2)`)); got != "AB" {
		t.Fatalf("left: %q", got)
	}
	if got := strings.TrimSpace(immediate(t, `PRINT MID$("ABCD",2,2)`)); got != "BC" {
		t.Fatalf("mid: %q", got)
	}
}

func TestProgram(t *testing.T) {
	out := runProgram(t, "10 PRINT \"A\"\n20 GOTO 40\n30 PRINT \"B\"\n40 PRINT \"C\"\n50 END\n")
	if strings.ReplaceAll(out, " ", "") != "A\nC\n" {
		t.Fatalf("goto: %q", out)
	}

	out = runProgram(t, "10 FOR I = 1 TO 3\n20 PRINT I\n30 NEXT I\n40 END\n")
	if strings.TrimSpace(out) != "1\n 2\n 3" {
		t.Fatalf("for: %q", out)
	}

	out = runProgram(t, "10 X = 2\n20 IF X = 2 THEN PRINT \"YES\" ELSE PRINT \"NO\"\n30 END\n")
	if !strings.Contains(out, "YES") {
		t.Fatalf("if: %q", out)
	}

	out = runProgram(t, "10 GOSUB 40\n20 PRINT \"BACK\"\n30 END\n40 PRINT \"SUB\"\n50 RETURN\n")
	if !strings.Contains(out, "SUB") || !strings.Contains(out, "BACK") {
		t.Fatalf("gosub: %q", out)
	}

	out = runProgram(t, "10 I = 1\n20 WHILE I <= 3\n30 PRINT I\n40 I = I+1\n50 NEXT\n60 END\n")
	if strings.TrimSpace(out) != "1\n 2\n 3" {
		t.Fatalf("while: %q", out)
	}

	out = runProgram(t, samples["100,100"]["STARS.BAS"])
	if !strings.Contains(out, "*\n") || !strings.Contains(out, "********") {
		t.Fatalf("stars: %q", out)
	}

	out = runProgram(t, "10 DATA 10, 20, 30\n20 READ A, B, C\n30 PRINT A+B+C\n40 END\n")
	if strings.TrimSpace(out) != "60" {
		t.Fatalf("data: %q", out)
	}

	out = runProgram(t, "10 EXTEND\n20 DEF FNSQ(X) = X*X\n30 PRINT FNSQ(6)\n40 END\n")
	if strings.TrimSpace(out) != "36" {
		t.Fatalf("fn: %q", out)
	}

	out = runProgram(t, "10 INPUT A\n20 PRINT A*2\n30 END\n", "5")
	if !strings.Contains(out, "10") {
		t.Fatalf("input: %q", out)
	}

	out = runProgram(t, "10 A=3 \\ PRINT A \\ PRINT A+1\n20 END\n")
	if !strings.Contains(out, "3") || !strings.Contains(out, "4") {
		t.Fatalf("multi: %q", out)
	}

	out = strings.TrimSpace(runProgram(t, "10 X%=2% \\ A$=\"HI\" \\ PRINT X%; A$\n20 END\n"))
	if !strings.Contains(out, "2") || !strings.Contains(out, "HI") {
		t.Fatalf("backslash assign: %q", out)
	}

	out = runProgram(t, "10 X = 2\n20 ON X GOTO 30, 50, 70\n30 PRINT \"ONE\"\n40 END\n50 PRINT \"TWO\"\n60 END\n70 PRINT \"THREE\"\n80 END\n")
	if !strings.Contains(out, "TWO") {
		t.Fatalf("on goto: %q", out)
	}

	c := &capture{}
	m := NewMachine(IO{Write: c.write, Read: c.read})
	if err := m.StoreLine(10, "PRNT"); err == nil {
		t.Fatal("expected syntax error")
	}

	out = runProgram(t, samples["100,100"]["FIB.BAS"], "5")
	if !strings.Contains(out, "1") || !strings.Contains(out, "5") {
		t.Fatalf("fib: %q", out)
	}

	out = runProgram(t, samples["200,200"]["SIEVE.BAS"])
	if !strings.Contains(out, "2") || !strings.Contains(out, "47") {
		t.Fatalf("sieve missing primes: %q", out)
	}
}

func TestFileSystem(t *testing.T) {
	tmp := t.TempDir()
	disk, err := OpenDisk(tmp)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := ParseFileSpec("HELLO.BAS", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := disk.WriteText(spec, 100, 100, false, "10 PRINT\n", defaultProt); err != nil {
		t.Fatal(err)
	}
	text, err := disk.ReadText(spec, 100, 100, false)
	if err != nil || text != "10 PRINT\n" {
		t.Fatalf("round trip: %q %v", text, err)
	}
	ppn, infos, err := disk.ListDir(mustSpec(t, "*.*"), 100, 100, false)
	if err != nil {
		t.Fatal(err)
	}
	if ppn != "100,100" || len(infos) != 1 || infos[0].Name != "HELLO.BAS" {
		t.Fatalf("list: %s %#v", ppn, infos)
	}
	if infos[0].Alloc < 1 {
		t.Fatalf("list alloc is 0: %#v", infos[0])
	}
	listing := FormatDir("SY:", ppn, infos)
	if !strings.Contains(listing, "HELLO") {
		t.Fatalf("format: %s", listing)
	}
	checkDirColumns(t, listing)

	secret, err := ParseFileSpec("[1,2]SECRET.TXT", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := disk.WriteText(secret, 1, 2, true, "nope\n", defaultProt); err != nil {
		t.Fatal(err)
	}
	if _, _, err := disk.ListDir(mustSpec(t, "[1,2]*.*"), 100, 100, false); err == nil {
		t.Fatal("expected protection violation")
	}
}

func TestAccounts(t *testing.T) {
	db, err := OpenAccountDB(filepath.Join(t.TempDir(), "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	if db.Authenticate("GUEST", "GUEST") == nil {
		t.Fatal("guest")
	}
	if db.Authenticate("GUEST", "WRONG") != nil {
		t.Fatal("wrong pw")
	}
	if _, err := db.Create(150, 1, "BOB", "SECRET", false); err != nil {
		t.Fatal(err)
	}
	if db.Authenticate("150,1", "SECRET") == nil {
		t.Fatal("created")
	}
	bob := db.FindPPN(150, 1)
	if err := db.SetPassword(bob, "NEWPW"); err != nil {
		t.Fatal(err)
	}
	if db.Authenticate("BOB", "SECRET") != nil {
		t.Fatal("old password still worked")
	}
	if db.Authenticate("BOB", "NEWPW") == nil {
		t.Fatal("new password")
	}
	if err := db.Delete(150, 1); err != nil {
		t.Fatal(err)
	}
	if db.FindPPN(150, 1) != nil {
		t.Fatal("deleted account still present")
	}
	if err := db.Delete(1, 2); err == nil {
		t.Fatal("should not delete [1,2]")
	}
	if err := db.Delete(1, 9); err == nil {
		t.Fatal("should not delete [1,9]")
	}
	if _, err := db.Create(150, 1, "BAD NAME", "X", false); err == nil {
		t.Fatal("illegal name")
	}
}

func TestAccountCommands(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	if err := sh.cmdCreate("150,1 NAME BOB PASSWORD SECRET"); err == nil {
		t.Fatal("guest CREATE")
	}
	if err := sh.cmdDeleteAccount("DEMO"); err == nil {
		t.Fatal("guest DELETE/ACCOUNT")
	}
	if err := sh.cmdPassword("DEMO NEWPW"); err == nil {
		t.Fatal("guest PASSWORD other")
	}

	sh.cmdBye("")
	sh.Login("SYSTEM", "SYSTEM")
	var out strings.Builder
	sh.out = &out
	if err := sh.cmdCreate("150,1 BOB SECRET"); err != nil {
		t.Fatal(err)
	}
	if sh.Accounts.Authenticate("BOB", "SECRET") == nil {
		t.Fatal("create login")
	}
	if err := sh.cmdCreate("[150,1] NAME BOB PASSWORD SECRET"); err == nil {
		t.Fatal("duplicate PPN")
	}
	if err := sh.cmdPassword("BOB NEWPW"); err != nil {
		t.Fatal(err)
	}
	if sh.Accounts.Authenticate("150,1", "NEWPW") == nil {
		t.Fatal("priv password reset")
	}
	out.Reset()
	if err := sh.cmdShowAccounts(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "BOB") || !strings.Contains(got, "SYSTEM") {
		t.Fatalf("show accounts: %q", got)
	}
	if err := sh.cmdDeleteAccount("[1,2]"); err == nil {
		t.Fatal("delete SYSTEM")
	}
	if err := sh.cmdDeleteAccount("1,2"); err == nil {
		t.Fatal("delete [1,2]")
	}
	if err := sh.cmdDeleteAccount("[1,9]"); err == nil {
		t.Fatal("delete LIBRARY")
	}
	if err := sh.cmdDeleteAccount("1,9"); err == nil {
		t.Fatal("delete [1,9]")
	}
	if err := sh.cmdDeleteAccount("150,1"); err != nil {
		t.Fatal(err)
	}
	if sh.Accounts.Find("BOB") != nil {
		t.Fatal("bob still there")
	}
	if err := sh.dispatchCmd("CREATE/ACCOUNT", "170,3 DAVE SECRET"); err != nil {
		t.Fatal(err)
	}
	if sh.Accounts.Find("DAVE") == nil {
		t.Fatal("create/account")
	}
	if err := sh.dispatchCmd("REMOVE", "DAVE"); err != nil {
		t.Fatal(err)
	}
	if sh.Accounts.Find("DAVE") != nil {
		t.Fatal("remove")
	}
	if err := sh.cmdReact("CREATE 160,2 CAROL SECRET"); err != nil {
		t.Fatal(err)
	}
	if err := sh.cmdDeleteAccount("160,2"); err != nil {
		t.Fatal(err)
	}
	if sh.Accounts.FindPPN(160, 2) != nil {
		t.Fatal("react delete")
	}
}

func TestProjectOneIsPrivileged(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("SYSTEM", "SYSTEM")
	if err := sh.cmdCreate("1,4 NAME OPR PASSWORD SECRET"); err != nil {
		t.Fatal(err)
	}
	a := sh.Accounts.FindPPN(1, 4)
	if a == nil || !a.HasPrivilege() {
		t.Fatal("[1,4] must be privileged")
	}
	sh.cmdBye("")
	sh.Login("OPR", "SECRET")
	if !sh.accountPriv() {
		t.Fatal("[1,4] login must have privilege")
	}
	var out strings.Builder
	sh.out = &out
	if err := sh.cmdAccount(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Privileged") {
		t.Fatalf("ACCOUNT: %q", out.String())
	}
	if err := sh.cmdCreate("181,1 NAME ZOE PASSWORD X"); err != nil {
		t.Fatal("[1,4] CREATE should work")
	}
}

func TestShellSeed(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	if sh.Account == nil {
		t.Fatal("login")
	}
	if err := sh.cmdOld("HELLO"); err != nil {
		t.Fatal(err)
	}
	listing := strings.Join(sh.Basic.Listing(0, 0, false, false), "\n")
	if !strings.Contains(listing, "HELLO FROM RSTS/E") {
		t.Fatalf("listing: %s", listing)
	}
}

// checkDirColumns holds every heading over the field it names.
func checkDirColumns(t *testing.T, listing string) {
	t.Helper()
	lines := strings.Split(strings.TrimRight(listing, "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("listing is too short to check:\n%s", listing)
	}
	head := lines[1]
	for _, row := range lines[2:] {
		if strings.HasPrefix(row, "Total of") || strings.HasPrefix(row, "%No files") {
			continue
		}
		for _, col := range []struct {
			label string
			right bool // the field is right aligned under its heading
		}{
			{"Name", false},
			{".Typ", false},
			{"Size", true},
			{"Prot", true},
			{"Date", false},
			{"Time", true},
		} {
			at := strings.Index(head, col.label)
			if at < 0 {
				t.Fatalf("heading has no %s:\n%s", col.label, listing)
			}
			if col.right {
				// The heading and the value must end in the same column.
				end := at + len(col.label)
				if end > len(row) || row[end-1] == ' ' {
					t.Errorf("%s is not right aligned under its heading:\n%s\n%s",
						col.label, head, row)
				}
				continue
			}
			if at >= len(row) || row[at] == ' ' {
				t.Errorf("%s does not start under its heading:\n%s\n%s",
					col.label, head, row)
			}
		}
	}
}

func TestDirListingColumnsAlign(t *testing.T) {
	when := time.Date(2026, time.August, 18, 9, 5, 0, 0, time.Local)
	infos := []FileInfo{
		{Name: "A.B", Size: 1, Prot: 60, Modified: when},
		{Name: "LONGNAME9.TXT", Size: 700000, Prot: 232,
			Modified: when.Add(4 * time.Hour)},
		{Name: "NOEXT", Size: 512, Prot: 0, Modified: when},
	}
	listing := FormatDir("DB1:", "100,100", infos)
	checkDirColumns(t, listing)

	lines := strings.Split(listing, "\n")
	width := len(lines[1])
	for _, row := range lines[2:] {
		if strings.HasPrefix(row, "Total of") {
			continue
		}
		if len(row) != width {
			t.Errorf("row is %d wide, heading is %d:\n%s\n%s",
				len(row), width, lines[1], row)
		}
	}
}

func TestDirAllocColumnUsesBlocks(t *testing.T) {
	when := time.Date(2026, time.August, 18, 9, 5, 0, 0, time.Local)
	infos := []FileInfo{
		{Name: "HELLO.BAS", Size: 1024, Prot: 60, Modified: when},
	}
	want := strconv.Itoa(infos[0].Blocks())
	if want == "0" {
		t.Fatal("test file would still show 0 blocks")
	}
	for _, which := range []string{"A", "FA", "FAC"} {
		listing := FormatDirCols("SY:", "1,2", infos, true, which)
		found := false
		for _, line := range strings.Split(listing, "\n") {
			if !strings.Contains(line, "HELLO") || strings.Contains(line, "Alloc") || strings.Contains(line, "Total") {
				continue
			}
			fields := strings.Fields(line)
			fromEnd := 1
			if which == "FAC" {
				fromEnd = 2
			}
			if fields[len(fields)-fromEnd] != want {
				t.Errorf("%s alloc %q, want %s\n%s", which, line, want, listing)
			}
			found = true
		}
		if !found {
			t.Errorf("%s missing HELLO:\n%s", which, listing)
		}
	}
}

func mustSpec(t *testing.T, s string) FileSpec {
	t.Helper()
	spec, err := ParseFileSpec(s, "")
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

// REDUCE, GCF, FRACAD and the rest of Huntsman's drills pick a random
// integer with V3%=V3%-V3%/V2%*V2%+V% and test divisibility with
// A%/B%*B%=A%. Both need integer / of two % values.
func TestIntegerModuloIdiom(t *testing.T) {
	out := strings.TrimSpace(runProgram(t, `10 A%=7%:B%=5%
20 PRINT A%-A%/B%*B%
30 IF 15%/5%*5%=15% THEN PRINT "YES" ELSE PRINT "NO"
40 IF 15%/6%*6%=15% THEN PRINT "DIV" ELSE PRINT "NODIV"
50 END
`))
	if out != "2\n YES\n NODIV" && out != "2\nYES\nNODIV" {
		// PRINT of integers may have a leading space.
		got := strings.Fields(out)
		want := []string{"2", "YES", "NODIV"}
		if len(got) != 3 || got[0] != "2" || got[1] != "YES" || got[2] != "NODIV" {
			t.Fatalf("modulo idiom: %q", out)
		}
		_ = want
	}
}

func TestHuntsmanFNRNotStuckAtMin(t *testing.T) {
	out := runProgram(t, `10 DEF FNR%(V%,V1%)
20 V2%=V1%-V%+1%:V3%=INT(1000%*RND):V3%=V3%-V3%/V2%*V2%+V%:FNR%=V3%
30 FNEND
40 S%=0%
50 FOR I%=1% TO 80%
60 A%=FNR%(2%,12%)
70 IF A%<2% OR A%>12% THEN PRINT "RANGE": STOP
80 IF A%<>2% THEN S%=-1%
90 NEXT I%
100 IF S%=0% THEN PRINT "STUCK" ELSE PRINT "OK"
110 END
`)
	if !strings.Contains(out, "OK") {
		t.Fatalf("FNR%% stayed at the minimum (integer / is still floating):\n%s", out)
	}
	if strings.Contains(out, "STUCK") || strings.Contains(out, "RANGE") {
		t.Fatalf("FNR%%: %q", out)
	}
}

func TestReduceLine1315Terminates(t *testing.T) {
	src := `10 DEF FNR%(V%,V1%)
20 V2%=V1%-V%+1%:V3%=INT(1000%*RND):V3%=V3%-V3%/V2%*V2%+V%:FNR%=V3%
30 FNEND
40 DEF FNC%(V%,V1%)
50 E9%=1%:D5%=0%
60 D5%=D5%+2%:D5%=3% IF D5%=4%:IF D5%>V% OR D5%>V1% THEN FNC%=E9%:GOTO 90
70 IF V%/D5%*D5%=V% AND V1%/D5%*D5%=V1% THEN E9%=E9%*D5%:V%=V%/D5%:V1%=V1%/D5%:GOTO 70
80 GOTO 60
90 FNEND
100 H%=2%:I%=39%:R%=FNR%(1%,5%)
110 A%=FNR%(H%,I%):B3%=FNR%(H%,I%):GOTO 110 IF FNC%(A%,B3%)<1%
120 GOTO 110 IF R%<>5% AND A%=B3%
130 PRINT "REDUCE!"
140 END
`
	out := runProgram(t, src)
	if !strings.Contains(out, "REDUCE!") {
		t.Fatalf("line 1315 retry never finished: %q", out)
	}
}

