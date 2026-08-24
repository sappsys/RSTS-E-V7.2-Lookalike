//go:build unix

package rsts

import (
	"os"
	"syscall"
)

func relaunch(exe string) error {
	return syscall.Exec(exe, os.Args, os.Environ())
}
