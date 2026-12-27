//go:build windows

package win11menu

import (
	"crypto/sha1"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// ExplorerCommandVerb.dll compiled from win11menu/ExplorerCommandVerb.cpp
// for x64 (MinGW-w64) and ARM64 (zig c++ -target aarch64-windows-gnu).
//
//go:embed win11menu/ExplorerCommandVerb.dll
var win11MenuDLLx64 []byte

//go:embed win11menu/ExplorerCommandVerb_arm64.dll
var win11MenuDLLArm64 []byte

// Signed sparse packages built from the same AppxManifest.xml template with
// MakeAppx and signed with MakeAppx's companion SignTool using
// win11menu/MyGoPad.cer's private key. The package contains only the manifest
// and logos; the executable, COM DLL and target file are supplied through
// Add-AppxPackage -ExternalLocation, matching BowPad's package.msix.
//
//go:embed win11menu/package-x64.msix
var win11MenuMSIXx64 []byte

//go:embed win11menu/package-arm64.msix
var win11MenuMSIXArm64 []byte

// public certificate (DER) for the self-signed package signing key.
//
//go:embed win11menu/MyGoPad.cer
var win11MenuCert []byte

// win11MenuArtifactsFor returns the COM DLL and signed package for a Go
// architecture.
func win11MenuArtifactsFor(goarch string) (arch string, dll, msix []byte, ok bool) {
	switch goarch {
	case "amd64":
		return "x64", win11MenuDLLx64, win11MenuMSIXx64, true
	case "arm64":
		return "arm64", win11MenuDLLArm64, win11MenuMSIXArm64, true
	default:
		return "", nil, nil, false
	}
}

// win11MenuCertThumbprint returns the uppercase SHA-1 thumbprint of the
// embedded signing certificate.
func win11MenuCertThumbprint() (string, error) {
	cert, err := x509.ParseCertificate(win11MenuCert)
	if err != nil {
		return "", fmt.Errorf("parse MyGoPad signing certificate: %w", err)
	}
	sum := sha1.Sum(cert.Raw)
	return strings.ToUpper(hex.EncodeToString(sum[:])), nil
}

type rtlOSVersionInfoExW struct {
	Size             uint32
	MajorVersion     uint32
	MinorVersion     uint32
	BuildNumber      uint32
	PlatformID       uint32
	CSDVersion       [128]uint16
	ServicePackMajor uint16
	ServicePackMinor uint16
	SuiteMask        uint16
	ProductType      byte
	Reserved         byte
}

// windowsBuildNumber returns the Windows build number reported by
// ntdll!RtlGetVersion (unaffected by compatibility shims), or 0 when it
// cannot be queried.
func windowsBuildNumber() uint32 {
	ntdll := syscall.NewLazyDLL("ntdll.dll")
	proc := ntdll.NewProc("RtlGetVersion")
	if err := proc.Find(); err != nil {
		return 0
	}
	var info rtlOSVersionInfoExW
	info.Size = uint32(unsafe.Sizeof(info))
	status, _, _ := proc.Call(uintptr(unsafe.Pointer(&info)))
	if status != 0 {
		return 0
	}
	return info.BuildNumber
}

// isWindows11OrLater reports whether the modern Windows 11 Explorer context
// menu (build 22000 and later) can be registered.
func IsWindows11OrLater() bool {
	return windowsBuildNumber() >= win11MinBuild
}

// runWin11PowerShell runs a PowerShell command without a visible window and
// returns its trimmed combined output.
func runWin11PowerShell(script string) (string, error) {
	cmd := exec.Command("powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		if text != "" {
			return text, fmt.Errorf("%w: %s", err, text)
		}
		return text, err
	}
	return text, nil
}

// win11MenuPackageDir returns the per-user directory holding MyGoPad's
// sparse package files (%LOCALAPPDATA%\MyGoPad\Win11Menu).
func win11MenuPackageDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return "", fmt.Errorf("locate local app data directory: %w", err)
	}
	return filepath.Join(base, "MyGoPad", "Win11Menu"), nil
}

// removeWin11MenuPackageDir deletes the package directory, retrying briefly
// because dllhost may take a moment to unload ExplorerCommandVerb.dll after
// the package is unregistered.
func removeWin11MenuPackageDir(dir string) error {
	var err error
	for i := 0; i < 8; i++ {
		err = os.RemoveAll(dir)
		if err == nil {
			// Also remove the now-empty %LOCALAPPDATA%\MyGoPad parent; os.Remove
			// only succeeds when it is empty.
			_ = os.Remove(filepath.Dir(dir))
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	return err
}

// registerWin11ExplorerContextMenu builds the sparse package in the per-user
// package directory and registers it with Add-AppxPackage for the current
// user. It is a no-op on Windows versions before Windows 11.
// oneLine folds PowerShell error output into one compact line.
func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

// win11CertStoreHas reports whether thumb is present in a LocalMachine
// certificate store (Root or TrustedPeople). Reading machine stores needs no
// elevation.
func win11CertStoreHas(store, thumb string) bool {
	script := "if (Test-Path " + psQuote(`Cert:\LocalMachine\`+store+`\`+thumb) + ") { 'yes' } else { 'no' }"
	out, err := runWin11PowerShell(script)
	return err == nil && strings.TrimSpace(out) == "yes"
}

// win11CertTrustedMachine reports whether the signing certificate is trusted
// by the machine stores used by AppX deployment.
func win11CertTrustedMachine(thumb string) bool {
	return win11CertStoreHas("Root", thumb) && win11CertStoreHas("TrustedPeople", thumb)
}

// encodePowerShellCommand encodes a script for powershell.exe -EncodedCommand.
func encodePowerShellCommand(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, 0, len(u)*2)
	for _, c := range u {
		b = append(b, byte(c), byte(c>>8))
	}
	return base64.StdEncoding.EncodeToString(b)
}

// runElevatedPowerShell runs script in an elevated Windows PowerShell
// process. Windows shows its UAC consent prompt; if the user declines, an
// error is returned.
func runElevatedPowerShell(script string) (string, error) {
	encoded := encodePowerShellCommand(script)
	outer := "$ErrorActionPreference = 'Stop'; " +
		"$p = Start-Process -FilePath 'powershell.exe' -ArgumentList " +
		"@('-NoProfile','-NonInteractive','-ExecutionPolicy','Bypass','-EncodedCommand','" + encoded + "') " +
		"-Verb RunAs -WindowStyle Hidden -Wait -PassThru; if ($p) { exit $p.ExitCode } else { exit 1 }"
	out, err := runWin11PowerShell(outer)
	if err != nil {
		if out != "" {
			return out, fmt.Errorf("administrator approval failed or was canceled: %w: %s", err, oneLine(out))
		}
		return out, fmt.Errorf("administrator approval failed or was canceled: %w", err)
	}
	return out, nil
}

// ensureWin11CertificateTrusted installs the embedded self-signed signing
// certificate into the LocalMachine Root and TrustedPeople stores, which
// AppX deployment checks. It is only elevated when the certificate is not
// already trusted; installing it shows the standard UAC prompt.
func ensureWin11CertificateTrusted(cerPath, thumb string) error {
	if win11CertTrustedMachine(thumb) {
		return nil
	}
	inner := "& certutil.exe -f -addstore Root " + psQuote(cerPath) +
		"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; " +
		"& certutil.exe -f -addstore TrustedPeople " + psQuote(cerPath) +
		"; exit $LASTEXITCODE"
	if out, err := runElevatedPowerShell(inner); err != nil {
		if out != "" {
			return fmt.Errorf("trust MyGoPad signing certificate: %w", err)
		}
		return fmt.Errorf("trust MyGoPad signing certificate: %w", err)
	}
	if !win11CertTrustedMachine(thumb) {
		return fmt.Errorf("MyGoPad signing certificate was not added to the LocalMachine Root and TrustedPeople stores")
	}
	return nil
}

// removeWin11CertificateTrusted removes thumb from the LocalMachine Root and
// TrustedPeople stores, elevating if present.
func removeWin11CertificateTrusted(thumb string) error {
	parts := []string{"$ErrorActionPreference = 'SilentlyContinue'"}
	for _, store := range []string{"Root", "TrustedPeople"} {
		p := `Cert:\LocalMachine\` + store + `\` + thumb
		parts = append(parts, "if (Test-Path "+psQuote(p)+") { & certutil.exe -delstore "+store+" "+thumb+" | Out-Null }")
	}
	parts = append(parts, "exit 0")
	script := strings.Join(parts, "; ")
	if _, err := runElevatedPowerShell(script); err != nil {
		return fmt.Errorf("remove MyGoPad signing certificate from the machine trust stores: %w", err)
	}
	if win11CertStoreHas("Root", thumb) || win11CertStoreHas("TrustedPeople", thumb) {
		return fmt.Errorf("MyGoPad signing certificate is still present in a machine trust store")
	}
	return nil
}

// registerWin11ExplorerContextMenu builds the sparse package in the per-user
// package directory and registers it for the current user. The signed
// package.msix is tried first (matching BowPad's signed sparse package flow);
// its self-signed certificate is installed into the machine trust stores
// through a UAC-approved helper. If that does not complete (for example the
// UAC prompt is declined), the loose package registration is tried before
// leaving only the classic menu fallback.
func RegisterExplorerContextMenu(exePath string) error {
	if !IsWindows11OrLater() {
		return nil
	}
	arch, dll, msix, ok := win11MenuArtifactsFor(runtime.GOARCH)
	if !ok {
		return fmt.Errorf("the Windows 11 modern Explorer menu requires an amd64 or arm64 build (got %s)", runtime.GOARCH)
	}
	thumb, err := win11MenuCertThumbprint()
	if err != nil {
		return err
	}
	dir, err := win11MenuPackageDir()
	if err != nil {
		return err
	}
	// Remove any previous registration first so the old DLL and executable
	// are not locked while the package files are replaced.
	_, _ = runWin11PowerShell(win11RemovePackageScript())
	if err := removeWin11MenuPackageDir(dir); err != nil {
		return fmt.Errorf("clean Windows 11 menu package directory: %w", err)
	}
	if err := writeWin11MenuPackage(dir, exePath, dll, runtime.GOARCH); err != nil {
		return err
	}
	msixPath := filepath.Join(dir, win11SignedPackageFile(arch))
	cerPath := filepath.Join(dir, "MyGoPad.cer")
	if err := os.WriteFile(msixPath, msix, 0o644); err != nil {
		_ = removeWin11MenuPackageDir(dir)
		return fmt.Errorf("write signed MSIX sparse package: %w", err)
	}
	if err := os.WriteFile(cerPath, win11MenuCert, 0o644); err != nil {
		_ = removeWin11MenuPackageDir(dir)
		return fmt.Errorf("write signing certificate: %w", err)
	}

	var signedErr error
	if err := ensureWin11CertificateTrusted(cerPath, thumb); err != nil {
		signedErr = fmt.Errorf("trust signing certificate: %w", err)
	} else if out, err := runWin11PowerShell(win11AddSignedPackageScript(msixPath, dir)); err != nil {
		if out != "" {
			signedErr = fmt.Errorf("register signed MSIX sparse package: %w: %s", err, oneLine(out))
		} else {
			signedErr = fmt.Errorf("register signed MSIX sparse package: %w", err)
		}
	} else {
		notifyShellAssocChanged()
		return nil
	}

	// Fall back to the loose sparse package when signed deployment could not
	// complete. It still gives the modern menu on systems that allow
	// development/sideloading registration.
	manifest := filepath.Join(dir, "AppxManifest.xml")
	if out, err := runWin11PowerShell(win11AddPackageScript(manifest, dir)); err != nil {
		_, _ = runWin11PowerShell(win11RemovePackageScript())
		_ = removeWin11MenuPackageDir(dir)
		msg := fmt.Sprintf("signed MSIX registration failed (%v); loose package fallback failed: %v", signedErr, err)
		if out != "" {
			msg += ": " + oneLine(out)
		}
		return errors.New(msg)
	}
	notifyShellAssocChanged()
	return nil
}

// unregisterWin11ExplorerContextMenu removes the sparse package, its
// per-user package files, and the MyGoPad signing certificate from the
// machine trust stores when present. Missing entries are not errors.
func UnregisterExplorerContextMenu() error {
	if !IsWindows11OrLater() {
		return nil
	}
	var errs []error
	if _, removeErr := runWin11PowerShell(win11RemovePackageScript()); removeErr != nil {
		errs = append(errs, fmt.Errorf("remove MSIX sparse package: %w", removeErr))
	}
	if thumb, err := win11MenuCertThumbprint(); err == nil {
		if win11CertStoreHas("Root", thumb) || win11CertStoreHas("TrustedPeople", thumb) {
			if err := removeWin11CertificateTrusted(thumb); err != nil {
				errs = append(errs, err)
			}
		}
	}
	if dir, dirErr := win11MenuPackageDir(); dirErr == nil {
		_ = removeWin11MenuPackageDir(dir)
	}
	notifyShellAssocChanged()
	return errors.Join(errs...)
}

var (
	win11Shell32            = syscall.NewLazyDLL("shell32.dll")
	procWin11SHChangeNotify = win11Shell32.NewProc("SHChangeNotify")
)

// notifyShellAssocChanged tells Explorer to refresh file associations and
// context menus after registering or removing entries.
func notifyShellAssocChanged() {
	procWin11SHChangeNotify.Call(0x08000000, 0, 0, 0)
}
