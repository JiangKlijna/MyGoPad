//go:build windows

package win11menu

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"io"
	"strings"
	"testing"
	"unicode/utf16"
)

func peMachine(data []byte) uint16 {
	if len(data) < 0x40 || string(data[:2]) != "MZ" {
		return 0
	}
	pe := int(binary.LittleEndian.Uint32(data[0x3c:]))
	if pe < 0 || pe+6 > len(data) {
		return 0
	}
	return binary.LittleEndian.Uint16(data[pe+4:])
}

func TestWindowsBuildNumberAndWin11Detection(t *testing.T) {
	build := windowsBuildNumber()
	if build == 0 {
		t.Fatal("windowsBuildNumber returned 0")
	}
	if got, want := IsWindows11OrLater(), build >= win11MinBuild; got != want {
		t.Errorf("IsWindows11OrLater() = %v for build %d, want %v", got, build, want)
	}
	// Embedded COM DLLs must be PE images for their architectures.
	if len(win11MenuDLLx64) < 4096 || peMachine(win11MenuDLLx64) != 0x8664 {
		t.Errorf("embedded x64 ExplorerCommandVerb.dll size=%d machine=0x%04X", len(win11MenuDLLx64), peMachine(win11MenuDLLx64))
	}
	if len(win11MenuDLLArm64) < 4096 || peMachine(win11MenuDLLArm64) != 0xAA64 {
		t.Errorf("embedded ARM64 ExplorerCommandVerb.dll size=%d machine=0x%04X", len(win11MenuDLLArm64), peMachine(win11MenuDLLArm64))
	}
}

func TestWin11SignedPackageArtifacts(t *testing.T) {
	// The embedded certificate is our self-signed CN=MyGoPad code signing
	// cert; its thumbprint matches the artifacts' signing identity.
	cert, err := x509.ParseCertificate(win11MenuCert)
	if err != nil {
		t.Fatalf("parse embedded certificate: %v", err)
	}
	if cert.Subject.CommonName != "MyGoPad" || cert.Subject.String() != "CN=MyGoPad" {
		t.Errorf("certificate subject = %q, want CN=MyGoPad", cert.Subject.String())
	}
	wantThumb := strings.ToUpper(hex.EncodeToString(func() []byte { s := sha1.Sum(cert.Raw); return s[:] }()))
	gotThumb, err := win11MenuCertThumbprint()
	if err != nil || gotThumb != wantThumb || len(gotThumb) != 40 {
		t.Errorf("thumbprint = %q, %v; want %q", gotThumb, err, wantThumb)
	}

	cases := []struct {
		goarch   string
		arch     string
		machine  uint16
		msixSize int
		dllSize  int
	}{
		{"amd64", "x64", 0x8664, len(win11MenuMSIXx64), len(win11MenuDLLx64)},
		{"arm64", "arm64", 0xAA64, len(win11MenuMSIXArm64), len(win11MenuDLLArm64)},
	}
	for _, c := range cases {
		arch, dll, msix, ok := win11MenuArtifactsFor(c.goarch)
		if !ok || arch != c.arch {
			t.Fatalf("artifacts for %s = arch %q ok=%v, want %s", c.goarch, arch, ok, c.arch)
		}
		if peMachine(dll) != c.machine {
			t.Errorf("%s DLL machine = 0x%04X, want 0x%04X", c.goarch, peMachine(dll), c.machine)
		}
		if len(msix) < 2000 || len(dll) < 4096 {
			t.Errorf("%s artifacts too small: msix=%d dll=%d", c.goarch, len(msix), len(dll))
		}
		zr, err := zip.NewReader(bytes.NewReader(msix), int64(len(msix)))
		if err != nil {
			t.Fatalf("%s msix is not a zip: %v", c.goarch, err)
		}
		files := map[string][]byte{}
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("%s open %s: %v", c.goarch, f.Name, err)
			}
			data, _ := io.ReadAll(rc)
			rc.Close()
			files[strings.ReplaceAll(f.Name, "\\", "/")] = data
		}
		for _, need := range []string{"AppxManifest.xml", "AppxBlockMap.xml", "AppxSignature.p7x", "[Content_Types].xml", "Assets/Square44x44Logo.png", "Assets/Square150x150Logo.png", "Assets/StoreLogo.png"} {
			if len(files[need]) == 0 {
				t.Errorf("%s msix missing %s", c.goarch, need)
			}
		}
		manifest := string(files["AppxManifest.xml"])
		for _, want := range []string{
			`Name="MyGoPad.ShellMenu"`,
			`ProcessorArchitecture="` + c.arch + `"`,
			`Publisher="CN=MyGoPad"`,
			`Version="1.0.0.0"`,
			`uap10:AllowExternalContent>true`,
			`desktop5:Verb Id="MyGoPad" Clsid="` + win11CommandCLSID + `"`,
			`com:Class Id="` + win11CommandCLSID + `" Path="ExplorerCommandVerb.dll" ThreadingModel="STA"`,
			`Executable="mygopad.exe"`,
		} {
			if !strings.Contains(manifest, want) {
				t.Errorf("%s manifest missing %q", c.goarch, want)
			}
		}
		// AppxSignature.p7x starts with the "PKCX" signature header followed
		// by a PKCS#7 SignedData blob.
		if sig := files["AppxSignature.p7x"]; len(sig) < 500 || string(sig[:4]) != "PKCX" || sig[4] != 0x30 {
			t.Errorf("%s AppxSignature.p7x size=%d prefix=%q", c.goarch, len(sig), sig[:min(4, len(sig))])
		}
	}
	if _, _, _, ok := win11MenuArtifactsFor("386"); ok {
		t.Errorf("386 should not have Windows 11 menu artifacts")
	}

	// The elevated helper's encoded command decodes to the same UTF-16LE
	// PowerShell script.
	script := "& certutil.exe -f -addstore Root 'C:\\a b\\c.cer'"
	raw, err := base64.StdEncoding.DecodeString(encodePowerShellCommand(script))
	if err != nil {
		t.Fatal(err)
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(raw[i*2:])
	}
	if got := string(utf16.Decode(u)); got != script {
		t.Errorf("encoded command decodes to %q, want %q", got, script)
	}
}
