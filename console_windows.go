//go:build windows

package rsts

import (
	"io"
	"os"

	"golang.org/x/term"
)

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
