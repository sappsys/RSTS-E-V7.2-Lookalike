//go:build linux || darwin || dragonfly || freebsd || netbsd || openbsd

package rsts

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// pollRead takes whatever is already waiting on the line. Serial devices
// are opened non-blocking and sit under Go's poller, so a deadline is
// enough. The console TTY is not; unix.Poll peeks without blocking.
func pollRead(f *os.File, buf []byte) (int, error) {
	if err := f.SetReadDeadline(time.Now().Add(time.Millisecond)); err != nil {
		return pollTTY(f, buf)
	}
	defer f.SetReadDeadline(time.Time{})
	return f.Read(buf)
}

func pollTTY(f *os.File, buf []byte) (int, error) {
	if f == nil {
		return 0, os.ErrDeadlineExceeded
	}
	fd := int(f.Fd())
	pfd := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	n, err := unix.Poll(pfd, 0)
	if err != nil || n <= 0 {
		return 0, os.ErrDeadlineExceeded
	}
	return unix.Read(fd, buf)
}
