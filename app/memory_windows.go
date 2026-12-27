//go:build windows

package app

import (
	"syscall"
	"unsafe"
)

// memoryStatusEx mirrors Windows' MEMORYSTATUSEX structure.
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var procGlobalMemoryStatusEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")

// availableMemoryBytes returns available physical memory bounded by available
// commit (physical + page file), or 0 when the query is unavailable.
func availableMemoryBytes() uint64 {
	m, ok := queryMemoryStatus()
	if !ok {
		return 0
	}
	avail := m.AvailPhys
	if m.AvailPageFile > 0 && m.AvailPageFile < avail {
		avail = m.AvailPageFile
	}
	return avail
}

// totalMemoryBytes returns the system's physical memory, or 0 when unavailable.
func totalMemoryBytes() uint64 {
	m, ok := queryMemoryStatus()
	if !ok {
		return 0
	}
	return m.TotalPhys
}

func queryMemoryStatus() (memoryStatusEx, bool) {
	var m memoryStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m)))
	if r == 0 {
		return m, false
	}
	return m, true
}
