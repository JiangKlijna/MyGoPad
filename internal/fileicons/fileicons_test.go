package fileicons

import "testing"

func TestCatalogAllIconsParse(t *testing.T) {
	cat := Catalog()
	if len(cat) != 1860 || Count() != 1860 {
		t.Fatalf("catalog has %d icons (Count %d), want all 1860 vscode-icons", len(cat), Count())
	}
	ids := map[string]bool{}
	labels := map[string]bool{}
	for _, ic := range cat {
		if ic.ID == "" || ic.Label == "" {
			t.Errorf("incomplete icon entry: %+v", ic)
		}
		if ids[ic.ID] {
			t.Errorf("duplicate icon id %q", ic.ID)
		}
		if labels[ic.Label] {
			t.Errorf("duplicate icon label %q", ic.Label)
		}
		ids[ic.ID], labels[ic.Label] = true, true
		if svg := Lookup(ic.ID); svg == nil {
			t.Errorf("icon %q did not parse", ic.ID)
		}
		if got := LabelForID(ic.ID); got != ic.Label {
			t.Errorf("LabelForID(%q) = %q, want %q", ic.ID, got, ic.Label)
		}
	}
	if Lookup("does-not-exist") != nil {
		t.Error("unknown icon id should return nil")
	}
}

func TestForPathMapsCommonFileTypes(t *testing.T) {
	cases := map[string]string{
		"main.go":                  "go",
		"go.mod":                   "go_package",
		"go.sum":                   "go_package",
		"go.work":                  "go_work",
		"app.ts":                   "typescript",
		"types.d.ts":               "typescriptdef",
		"index.js":                 "js",
		"App.tsx":                  "reactjs",
		"App.vue":                  "vue",
		"package.json":             "npm",
		"config.yaml":              "yaml",
		"README.md":                "readme",
		"LICENSE":                  "license",
		"Dockerfile":               "docker",
		"CMakeLists.txt":           "cmake",
		"nginx.conf":               "nginx",
		".gitignore":               "git",
		".github/workflows/ci.yml": "githubactions",
		"script.ps1":               "powershell",
		"notes.txt":                "text",
		"photo.png":                "image",
		"icon.svg":                 "svg",
		"archive.zip":              "zip",
		"unknown.zzz":              "default_file",
		"":                         "default_file",
	}
	for path, wantID := range cases {
		got := ForPath(path)
		if got != Lookup(wantID) {
			t.Errorf("ForPath(%q) = icon %q, want %q", path, iconIDForTest(got), wantID)
		}
	}
	if ForPathOrNil("") != nil || ForPathOrNil("unknown.zzz") != nil {
		t.Error("ForPathOrNil should return nil for empty/unknown files")
	}
	// Windows separators and mixed-case extensions map too.
	if got := ForPathOrNil(`C:\Work\Notes.MD`); got != Lookup("markdown") {
		t.Errorf("Windows path did not map to markdown icon")
	}
	if Folder(true) == nil || Folder(false) == nil || DefaultFile() == nil {
		t.Error("default file/folder icons missing")
	}
	if Folder(true) == Folder(false) {
		t.Error("open and closed folder should use different icons")
	}
}

func iconIDForTest(svg any) string {
	for _, ic := range catalog {
		if Lookup(ic.ID) == svg {
			return ic.ID
		}
	}
	return "?"
}

func TestLabelForUnknownID(t *testing.T) {
	if got := LabelForID("my_cool-icon"); got != "My Cool Icon" {
		t.Errorf("LabelForID = %q, want My Cool Icon", got)
	}
	if got := LabelForID(""); got != "" {
		t.Errorf("LabelForID empty = %q", got)
	}
}
