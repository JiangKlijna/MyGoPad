package packaging

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"runtime"
	"testing"
)

func TestBuildICOAndPackageArgs(t *testing.T) {
	ico, err := buildICO([]int{16, 32, 256})
	if err != nil {
		t.Fatal(err)
	}
	if len(ico) < 6 {
		t.Fatalf("ico too short: %d", len(ico))
	}
	if got := binary.LittleEndian.Uint16(ico[0:2]); got != 0 {
		t.Errorf("reserved = %d", got)
	}
	if got := binary.LittleEndian.Uint16(ico[2:4]); got != 1 {
		t.Errorf("type = %d, want icon", got)
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	if count != 3 {
		t.Fatalf("icon count = %d, want 3", count)
	}
	wantSizes := []int{16, 32, 256}
	for i := 0; i < count; i++ {
		ent := ico[6+16*i : 6+16*(i+1)]
		w, h := int(ent[0]), int(ent[1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		if w != wantSizes[i] || h != w {
			t.Errorf("entry %d size = %dx%d, want %d", i, w, h, wantSizes[i])
		}
		size := int(binary.LittleEndian.Uint32(ent[8:12]))
		off := int(binary.LittleEndian.Uint32(ent[12:16]))
		if off+size > len(ico) {
			t.Fatalf("entry %d range [%d,%d) outside ico", i, off, off+size)
		}
		im, err := png.Decode(bytes.NewReader(ico[off : off+size]))
		if err != nil {
			t.Fatalf("entry %d is not PNG: %v", i, err)
		}
		if im.Bounds().Dx() != wantSizes[i] || im.Bounds().Dy() != wantSizes[i] {
			t.Errorf("entry %d PNG bounds = %v, want %d", i, im.Bounds(), wantSizes[i])
		}
	}

	opts, handled, err := parsePackageArgs([]string{"--package"})
	if err != nil || !handled {
		t.Fatalf("parse --package: handled=%v err=%v", handled, err)
	}
	if opts.outDir != "dist" || len(opts.targets) != 1 || opts.targets[0].GOOS != runtime.GOOS || opts.targets[0].GOARCH != runtime.GOARCH {
		t.Errorf("default package opts = %+v, want dist and host target", opts)
	}
	opts, handled, err = parsePackageArgs([]string{"--package", "--out", "out", "--targets", "windows/amd64,linux/amd64"})
	if err != nil || !handled || opts.outDir != "out" || len(opts.targets) != 2 {
		t.Errorf("custom package opts = %+v handled=%v err=%v", opts, handled, err)
	}
	opts, handled, err = parsePackageArgs([]string{"--package", "--all"})
	if err != nil || !handled {
		t.Fatalf("--all opts = %+v handled=%v err=%v", opts, handled, err)
	}
	wantAll := []string{"windows/amd64", "windows/arm64", "linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64"}
	if len(opts.targets) != len(wantAll) {
		t.Fatalf("--all targets = %v, want %v", opts.targets, wantAll)
	}
	for i, tgt := range opts.targets {
		if tgt.String() != wantAll[i] {
			t.Errorf("--all target %d = %s, want %s", i, tgt, wantAll[i])
		}
	}
	if _, handled, err := parsePackageArgs([]string{"file.txt"}); handled || err != nil {
		t.Errorf("ordinary args should not be handled: handled=%v err=%v", handled, err)
	}
	if got := packageLDFlags("windows"); got != "-s -w -buildid= -H windowsgui" {
		t.Errorf("windows ldflags = %q, want -s -w -buildid= -H windowsgui", got)
	}
	for _, goos := range []string{"linux", "darwin"} {
		if got := packageLDFlags(goos); got != "-s -w -buildid=" {
			t.Errorf("%s ldflags = %q, want -s -w -buildid=", goos, got)
		}
	}
}
