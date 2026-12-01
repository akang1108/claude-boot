package main

import (
	"os/exec"
	"syscall"
)

// Launch replaces the current process with `claude`, passing env. Not unit-tested
// (it never returns on success).
func Launch(env []string) error {
	path, err := exec.LookPath("claude")
	if err != nil {
		return err
	}
	return syscall.Exec(path, []string{"claude"}, env)
}
