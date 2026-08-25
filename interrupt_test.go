package rsts

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCtrlCStopsProgram(t *testing.T) {
	c := &capture{}
	m := NewMachine(IO{Write: c.write, Read: c.read})
	if err := m.LoadSource("10 GOTO 10\n", "SPIN"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- m.RunProgram()
	}()
	time.Sleep(30 * time.Millisecond)
	m.Interrupt()
	select {
	case err := <-done:
		if !errors.Is(err, ErrInterrupt) {
			t.Fatalf("want interrupt, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("program did not stop on interrupt")
	}
}

func TestCtrlCNotTrapped(t *testing.T) {
	c := &capture{}
	m := NewMachine(IO{Write: c.write, Read: c.read})
	src := "10 ON ERROR GOTO 50\n20 GOTO 20\n50 PRINT \"TRAPPED\"\n60 RESUME 20\n"
	if err := m.LoadSource(src, "SPIN"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- m.RunProgram()
	}()
	time.Sleep(30 * time.Millisecond)
	m.Interrupt()
	select {
	case err := <-done:
		if !errors.Is(err, ErrInterrupt) {
			t.Fatalf("want interrupt, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}
	if strings.Contains(c.out.String(), "TRAPPED") {
		t.Fatal("ON ERROR should not catch Ctrl-C")
	}
}

func TestLoggedOutExitHalts(t *testing.T) {
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Running = true
	sh.cmdHalt()
	if sh.Running {
		t.Fatal("EXIT should end the console session")
	}
	if !sh.sys.Halted() {
		t.Fatal("EXIT at console should halt the emulator")
	}
}

func TestStdTermCtrlCUnblocksReadLine(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	st := &stdTerm{in: bufio.NewReader(r), file: r, out: io.Discard}
	done := make(chan error, 1)
	go func() {
		_, err := st.ReadLine("")
		done <- err
	}()
	time.Sleep(40 * time.Millisecond)
	st.InterruptRead()
	select {
	case err := <-done:
		if !errors.Is(err, ErrInterrupt) {
			t.Fatalf("want interrupt, got %v", err)
		}
	case <-time.After(2 * time.Second):
		_, _ = w.Write([]byte("\n"))
		t.Fatal("ReadLine still blocked after Ctrl-C; Enter would have been required")
	}
}

func TestStdTermCtrlCUnblocksGetByte(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	st := &stdTerm{in: bufio.NewReader(r), file: r, out: io.Discard}
	done := make(chan error, 1)
	go func() {
		_, err := st.GetByte(-1)
		done <- err
	}()
	time.Sleep(40 * time.Millisecond)
	st.InterruptRead()
	select {
	case err := <-done:
		if !errors.Is(err, ErrInterrupt) {
			t.Fatalf("want interrupt, got %v", err)
		}
	case <-time.After(2 * time.Second):
		_, _ = w.Write([]byte("X"))
		t.Fatal("GetByte still blocked after Ctrl-C")
	}
}

func TestCtrlCAtInputStopsProgram(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	st := &stdTerm{in: bufio.NewReader(r), file: r, out: io.Discard}
	sh, err := NewShell(t.TempDir(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	sh.Login("GUEST", "GUEST")
	sh.term = st
	sh.Basic.IO.Read = sh.read
	if err := sh.Basic.LoadSource("10 INPUT A$\n20 GOTO 10\n", "IN"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- sh.Basic.RunProgram()
	}()
	time.Sleep(40 * time.Millisecond)
	sh.Basic.Interrupt()
	st.InterruptRead()
	select {
	case err := <-done:
		if !errors.Is(err, ErrInterrupt) {
			t.Fatalf("want interrupt, got %v", err)
		}
	case <-time.After(2 * time.Second):
		_, _ = w.Write([]byte("\n"))
		t.Fatal("INPUT still waiting for Enter after Ctrl-C")
	}
}

func TestSerialTermCtrlCUnblocksReadLine(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	st := newSerialTerm(r)
	done := make(chan error, 1)
	go func() {
		_, err := st.ReadLine("")
		done <- err
	}()
	time.Sleep(40 * time.Millisecond)
	if _, err := w.Write([]byte{3}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrInterrupt) {
			t.Fatalf("want interrupt, got %v", err)
		}
	case <-time.After(2 * time.Second):
		_, _ = w.Write([]byte("\n"))
		t.Fatal("serial ReadLine still blocked after Ctrl-C")
	}
}
