//go:build windows

package plugins

import "syscall"

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleCP = kernel32.NewProc("GetConsoleOutputCP")
	procGetOEMCP     = kernel32.NewProc("GetOEMCP")
)

// systemCommandCodePage returns the code page cmd.exe uses for redirected
// output: the attached console's output code page when there is one, else the
// system OEM code page (both are 936 on a typical Chinese Windows).
func systemCommandCodePage() int {
	if r, _, _ := procGetConsoleCP.Call(); r != 0 {
		return int(r)
	}
	if r, _, _ := procGetOEMCP.Call(); r != 0 {
		return int(r)
	}
	return 0
}

func decodeCommandOutput(data []byte) string {
	return decodeTextForCodePage(data, systemCommandCodePage())
}
