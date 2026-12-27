package win11menu

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jiangklijna/MyGoPad/internal/branding"
)

// Windows 11 modern Explorer context menu support.
//
// The modern ("top-level") Windows 11 context menu is only available to apps
// with package identity. MyGoPad therefore generates and registers an MSIX
// sparse package for the current user. The package manifest declares a
// windows.fileExplorerContextMenus extension for "*" and a packaged COM
// surrogate server (ExplorerCommandVerb.dll) implementing IExplorerCommand.
// The DLL source is in app/win11menu/ExplorerCommandVerb.cpp; its compiled
// form is embedded in the Windows build and extracted into the per-user
// package directory when the command is registered.
//
// The package is a loose sparse package registered with Add-AppxPackage
// -Register -ExternalLocation (the same package layout BowPad's
// PackageRegistration helper produces from its signed package.msix).

const (
	win11CommandCLSID     = "B5C3E1A2-7D4F-4E8B-9A6C-2F1D3E4A5B6C"
	win11PackageName      = "MyGoPad.ShellMenu"
	win11PackageVersion   = "1.0.0.0"
	win11PackagePublisher = "CN=MyGoPad"
	win11PackageMinOS     = "10.0.19000.0"
	win11PackageMaxTested = "10.0.26300.0"
	win11MinBuild         = 22000
)

// win11MenuArch maps a Go architecture name to the ProcessorArchitecture
// values allowed by the AppX manifest schema.
func win11MenuArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "x64"
	case "arm64":
		return "arm64"
	case "386":
		return "x86"
	default:
		return "neutral"
	}
}

// win11MenuManifest returns the AppX manifest of MyGoPad's sparse package.
// arch is a Go architecture name (runtime.GOARCH).
func win11MenuManifest(arch string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<Package
  xmlns="http://schemas.microsoft.com/appx/manifest/foundation/windows10"
  xmlns:uap="http://schemas.microsoft.com/appx/manifest/uap/windows10"
  xmlns:uap10="http://schemas.microsoft.com/appx/manifest/uap/windows10/10"
  xmlns:desktop4="http://schemas.microsoft.com/appx/manifest/desktop/windows10/4"
  xmlns:desktop5="http://schemas.microsoft.com/appx/manifest/desktop/windows10/5"
  xmlns:com="http://schemas.microsoft.com/appx/manifest/com/windows10"
  xmlns:rescap="http://schemas.microsoft.com/appx/manifest/foundation/windows10/restrictedcapabilities"
  IgnorableNamespaces="uap uap10 desktop4 desktop5 com rescap">
  <Identity Name="%s" ProcessorArchitecture="%s" Publisher="%s" Version="%s" />
  <Properties>
    <DisplayName>MyGoPad Shell Menu</DisplayName>
    <PublisherDisplayName>MyGoPad</PublisherDisplayName>
    <Logo>Assets\StoreLogo.png</Logo>
    <uap10:AllowExternalContent>true</uap10:AllowExternalContent>
  </Properties>
  <Resources>
    <Resource Language="en-us" />
  </Resources>
  <Dependencies>
    <TargetDeviceFamily Name="Windows.Desktop" MinVersion="%s" MaxVersionTested="%s" />
  </Dependencies>
  <Capabilities>
    <rescap:Capability Name="runFullTrust" />
    <rescap:Capability Name="unvirtualizedResources" />
  </Capabilities>
  <Applications>
    <Application Id="MyGoPad" Executable="mygopad.exe" uap10:TrustLevel="mediumIL" uap10:RuntimeBehavior="win32App">
      <uap:VisualElements DisplayName="MyGoPad" Description="MyGoPad text editor" AppListEntry="none" BackgroundColor="transparent" Square150x150Logo="Assets\Square150x150Logo.png" Square44x44Logo="Assets\Square44x44Logo.png" />
      <Extensions>
        <desktop4:Extension Category="windows.fileExplorerContextMenus">
          <desktop4:FileExplorerContextMenus>
            <desktop5:ItemType Type="*">
              <desktop5:Verb Id="MyGoPad" Clsid="%s" />
            </desktop5:ItemType>
          </desktop4:FileExplorerContextMenus>
        </desktop4:Extension>
        <com:Extension Category="windows.comServer">
          <com:ComServer>
            <com:SurrogateServer DisplayName="MyGoPad Context Menu Handler">
              <com:Class Id="%s" Path="ExplorerCommandVerb.dll" ThreadingModel="STA" />
            </com:SurrogateServer>
          </com:ComServer>
        </com:Extension>
      </Extensions>
    </Application>
  </Applications>
</Package>
`, win11PackageName, win11MenuArch(arch), win11PackagePublisher, win11PackageVersion,
		win11PackageMinOS, win11PackageMaxTested, win11CommandCLSID, win11CommandCLSID)
}

// win11LogoPNG returns the MyGoPad SVG logo rasterized for the AppX package.
func win11LogoPNG(size int) []byte {
	return branding.PNG(size)
}

// writeWin11MenuPackage writes the sparse package files into dir. exePath is
// hard-linked (or copied when linking is impossible) to dir/mygopad.exe so
// the packaged COM server finds the editor next to itself. dll is the
// ExplorerCommandVerb.dll payload.
func writeWin11MenuPackage(dir, exePath string, dll []byte, arch string) error {
	if dir == "" {
		return fmt.Errorf("empty Windows 11 menu package directory")
	}
	if exePath == "" {
		return fmt.Errorf("empty executable path")
	}
	exeAbs, err := filepath.Abs(exePath)
	if err != nil {
		exeAbs = exePath
	}
	if len(dll) == 0 {
		return fmt.Errorf("empty Explorer command DLL")
	}
	if err := os.MkdirAll(filepath.Join(dir, "Assets"), 0o755); err != nil {
		return err
	}
	files := map[string][]byte{
		"AppxManifest.xml":              []byte(win11MenuManifest(arch)),
		"Assets\\Square44x44Logo.png":   win11LogoPNG(44),
		"Assets\\Square150x150Logo.png": win11LogoPNG(150),
		"Assets\\StoreLogo.png":         win11LogoPNG(50),
		"ExplorerCommandVerb.dll":       dll,
		// The COM DLL launches this original executable, not the staged
		// hard link/copy next to it, so registering from the context-menu
		// launch never points the menu back into its own package directory.
		"ExplorerCommandTarget.txt": []byte(exeAbs + "\n"),
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(strings.ReplaceAll(name, "\\", "/"))), data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	dst := filepath.Join(dir, "mygopad.exe")
	_ = os.Remove(dst)
	if err := os.Link(exeAbs, dst); err != nil {
		// Different volume or a file system without hard links: copy.
		if err := copyFile(exeAbs, dst, 0o755); err != nil {
			return fmt.Errorf("stage mygopad.exe: %w", err)
		}
	}
	return nil
}

// copyFile copies src to dst, creating or truncating dst.
func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return nil
}

// psQuote quotes s as a PowerShell single-quoted literal.
func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// win11AddPackageScript returns the PowerShell command that registers the
// loose sparse package manifest for the current user. The package uses
// external content, so ExternalLocation is the directory holding the DLL and
// the hard-linked executable.
func win11AddPackageScript(manifestPath, externalDir string) string {
	return "$ErrorActionPreference = 'Stop'; " +
		"Add-AppxPackage -Register " + psQuote(manifestPath) +
		" -ExternalLocation " + psQuote(externalDir) +
		" -ErrorAction Stop"
}

// win11AddSignedPackageScript returns the PowerShell command that registers
// the signed sparse package (package-<arch>.msix) the way BowPad does with
// PackageManager.AddPackageByUriAsync and ExternalLocationUri: the signed
// package carries the manifest, while the external location holds the
// executable, the COM DLL and the target file.
func win11AddSignedPackageScript(msixPath, externalDir string) string {
	return "$ErrorActionPreference = 'Stop'; " +
		"Add-AppxPackage -Path " + psQuote(msixPath) +
		" -ExternalLocation " + psQuote(externalDir) +
		" -ErrorAction Stop"
}

// win11SignedPackageFile returns the file name of the signed package for an
// architecture accepted by win11MenuArch ("x64" or "arm64").
func win11SignedPackageFile(arch string) string {
	return "package-" + arch + ".msix"
}

// win11RemovePackageScript returns the PowerShell command that removes the
// sparse package for the current user. Removing a package that is not
// installed is not an error.
func win11RemovePackageScript() string {
	return "$ErrorActionPreference = 'Stop'; " +
		"$pkg = Get-AppxPackage -Name " + psQuote(win11PackageName) + "; " +
		"if ($pkg) { $pkg | Remove-AppxPackage -ErrorAction Stop }"
}
