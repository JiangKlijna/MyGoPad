package win11menu

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWin11MenuArchAndManifest(t *testing.T) {
	cases := map[string]string{
		"amd64": "x64",
		"arm64": "arm64",
		"386":   "x86",
		"other": "neutral",
	}
	for goarch, want := range cases {
		if got := win11MenuArch(goarch); got != want {
			t.Errorf("win11MenuArch(%q) = %q, want %q", goarch, got, want)
		}
	}
	manifest := win11MenuManifest("amd64")
	for _, want := range []string{
		`<Identity Name="MyGoPad.ShellMenu" ProcessorArchitecture="x64" Publisher="CN=MyGoPad" Version="1.0.0.0" />`,
		`<uap10:AllowExternalContent>true</uap10:AllowExternalContent>`,
		`Category="windows.fileExplorerContextMenus"`,
		`<desktop5:ItemType Type="*">`,
		`<desktop5:Verb Id="MyGoPad" Clsid="B5C3E1A2-7D4F-4E8B-9A6C-2F1D3E4A5B6C" />`,
		`Category="windows.comServer"`,
		`<com:SurrogateServer DisplayName="MyGoPad Context Menu Handler">`,
		`<com:Class Id="B5C3E1A2-7D4F-4E8B-9A6C-2F1D3E4A5B6C" Path="ExplorerCommandVerb.dll" ThreadingModel="STA" />`,
		`<Application Id="MyGoPad" Executable="mygopad.exe"`,
		`<rescap:Capability Name="runFullTrust" />`,
		`<rescap:Capability Name="unvirtualizedResources" />`,
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("manifest missing %q", want)
		}
	}
	if strings.Contains(manifest, `Type="Directory"`) {
		t.Errorf("manifest should only register files, not folders")
	}
	for arch, want := range map[string]string{"arm64": `ProcessorArchitecture="arm64"`, "386": `ProcessorArchitecture="x86"`} {
		if m := win11MenuManifest(arch); !strings.Contains(m, want) {
			t.Errorf("manifest(%s) missing %q", arch, want)
		}
	}
}

func TestWin11MenuLogos(t *testing.T) {
	for _, size := range []int{44, 50, 150} {
		data := win11LogoPNG(size)
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("logo %d is not a valid PNG: %v", size, err)
		}
		if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
			t.Errorf("logo %d bounds = %dx%d", size, b.Dx(), b.Dy())
		}
		// Inside the rounded black background, and some pixels are white (gopher
		// eyes/teeth and page highlights).
		r, g, b, a := img.At(size/8, size/2).RGBA()
		if a < 0xF0 || r>>8 < 0x08 || r>>8 > 0x14 || g>>8 < 0x0C || g>>8 > 0x18 || b>>8 < 0x10 || b>>8 > 0x20 {
			t.Errorf("logo %d background = %02x%02x%02x alpha %02x, want dark (#0B0F14)", size, r>>8, g>>8, b>>8, a>>8)
		}
		white := 0
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				rr, gg, bb, _ := img.At(x, y).RGBA()
				if rr>>8 == 0xFF && gg>>8 == 0xFF && bb>>8 == 0xFF {
					white++
				}
			}
		}
		if white == 0 {
			t.Errorf("logo %d has no white mark pixels", size)
		}
	}
}

func TestWriteWin11MenuPackage(t *testing.T) {
	dir := t.TempDir()
	srcDir := t.TempDir()
	exe := filepath.Join(srcDir, "mygopad.exe")
	const exeContent = "fake-executable-payload"
	if err := os.WriteFile(exe, []byte(exeContent), 0o755); err != nil {
		t.Fatal(err)
	}
	dll := []byte("fake-dll-payload")
	pkg := filepath.Join(dir, "Win11Menu")
	if err := writeWin11MenuPackage(pkg, exe, dll, "amd64"); err != nil {
		t.Fatalf("writeWin11MenuPackage: %v", err)
	}
	manifest, err := os.ReadFile(filepath.Join(pkg, "AppxManifest.xml"))
	if err != nil || !strings.Contains(string(manifest), `ProcessorArchitecture="x64"`) || !strings.Contains(string(manifest), win11CommandCLSID) {
		t.Errorf("manifest = %q, %v", manifest, err)
	}
	gotDLL, err := os.ReadFile(filepath.Join(pkg, "ExplorerCommandVerb.dll"))
	if err != nil || !bytes.Equal(gotDLL, dll) {
		t.Errorf("staged DLL = %q, %v; want %q", gotDLL, err, dll)
	}
	gotExe, err := os.ReadFile(filepath.Join(pkg, "mygopad.exe"))
	if err != nil || string(gotExe) != exeContent {
		t.Errorf("staged exe = %q, %v; want %q", gotExe, err, exeContent)
	}
	target, err := os.ReadFile(filepath.Join(pkg, "ExplorerCommandTarget.txt"))
	if err != nil || strings.TrimSpace(string(target)) != exe {
		t.Errorf("target file = %q, %v; want %q", target, err, exe)
	}
	for name, size := range map[string]int{
		filepath.Join("Assets", "Square44x44Logo.png"):   44,
		filepath.Join("Assets", "Square150x150Logo.png"): 150,
		filepath.Join("Assets", "StoreLogo.png"):         50,
	} {
		data, err := os.ReadFile(filepath.Join(pkg, name))
		if err != nil {
			t.Errorf("missing asset %s: %v", name, err)
			continue
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil || img.Bounds().Dx() != size {
			t.Errorf("asset %s invalid: %v", name, err)
		}
	}
	// Rewriting an existing package directory replaces stale files.
	if err := writeWin11MenuPackage(pkg, exe, []byte("second-dll"), "arm64"); err != nil {
		t.Fatalf("rewrite package: %v", err)
	}
	manifest, _ = os.ReadFile(filepath.Join(pkg, "AppxManifest.xml"))
	if !strings.Contains(string(manifest), `ProcessorArchitecture="arm64"`) {
		t.Errorf("rewritten manifest missing arm64 architecture")
	}
	gotDLL, _ = os.ReadFile(filepath.Join(pkg, "ExplorerCommandVerb.dll"))
	if string(gotDLL) != "second-dll" {
		t.Errorf("rewritten DLL = %q", gotDLL)
	}

	if err := writeWin11MenuPackage(pkg, exe, nil, "amd64"); err == nil {
		t.Errorf("empty DLL should be rejected")
	}
	if err := writeWin11MenuPackage(pkg, "", dll, "amd64"); err == nil {
		t.Errorf("empty executable path should be rejected")
	}
	if err := writeWin11MenuPackage(pkg, filepath.Join(srcDir, "missing.exe"), dll, "amd64"); err == nil {
		t.Errorf("missing executable should be rejected")
	}
}

func TestWin11MenuPowerShellScripts(t *testing.T) {
	if got, want := psQuote("C:\\a b\\it's"), "'C:\\a b\\it''s'"; got != want {
		t.Errorf("psQuote = %q, want %q", got, want)
	}
	manifest := `C:\Users\O'Brien\AppData\Local\MyGoPad\Win11Menu\AppxManifest.xml`
	dir := `C:\Users\O'Brien\AppData\Local\MyGoPad\Win11Menu`
	add := win11AddPackageScript(manifest, dir)
	for _, want := range []string{
		"Add-AppxPackage -Register '" + `C:\Users\O''Brien\AppData\Local\MyGoPad\Win11Menu\AppxManifest.xml` + "'",
		"-ExternalLocation '" + `C:\Users\O''Brien\AppData\Local\MyGoPad\Win11Menu` + "'",
		"-ErrorAction Stop",
	} {
		if !strings.Contains(add, want) {
			t.Errorf("add script missing %q:\n%s", want, add)
		}
	}
	signed := win11AddSignedPackageScript(`C:\Users\O'Brien\AppData\Local\MyGoPad\Win11Menu\package-x64.msix`, dir)
	for _, want := range []string{
		"Add-AppxPackage -Path '" + `C:\Users\O''Brien\AppData\Local\MyGoPad\Win11Menu\package-x64.msix` + "'",
		"-ExternalLocation '" + `C:\Users\O''Brien\AppData\Local\MyGoPad\Win11Menu` + "'",
		"-ErrorAction Stop",
	} {
		if !strings.Contains(signed, want) {
			t.Errorf("signed add script missing %q:\n%s", want, signed)
		}
	}
	if got := win11SignedPackageFile("x64"); got != "package-x64.msix" {
		t.Errorf("win11SignedPackageFile(x64) = %q", got)
	}
	if got := win11SignedPackageFile("arm64"); got != "package-arm64.msix" {
		t.Errorf("win11SignedPackageFile(arm64) = %q", got)
	}
	remove := win11RemovePackageScript()
	for _, want := range []string{"Get-AppxPackage -Name 'MyGoPad.ShellMenu'", "Remove-AppxPackage", "$ErrorActionPreference = 'Stop'"} {
		if !strings.Contains(remove, want) {
			t.Errorf("remove script missing %q:\n%s", want, remove)
		}
	}
}
