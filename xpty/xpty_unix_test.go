//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris
// +build darwin dragonfly freebsd linux netbsd openbsd solaris

package xpty

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestUnixPtyStartControllingTerminal(t *testing.T) {
	p, err := NewUnixPty(80, 24)
	if err != nil {
		t.Fatalf("new pty: %v", err)
	}
	defer p.Close() //nolint:errcheck

	// Opening /dev/tty is not enough: the child can inherit the test
	// runner's controlling terminal. The helper checks that its stdin, the
	// new PTY slave, is its controlling terminal and that it leads the
	// session.
	cmd := exec.Command(os.Args[0], "-test.run=^TestCttyHelperProcess$")
	cmd.Env = append(os.Environ(), "GO_WANT_CTTY_HELPER=1")
	if err := p.Start(cmd); err != nil {
		t.Fatalf("start: %v", err)
	}

	out := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		b := make([]byte, 256)
		for !strings.Contains(buf.String(), "CTTY-END") {
			n, err := p.Read(b)
			buf.Write(b[:n])
			if err != nil {
				break
			}
		}
		out <- buf.String()
	}()

	select {
	case s := <-out:
		if !strings.Contains(s, "CTTY-OK") {
			t.Fatalf("expected the PTY slave as controlling terminal, got %q", s)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out")
	}
	_ = cmd.Wait()
}

// TestCttyHelperProcess is not a real test; it runs when the test binary is
// re-executed by TestUnixPtyStartControllingTerminal.
func TestCttyHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_CTTY_HELPER") != "1" {
		return
	}
	pid := os.Getpid()
	sid, sidErr := unix.Getsid(0)
	// TIOCGPGRP on fd 0 fails with ENOTTY unless fd 0 is the caller's
	// controlling terminal.
	fg, fgErr := unix.IoctlGetInt(0, unix.TIOCGPGRP)
	pgrp, pgrpErr := unix.Getpgid(0)
	if sidErr == nil && sid == pid && fgErr == nil && pgrpErr == nil && fg == pgrp {
		fmt.Println("CTTY-OK CTTY-END")
	} else {
		fmt.Printf("CTTY-FAIL pid=%d sid=%d (%v) fg=%d (%v) pgrp=%d (%v) CTTY-END\n",
			pid, sid, sidErr, fg, fgErr, pgrp, pgrpErr)
	}
	os.Exit(0)
}
