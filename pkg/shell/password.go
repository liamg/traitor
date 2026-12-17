package shell

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/creack/pty"
	"github.com/liamg/traitor/internal/pipe"
	"github.com/liamg/traitor/pkg/logger"
	"golang.org/x/crypto/ssh/terminal"
)

// standardPath is appended to the child's PATH so that sh and su resolve even
// when traitor was launched with an empty or minimal environment.
const standardPath = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

// findShell resolves an absolute path to a shell, falling back to well-known
// locations so we never depend on PATH containing sh (see issue #144).
func findShell() string {
	if p, err := exec.LookPath("sh"); err == nil {
		return p
	}
	for _, c := range []string{"/bin/sh", "/usr/bin/sh", "/bin/bash", "/usr/bin/bash"} {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return "sh"
}

// withStandardPath returns env with the standard system directories merged into
// PATH, so commands spawned by the shell (e.g. su) can be found.
func withStandardPath(env []string) []string {
	for i, e := range env {
		if strings.HasPrefix(e, "PATH=") {
			if v := strings.TrimPrefix(e, "PATH="); v != "" {
				env[i] = "PATH=" + v + ":" + standardPath
			} else {
				env[i] = "PATH=" + standardPath
			}
			return env
		}
	}
	return append(env, "PATH="+standardPath)
}

func WithPassword(username, password string, log logger.Logger) error {
	log.Printf("Setting up tty...")

	cmd := exec.Command(findShell(), "-c", fmt.Sprintf("su - %s", username))
	cmd.Env = withStandardPath(os.Environ())

	// Start the command with a pty.
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return err
	}
	// Make sure to close the pty at the end.
	defer func() { _ = ptmx.Close() }() // Best effort.

	// Handle pty size.
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	go func() {
		for range ch {
			_ = pty.InheritSize(os.Stdin, ptmx)
		}
	}()
	ch <- syscall.SIGWINCH // Initial resize.

	// Set stdin in raw mode.
	oldState, err := terminal.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}
	defer func() { _ = terminal.Restore(int(os.Stdin.Fd()), oldState) }() // Best effort.

	lockable := pipe.NewLockable(ptmx)

	log.Printf("Attempting authentication as %s...", username)
	if err := lockable.WaitForString("Password:", time.Second*2); err == nil {
		_ = lockable.Flush()
		if _, err := ptmx.Write([]byte(fmt.Sprintf("%s\n", password))); err != nil {
			return err
		}
		if err := lockable.WaitForString("#", time.Second*8); err != nil {
			_ = lockable.Flush()
			return fmt.Errorf("invalid password")
		}
		time.Sleep(time.Millisecond * 100)
	} else {
		return err
	}
	log.Printf("Authenticated as %s!", username)

	// Copy stdin to the pty and the pty to stdout.
	go func() { _, _ = io.Copy(ptmx, os.Stdin) }()
	_, _ = io.Copy(os.Stdout, lockable)
	return nil
}
