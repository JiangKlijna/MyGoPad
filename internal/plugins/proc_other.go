//go:build !windows

package plugins

import "os/exec"

// hideCommandWindow is a no-op outside Windows, where commands do not create
// console windows for GUI processes.
func hideCommandWindow(cmd *exec.Cmd) {}
