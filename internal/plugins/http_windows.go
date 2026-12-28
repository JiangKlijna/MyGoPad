//go:build windows

package plugins

import (
	"fmt"
	"strconv"
	"syscall"
	"unsafe"
)

var (
	winhttp                    = syscall.NewLazyDLL("winhttp.dll")
	procWinHTTPOpen            = winhttp.NewProc("WinHttpOpen")
	procWinHTTPConnect         = winhttp.NewProc("WinHttpConnect")
	procWinHTTPOpenRequest     = winhttp.NewProc("WinHttpOpenRequest")
	procWinHTTPSendRequest     = winhttp.NewProc("WinHttpSendRequest")
	procWinHTTPReceiveResponse = winhttp.NewProc("WinHttpReceiveResponse")
	procWinHTTPQueryHeaders    = winhttp.NewProc("WinHttpQueryHeaders")
	procWinHTTPQueryDataAvail  = winhttp.NewProc("WinHttpQueryDataAvailable")
	procWinHTTPReadData        = winhttp.NewProc("WinHttpReadData")
	procWinHTTPCloseHandle     = winhttp.NewProc("WinHttpCloseHandle")
	procWinHTTPSetTimeouts     = winhttp.NewProc("WinHttpSetTimeouts")
)

const (
	winhttpAccessTypeDefaultProxy = 0
	winhttpFlagSecure             = 0x00800000
	winhttpQueryStatusCode        = 19
	winhttpQueryLocation          = 35
	winhttpQueryFlagNumber        = 0x20000000
)

func winHTTPErr(e error) error {
	if errno, ok := e.(syscall.Errno); ok && errno == 0 {
		return fmt.Errorf("WinHTTP request failed")
	}
	return e
}

func httpGetOncePlatform(u parsedHTTPURL, raw string) (HTTPResult, string, error) {
	ua, err := syscall.UTF16PtrFromString("MyGoPad/1.0")
	if err != nil {
		return HTTPResult{}, "", err
	}
	session, _, lastErr := procWinHTTPOpen.Call(uintptr(unsafe.Pointer(ua)), winhttpAccessTypeDefaultProxy, 0, 0, 0)
	if session == 0 {
		return HTTPResult{}, "", winHTTPErr(lastErr)
	}
	defer procWinHTTPCloseHandle.Call(session)
	procWinHTTPSetTimeouts.Call(session, httpTimeout*1000, httpTimeout*1000, httpTimeout*1000, httpTimeout*1000)

	hostPtr, err := syscall.UTF16PtrFromString(u.host)
	if err != nil {
		return HTTPResult{}, "", err
	}
	port, _ := strconv.Atoi(u.port)
	connect, _, lastErr := procWinHTTPConnect.Call(session, uintptr(unsafe.Pointer(hostPtr)), uintptr(port), 0)
	if connect == 0 {
		return HTTPResult{}, "", winHTTPErr(lastErr)
	}
	defer procWinHTTPCloseHandle.Call(connect)

	verbPtr, err := syscall.UTF16PtrFromString("GET")
	if err != nil {
		return HTTPResult{}, "", err
	}
	pathPtr, err := syscall.UTF16PtrFromString(u.requestURI)
	if err != nil {
		return HTTPResult{}, "", err
	}
	var flags uintptr
	if u.scheme == "https" {
		flags = winhttpFlagSecure
	}
	req, _, lastErr := procWinHTTPOpenRequest.Call(connect,
		uintptr(unsafe.Pointer(verbPtr)), uintptr(unsafe.Pointer(pathPtr)), 0, 0, 0, flags)
	if req == 0 {
		return HTTPResult{}, "", winHTTPErr(lastErr)
	}
	defer procWinHTTPCloseHandle.Call(req)

	if r, _, lastErr := procWinHTTPSendRequest.Call(req, 0, 0, 0, 0, 0, 0); r == 0 {
		return HTTPResult{}, "", winHTTPErr(lastErr)
	}
	if r, _, lastErr := procWinHTTPReceiveResponse.Call(req, 0); r == 0 {
		return HTTPResult{}, "", winHTTPErr(lastErr)
	}

	var status uint32
	size := uintptr(unsafe.Sizeof(status))
	if r, _, lastErr := procWinHTTPQueryHeaders.Call(req,
		winhttpQueryStatusCode|winhttpQueryFlagNumber, 0,
		uintptr(unsafe.Pointer(&status)), uintptr(unsafe.Pointer(&size)), 0); r == 0 {
		return HTTPResult{}, "", winHTTPErr(lastErr)
	}

	locPtr := func() string {
		buf := make([]uint16, 2048)
		n := uintptr(len(buf) * 2)
		r, _, _ := procWinHTTPQueryHeaders.Call(req, winhttpQueryLocation, 0,
			uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0)
		if r == 0 || n < 2 {
			return ""
		}
		return syscall.UTF16ToString(buf[:n/2])
	}
	if isRedirect(int(status)) {
		if loc := locPtr(); loc != "" {
			return HTTPResult{Status: int(status)}, loc, nil
		}
	}

	var out []byte
	buf := make([]byte, 32<<10)
	for len(out) < httpMaxBody {
		var avail uint32
		if r, _, lastErr := procWinHTTPQueryDataAvail.Call(req, uintptr(unsafe.Pointer(&avail))); r == 0 {
			return HTTPResult{}, "", winHTTPErr(lastErr)
		}
		if avail == 0 {
			break
		}
		want := int(avail)
		if want > len(buf) {
			want = len(buf)
		}
		if remain := httpMaxBody - len(out); want > remain {
			want = remain
		}
		var read uint32
		if r, _, lastErr := procWinHTTPReadData.Call(req, uintptr(unsafe.Pointer(&buf[0])),
			uintptr(want), uintptr(unsafe.Pointer(&read))); r == 0 {
			return HTTPResult{}, "", winHTTPErr(lastErr)
		}
		if read == 0 {
			break
		}
		out = append(out, buf[:read]...)
	}
	return HTTPResult{Status: int(status), Body: string(out)}, "", nil
}
