//go:build !linux && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd && !windows

package rsts

import (
	"io"
	"os"
)

func attachConsoleTerm() (t terminal, out io.Writer, restore func()) {
	st := newStdTerm()
	return st, os.Stdout, nil
}
