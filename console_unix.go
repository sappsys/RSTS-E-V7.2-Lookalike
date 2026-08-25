//go:build linux || darwin || dragonfly || freebsd || netbsd || openbsd

package rsts

import (
	"io"
	"os"

	"golang.org/x/term"
)

// attachConsoleTerm puts a real TTY in raw mode and drives it the same
// way as a serial line: one byte at a time, our echo, Ctrl-C is a
// character. Cooked stdin only finishes a read on Enter, which is why
// Ctrl-C at INPUT used to sit there until the user hit Return.
func attachConsoleTerm() (t terminal, out io.Writer, restore func()) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		st := newStdTerm()
		return st, os.Stdout, nil
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		st := newStdTerm()
		return st, os.Stdout, nil
	}
	st := newSerialTerm(os.Stdin)
	return st, st, func() {
		_ = term.Restore(fd, state)
	}
}
