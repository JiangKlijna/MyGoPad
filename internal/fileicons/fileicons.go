// Package fileicons provides the complete VS Code-style icon set (from the
// MIT-licensed vscode-icons project) used by the file tree, the tab bar and
// the plugin icon picker.
package fileicons

import (
	"embed"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/iconpack"
)

// The compressed pack holds every SVG icon from vscode-icons as
// id NUL svg NUL entries, sorted by id; keeping it gzipped keeps all 1860
// icons inside the binary size budget.
//
//go:embed assets/icons.bin.gz
var assets embed.FS

// Icon is one selectable VS Code-style icon.
type Icon struct {
	ID    string
	Label string
}

// labelOverrides keeps friendly display names for common icons.
var labelOverrides = map[string]string{
	"default_file":          "Default File",
	"default_folder":        "Default Folder",
	"default_folder_opened": "Open Folder",
	"js":                    "JavaScript",
	"typescript":            "TypeScript",
	"typescriptdef":         "TypeScript Definition",
	"json":                  "JSON",
	"html":                  "HTML",
	"css":                   "CSS",
	"scss":                  "SCSS",
	"sass":                  "Sass",
	"less":                  "Less",
	"markdown":              "Markdown",
	"mdx":                   "MDX",
	"xml":                   "XML",
	"yaml":                  "YAML",
	"toml":                  "TOML",
	"ini":                   "INI",
	"config":                "Config",
	"text":                  "Text",
	"log":                   "Log",
	"csv":                   "CSV",
	"diff":                  "Diff",
	"sql":                   "SQL",
	"db":                    "Database",
	"sqlite":                "SQLite",
	"go":                    "Go",
	"go_package":            "Go Package",
	"go_work":               "Go Workspace",
	"python":                "Python",
	"java":                  "Java",
	"class":                 "Class",
	"c":                     "C",
	"cpp":                   "C++",
	"cppheader":             "C/C++ Header",
	"csharp":                "C#",
	"rust":                  "Rust",
	"ruby":                  "Ruby",
	"php":                   "PHP",
	"swift":                 "Swift",
	"kotlin":                "Kotlin",
	"scala":                 "Scala",
	"lua":                   "Lua",
	"perl":                  "Perl",
	"shell":                 "Shell",
	"bat":                   "Batch",
	"powershell":            "PowerShell",
	"node":                  "Node.js",
	"npm":                   "npm",
	"package":               "Package",
	"reactjs":               "React",
	"vue":                   "Vue",
	"angular":               "Angular",
	"docker":                "Docker",
	"cmake":                 "CMake",
	"nginx":                 "Nginx",
	"git":                   "Git",
	"githubactions":         "GitHub Actions",
	"license":               "License",
	"readme":                "README",
	"editorconfig":          "EditorConfig",
	"svg":                   "SVG",
	"image":                 "Image",
	"pdf":                   "PDF",
	"zip":                   "Archive",
	"excel":                 "Excel",
	"word":                  "Word",
	"powerpoint":            "PowerPoint",
	"font":                  "Font",
	"audio":                 "Audio",
	"video":                 "Video",
	"binary":                "Binary",
	"vim":                   "Vim",
	"sublime":               "Sublime Text",
	"graphql":               "GraphQL",
}

var (
	loadOnce sync.Once
	iconData map[string][]byte
	catalog  []Icon
	labels   map[string]string

	cacheMu sync.RWMutex
	cache   = map[string]*ui.SVG{}
)

func loadIcons() {
	loadOnce.Do(func() {
		compressed, err := assets.ReadFile("assets/icons.bin.gz")
		if err != nil {
			return
		}
		data, err := iconpack.Decode(compressed)
		if err != nil {
			return
		}
		iconData = data
		ids := make([]string, 0, len(iconData))
		for id := range iconData {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		catalog = make([]Icon, 0, len(ids))
		labels = make(map[string]string, len(ids))
		used := make(map[string]bool, len(ids))
		for _, id := range ids {
			label := labelOverrides[id]
			if label == "" {
				label = humanizeID(id)
			}
			if used[label] {
				label = label + " (" + id + ")"
			}
			used[label] = true
			labels[id] = label
			catalog = append(catalog, Icon{ID: id, Label: label})
		}
	})
}

func humanizeID(id string) string {
	if name, ok := strings.CutPrefix(id, "folder-"); ok {
		return "Folder " + humanizeID(name)
	}
	parts := strings.FieldsFunc(id, func(r rune) bool { return r == '_' || r == '-' || r == '.' })
	for i, p := range parts {
		r, n := utf8.DecodeRuneInString(p)
		if n > 0 {
			parts[i] = string(unicode.ToUpper(r)) + p[n:]
		}
	}
	return strings.Join(parts, " ")
}

// Catalog returns every embedded VS Code-style icon in picker order (all
// 1860 icons from vscode-icons).
func Catalog() []Icon {
	loadIcons()
	return append([]Icon(nil), catalog...)
}

// Count returns the number of icons in the full pack.
func Count() int {
	loadIcons()
	return len(catalog)
}

// Lookup returns the icon with id, or nil when id is unknown.
func Lookup(id string) *ui.SVG {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	cacheMu.RLock()
	if s, ok := cache[id]; ok {
		cacheMu.RUnlock()
		return s
	}
	cacheMu.RUnlock()
	loadIcons()
	data, ok := iconData[id]
	if !ok {
		return nil
	}
	s, err := ui.ParseSVG(data)
	if err != nil {
		return nil
	}
	cacheMu.Lock()
	cache[id] = s
	cacheMu.Unlock()
	return s
}

// DefaultFile returns the generic file icon.
func DefaultFile() *ui.SVG { return Lookup("default_file") }

// Folder returns the folder icon, open or closed.
func Folder(open bool) *ui.SVG {
	if open {
		return Lookup("default_folder_opened")
	}
	return Lookup("default_folder")
}

// ForPath returns the VS Code-style icon matching a file path. The result is
// never nil: unknown files use the generic file icon.
func ForPath(path string) *ui.SVG {
	if s := ForPathOrNil(path); s != nil {
		return s
	}
	return DefaultFile()
}

// ForPathOrNil is ForPath but returns nil when path is empty or has no known
// icon mapping.
func ForPathOrNil(path string) *ui.SVG {
	if path == "" {
		return nil
	}
	name := path
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	lower := strings.ToLower(name)
	ext := ""
	if i := strings.LastIndexByte(lower, '.'); i > 0 {
		ext = lower[i+1:]
	}
	norm := strings.ReplaceAll(strings.ToLower(path), `\`, "/")

	// Exact names and suffixes first.
	switch {
	case lower == "dockerfile" || strings.HasPrefix(lower, "dockerfile.") ||
		lower == "docker-compose.yml" || lower == "docker-compose.yaml" ||
		strings.HasPrefix(lower, "compose."):
		return Lookup("docker")
	case lower == "cmakelists.txt" || ext == "cmake":
		return Lookup("cmake")
	case lower == "nginx.conf":
		return Lookup("nginx")
	case lower == "go.mod" || lower == "go.sum":
		return Lookup("go_package")
	case lower == "go.work" || lower == "go.work.sum":
		return Lookup("go_work")
	case lower == "package.json" || lower == "package-lock.json" ||
		lower == "npm-shrinkwrap.json" || lower == "yarn.lock" || lower == "pnpm-lock.yaml":
		return Lookup("npm")
	case lower == "tsconfig.json" || lower == "jsconfig.json" || strings.HasPrefix(lower, "tsconfig."):
		return Lookup("typescript")
	case lower == ".gitignore" || lower == ".gitattributes" || lower == ".gitmodules" ||
		lower == ".gitconfig" || lower == ".gitkeep":
		return Lookup("git")
	case lower == ".editorconfig":
		return Lookup("editorconfig")
	case lower == ".vimrc" || lower == ".gvimrc" || lower == "_vimrc":
		return Lookup("vim")
	case strings.HasPrefix(lower, "readme"):
		return Lookup("readme")
	case strings.HasPrefix(lower, "license") || strings.HasPrefix(lower, "licence") ||
		lower == "copying" || lower == "unlicense":
		return Lookup("license")
	case lower == ".env" || strings.HasPrefix(lower, ".env."):
		return Lookup("config")
	case lower == "makefile" || lower == "gnumakefile" || lower == "makefile.am":
		return Lookup("config")
	case strings.Contains(norm, ".github/workflows/"):
		if ext == "yml" || ext == "yaml" {
			return Lookup("githubactions")
		}
	case strings.Contains(lower, ".component.") && (ext == "ts" || ext == "js"):
		return Lookup("angular")
	case strings.Contains(lower, ".sublime-"):
		return Lookup("sublime")
	case strings.HasSuffix(lower, ".d.ts"):
		return Lookup("typescriptdef")
	}

	switch ext {
	case "js", "mjs", "cjs":
		return Lookup("js")
	case "jsx", "tsx":
		return Lookup("reactjs")
	case "ts", "mts", "cts":
		return Lookup("typescript")
	case "json", "jsonc", "json5", "jsonl", "ndjson":
		return Lookup("json")
	case "html", "htm", "xhtml":
		return Lookup("html")
	case "css":
		return Lookup("css")
	case "scss":
		return Lookup("scss")
	case "sass":
		return Lookup("sass")
	case "less":
		return Lookup("less")
	case "md", "markdown":
		return Lookup("markdown")
	case "mdx":
		return Lookup("mdx")
	case "xml", "xsl", "xslt", "xsd", "plist", "csproj", "vcxproj", "fsproj":
		return Lookup("xml")
	case "yaml", "yml":
		return Lookup("yaml")
	case "toml":
		return Lookup("toml")
	case "ini", "inf":
		return Lookup("ini")
	case "cfg", "conf", "config", "properties", "env", "editorconfig":
		return Lookup("config")
	case "txt":
		return Lookup("text")
	case "log":
		return Lookup("log")
	case "csv", "tsv":
		return Lookup("csv")
	case "diff", "patch":
		return Lookup("diff")
	case "sql", "psql", "mysql":
		return Lookup("sql")
	case "db", "sqlite3":
		return Lookup("db")
	case "sqlite":
		return Lookup("sqlite")
	case "go":
		return Lookup("go")
	case "py", "pyw", "pyi", "pyx", "ipynb":
		return Lookup("python")
	case "java", "jsp":
		return Lookup("java")
	case "class", "jar", "war":
		return Lookup("class")
	case "c", "h":
		return Lookup("c")
	case "cpp", "cc", "cxx", "c++", "ino":
		return Lookup("cpp")
	case "hpp", "hh", "hxx", "h++":
		return Lookup("cppheader")
	case "cs", "csx", "razor":
		return Lookup("csharp")
	case "rs":
		return Lookup("rust")
	case "rb", "erb", "gemspec", "rake":
		return Lookup("ruby")
	case "php", "phtml", "php3", "php4", "php5":
		return Lookup("php")
	case "swift":
		return Lookup("swift")
	case "kt", "kts":
		return Lookup("kotlin")
	case "scala", "sc":
		return Lookup("scala")
	case "lua", "luau":
		return Lookup("lua")
	case "pl", "pm", "pod":
		return Lookup("perl")
	case "sh", "bash", "zsh", "fish", "ksh", "csh", "tcsh":
		return Lookup("shell")
	case "bat", "cmd":
		return Lookup("bat")
	case "ps1", "psm1", "psd1":
		return Lookup("powershell")
	case "vue":
		return Lookup("vue")
	case "graphql", "gql":
		return Lookup("graphql")
	case "svg":
		return Lookup("svg")
	case "png", "jpg", "jpeg", "jpe", "gif", "bmp", "ico", "webp", "tif", "tiff", "avif", "heic":
		return Lookup("image")
	case "pdf":
		return Lookup("pdf")
	case "zip", "rar", "7z", "tar", "gz", "bz2", "xz", "tgz", "zst", "lz4":
		return Lookup("zip")
	case "xls", "xlsx", "xlsm", "xlsb", "ods":
		return Lookup("excel")
	case "doc", "docx", "rtf", "odt":
		return Lookup("word")
	case "ppt", "pptx", "odp":
		return Lookup("powerpoint")
	case "ttf", "otf", "woff", "woff2", "eot":
		return Lookup("font")
	case "mp3", "wav", "flac", "ogg", "m4a", "aac", "opus", "mid", "midi":
		return Lookup("audio")
	case "mp4", "mkv", "avi", "mov", "webm", "wmv", "flv", "m4v", "mpg", "mpeg":
		return Lookup("video")
	case "exe", "dll", "so", "dylib", "bin", "o", "a", "obj", "lib", "wasm":
		return Lookup("binary")
	case "vim":
		return Lookup("vim")
	}
	return nil
}

// LabelForID makes a readable label from an icon id. Known icons get their
// catalog label; unknown ids are humanized.
func LabelForID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	loadIcons()
	if label, ok := labels[id]; ok {
		return label
	}
	return humanizeID(id)
}
