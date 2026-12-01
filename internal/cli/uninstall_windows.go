//go:build windows

package cli

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

func removeExecutable(path string) (bool, error) {
	// Direct removal works when the target isn't locked (e.g. unit tests);
	// a running Windows binary is locked until the process exits, so fall back
	// to a hidden cmd.exe helper that retries deletion briefly after exit.
	if err := os.Remove(path); err == nil {
		return false, nil
	}

	cmdPath := os.Getenv("ComSpec")
	if cmdPath == "" {
		cmdPath = "cmd.exe"
	}
	cmd := exec.Command(cmdPath)
	cmd.Env = append(os.Environ(), "LOGGY_UNINSTALL_TARGET="+path)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | createNoWindow,
		CmdLine:       `cmd.exe /c for /L %i in (1,1,20) do @(del /f /q "%LOGGY_UNINSTALL_TARGET%" >nul 2>&1 & if not exist "%LOGGY_UNINSTALL_TARGET%" (exit 0) else (ping -n 2 127.0.0.1 >nul))`,
	}
	if err := cmd.Start(); err != nil {
		return false, fmt.Errorf("schedule removal of %s: %w", path, err)
	}
	return true, nil
}
