//go:build !windows

package process

import (
	"os/exec"
	"syscall"
)

// isolate starts the tool in its own process group so cancellation also stops
// the compilers and test binaries it spawned.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
