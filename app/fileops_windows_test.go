//go:build windows

package app

import (
	"testing"
	"unsafe"
)

func TestWindowsFileOpsStructAndStubs(t *testing.T) {
	want := uintptr(32)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		want = 56
	}
	if got := unsafe.Sizeof(shFileOpStructW{}); got != want {
		t.Errorf("sizeof(shFileOpStructW) = %d, want %d", got, want)
	}
	if !platformFilePropertiesSupported() {
		t.Errorf("platformFilePropertiesSupported() = false on Windows")
	}
	if err := platformTrashFile(""); err == nil {
		t.Errorf("platformTrashFile(\"\") should fail")
	}
	if err := platformShowFileProperties(""); err == nil {
		t.Errorf("platformShowFileProperties(\"\") should fail")
	}
}
