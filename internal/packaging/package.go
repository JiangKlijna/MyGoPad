package packaging

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/jiangklijna/MyGoPad/internal/branding"
)

// packageTarget is one GOOS/GOARCH pair built by the package command.
type packageTarget struct {
	GOOS   string
	GOARCH string
}

func (t packageTarget) String() string { return t.GOOS + "/" + t.GOARCH }

func (t packageTarget) fileName() string {
	name := "mygopad-" + t.GOOS + "-" + t.GOARCH
	if t.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

// packageOptions are the parsed --package flags.
type packageOptions struct {
	outDir  string
	targets []packageTarget
}

var defaultAllPackageTargets = []packageTarget{
	{GOOS: "windows", GOARCH: "amd64"},
	{GOOS: "windows", GOARCH: "arm64"},
	{GOOS: "linux", GOARCH: "amd64"},
	{GOOS: "linux", GOARCH: "arm64"},
	{GOOS: "darwin", GOARCH: "amd64"},
	{GOOS: "darwin", GOARCH: "arm64"},
}

// RunCLI handles `--package` for the main command.
func RunCLI(args []string) (bool, error) { return runPackageCLI(args) }

// runPackageCLI handles `mygopad --package ...` / `go run . --package ...`.
// It returns handled=false when the arguments are ordinary file arguments.
func runPackageCLI(args []string) (bool, error) {
	opts, handled, err := parsePackageArgs(args)
	if !handled || err != nil {
		return handled, err
	}
	if err := runPackage(opts); err != nil {
		return true, err
	}
	return true, nil
}

func parsePackageArgs(args []string) (packageOptions, bool, error) {
	opts := packageOptions{outDir: "dist"}
	handled := false
	all := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--package":
			handled = true
		case arg == "--all":
			all = true
		case arg == "--out" || arg == "-o":
			if i+1 >= len(args) {
				return opts, true, fmt.Errorf("%s needs a directory", arg)
			}
			i++
			opts.outDir = args[i]
		case strings.HasPrefix(arg, "--out="):
			opts.outDir = strings.TrimPrefix(arg, "--out=")
		case arg == "--targets":
			if i+1 >= len(args) {
				return opts, true, fmt.Errorf("--targets needs a comma-separated GOOS/GOARCH list")
			}
			i++
			ts, err := parsePackageTargets(args[i])
			if err != nil {
				return opts, true, err
			}
			opts.targets = append(opts.targets, ts...)
		case strings.HasPrefix(arg, "--targets="):
			ts, err := parsePackageTargets(strings.TrimPrefix(arg, "--targets="))
			if err != nil {
				return opts, true, err
			}
			opts.targets = append(opts.targets, ts...)
		}
	}
	if !handled {
		return opts, false, nil
	}
	if all {
		opts.targets = append(opts.targets, defaultAllPackageTargets...)
	}
	if len(opts.targets) == 0 {
		opts.targets = []packageTarget{{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH}}
	}
	if opts.outDir == "" {
		opts.outDir = "dist"
	}
	return opts, true, nil
}

func parsePackageTargets(list string) ([]packageTarget, error) {
	var out []packageTarget
	for _, item := range strings.Split(list, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		parts := strings.Split(item, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return nil, fmt.Errorf("invalid target %q, want GOOS/GOARCH", item)
		}
		out = append(out, packageTarget{GOOS: parts[0], GOARCH: parts[1]})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no package targets given")
	}
	return out, nil
}

// buildICO encodes the embedded logo as a multi-resolution Windows .ico whose
// entries are PNG images (supported by Windows Vista and later).
func buildICO(sizes []int) ([]byte, error) {
	if len(sizes) == 0 {
		sizes = []int{16, 24, 32, 48, 64, 128, 256}
	}
	type image struct {
		size int
		data []byte
	}
	imgs := make([]image, 0, len(sizes))
	for _, sz := range sizes {
		if sz <= 0 || sz > 256 {
			return nil, fmt.Errorf("invalid icon size %d", sz)
		}
		im := branding.Icon.Image(sz, sz, nil)
		var buf bytes.Buffer
		if err := png.Encode(&buf, im); err != nil {
			return nil, err
		}
		imgs = append(imgs, image{size: sz, data: buf.Bytes()})
	}
	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&out, binary.LittleEndian, uint16(1)) // icon type
	_ = binary.Write(&out, binary.LittleEndian, uint16(len(imgs)))
	offset := 6 + 16*len(imgs)
	for _, im := range imgs {
		w := byte(im.size)
		if im.size == 256 {
			w = 0
		}
		_ = out.WriteByte(w) // width
		_ = out.WriteByte(w) // height
		_ = out.WriteByte(0) // palette count
		_ = out.WriteByte(0) // reserved
		_ = binary.Write(&out, binary.LittleEndian, uint16(1))
		_ = binary.Write(&out, binary.LittleEndian, uint16(32))
		_ = binary.Write(&out, binary.LittleEndian, uint32(len(im.data)))
		_ = binary.Write(&out, binary.LittleEndian, uint32(offset))
		offset += len(im.data)
	}
	for _, im := range imgs {
		_, _ = out.Write(im.data)
	}
	return out.Bytes(), nil
}

// runPackage builds the selected targets into the output directory (dist by
// default), copying the SVG logos and generating logo.ico. Windows binaries
// get the logo embedded as their Explorer/taskbar resource icon.
func runPackage(opts packageOptions) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return fmt.Errorf("run --package from the MyGoPad source directory (go.mod not found): %w", err)
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("go toolchain not found in PATH: %w", err)
	}
	absOut, err := filepath.Abs(opts.outDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(absOut, 0o755); err != nil {
		return err
	}
	ico, err := buildICO(nil)
	if err != nil {
		return fmt.Errorf("build logo.ico: %w", err)
	}
	if err := os.WriteFile(filepath.Join(absOut, "logo.ico"), ico, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(absOut, "logo.svg"), branding.PrimarySVG, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(absOut, "logo-wordmark.svg"), branding.WordmarkSVG, 0o644); err != nil {
		return err
	}

	staging, err := os.MkdirTemp("", "mygopad-package-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := copyPackageSources(root, staging); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(staging, "mygopad.ico"), ico, 0o644); err != nil {
		return err
	}
	rc := "1 ICON \"mygopad.ico\"\n" +
		"1 VERSIONINFO\n" +
		"FILEVERSION 1,0,0,0\n" +
		"PRODUCTVERSION 1,0,0,0\n" +
		"FILEOS 0x40004\n" +
		"FILETYPE 0x1\n" +
		"BEGIN\n" +
		"  BLOCK \"StringFileInfo\"\n" +
		"  BEGIN\n" +
		"    BLOCK \"040904B0\"\n" +
		"    BEGIN\n" +
		"      VALUE \"FileDescription\", \"MyGoPad Text Editor\"\n" +
		"      VALUE \"ProductName\", \"MyGoPad\"\n" +
		"      VALUE \"FileVersion\", \"1.0.0.0\"\n" +
		"      VALUE \"ProductVersion\", \"1.0.0.0\"\n" +
		"      VALUE \"OriginalFilename\", \"mygopad.exe\"\n" +
		"    END\n" +
		"  END\n" +
		"  BLOCK \"VarFileInfo\"\n" +
		"  BEGIN\n" +
		"    VALUE \"Translation\", 0x409, 1200\n" +
		"  END\n" +
		"END\n"
	if err := os.WriteFile(filepath.Join(staging, "mygopad.rc"), []byte(rc), 0o644); err != nil {
		return err
	}

	builtWindows := map[string]bool{}
	for _, t := range opts.targets {
		if t.GOOS == "windows" && !builtWindows[t.GOARCH] {
			if err := prepareWindowsResource(staging, t.GOARCH); err != nil {
				return err
			}
			builtWindows[t.GOARCH] = true
		}
		env := withEnv(os.Environ(), "GOOS", t.GOOS, "GOARCH", t.GOARCH, "CGO_ENABLED", "0")
		outPath := filepath.Join(absOut, t.fileName())
		cmd := exec.Command(goBin, "build", "-trimpath", "-buildvcs=false", "-gcflags=all=-l", "-ldflags", packageLDFlags(t.GOOS), "-o", outPath, ".")
		cmd.Dir = staging
		cmd.Env = env
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("build %s: %w\n%s", t, err, strings.TrimSpace(string(output)))
		}
		fmt.Printf("packaged %s -> %s\n", t, outPath)
	}
	fmt.Printf("logos -> %s\n", absOut)
	return nil
}

// packageLDFlags returns the linker flags for target GOOS: stripped symbols
// everywhere, an empty build id, and the Windows GUI subsystem (-H windowsgui)
// so no console window appears when launching the packaged exe. Packaging also
// disables inlining (-gcflags=all=-l) to keep every binary under 25 MiB.
func packageLDFlags(goos string) string {
	if goos == "windows" {
		return "-s -w -buildid= -H windowsgui"
	}
	return "-s -w -buildid="
}

// prepareWindowsResource compiles the .rc with windres into a Go .syso file
// for the requested Windows architecture.
func prepareWindowsResource(staging, arch string) error {
	windres, err := exec.LookPath("windres")
	if err != nil {
		return fmt.Errorf("windres is needed to embed the Windows logo: %w", err)
	}
	target := "pe-x86-64"
	sysoName := "rsrc_windows_" + arch + ".syso"
	switch arch {
	case "amd64":
		target = "pe-x86-64"
	case "386":
		target = "pe-i386"
	case "arm64":
		// GNU windres 2.42 has no AArch64 COFF target, but a resource-only
		// object has no code or relocations: build pe-x86-64 and patch the
		// COFF Machine field to IMAGE_FILE_MACHINE_ARM64.
		target = "pe-x86-64"
	default:
		return fmt.Errorf("unsupported Windows architecture for logo resource: %s", arch)
	}
	outSyso := filepath.Join(staging, sysoName)
	cmd := exec.Command(windres, "--target="+target, "-O", "coff", "-i", "mygopad.rc", "-o", outSyso)
	cmd.Dir = staging
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("windres (%s): %w\n%s", arch, err, strings.TrimSpace(string(output)))
	}
	if arch == "arm64" {
		data, err := os.ReadFile(outSyso)
		if err != nil {
			return err
		}
		if err := patchCOFFForArm64(data); err != nil {
			return err
		}
		if err := os.WriteFile(outSyso, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// patchCOFFForArm64 turns a resource-only pe-x86-64 COFF object from windres
// into an AArch64 one: change IMAGE_FILE_MACHINE_AMD64 to ARM64 and change
// the ADDR32NB relocation type (3 on AMD64) to the ARM64 type (2).
func patchCOFFForArm64(data []byte) error {
	if len(data) < 20 || binary.LittleEndian.Uint16(data[0:2]) != 0x8664 {
		return fmt.Errorf("unexpected windres COFF header for arm64 resource")
	}
	binary.LittleEndian.PutUint16(data[0:2], 0xaa64)
	nsect := int(binary.LittleEndian.Uint16(data[2:4]))
	optSize := int(binary.LittleEndian.Uint16(data[16:18]))
	off := 20 + optSize
	for i := 0; i < nsect; i++ {
		if off+40 > len(data) {
			return fmt.Errorf("truncated COFF section table")
		}
		relOff := int(binary.LittleEndian.Uint32(data[off+24 : off+28]))
		relCount := int(binary.LittleEndian.Uint16(data[off+32 : off+34]))
		for j := 0; j < relCount; j++ {
			p := relOff + j*10
			if p+10 > len(data) {
				return fmt.Errorf("truncated COFF relocations")
			}
			if typ := binary.LittleEndian.Uint16(data[p+8 : p+10]); typ == 3 {
				binary.LittleEndian.PutUint16(data[p+8:p+10], 2)
			}
		}
		off += 40
	}
	return nil
}

// copyPackageSources copies the minimal source tree into staging, skipping
// tests and build outputs.
func copyPackageSources(root, dst string) error {
	for _, name := range []string{"main.go", "go.mod", "go.sum"} {
		if err := copyPackageFile(filepath.Join(root, name), filepath.Join(dst, name)); err != nil {
			return err
		}
	}
	for _, dir := range []string{"app", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(d.Name(), "_test.go") || strings.HasSuffix(d.Name(), ".syso") {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			return copyPackageFile(path, filepath.Join(dst, rel))
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func copyPackageFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func withEnv(base []string, kv ...string) []string {
	drop := map[string]bool{}
	for i := 0; i < len(kv); i += 2 {
		drop[strings.ToUpper(kv[i])] = true
	}
	out := make([]string, 0, len(base)+len(kv))
	for _, entry := range base {
		name := entry
		if i := strings.IndexByte(entry, '='); i >= 0 {
			name = entry[:i]
		}
		if !drop[strings.ToUpper(name)] {
			out = append(out, entry)
		}
	}
	for i := 0; i+1 < len(kv); i += 2 {
		out = append(out, kv[i]+"="+kv[i+1])
	}
	// Windows requires the environment block sorted case-insensitively by
	// variable name; Go passes it through in slice order.
	sort.Slice(out, func(i, j int) bool {
		return strings.ToUpper(out[i]) < strings.ToUpper(out[j])
	})
	return out
}
