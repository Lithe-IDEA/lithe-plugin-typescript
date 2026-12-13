//go:build windows

package process

import (
	"os/exec"
	"strconv"
	"syscall"
)

// createNoWindow gives console tools a hidden console that their children
// inherit, so builds do not flash windows.
const createNoWindow = 0x08000000

// isolate makes cancellation stop the whole process tree, since Windows does
// not end children with their parent.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow | syscall.CREATE_NEW_PROCESS_GROUP}
	cmd.Cancel = func() error {
		kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
		kill.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
		if kill.Run() != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
}
