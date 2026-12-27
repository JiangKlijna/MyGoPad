<p align="center">
  <img src="internal/branding/assets/logo.svg" width="112" alt="MyGoPad logo">
</p>

<h1 align="center">MyGoPad</h1>

<p align="center">
  A BowPad-style text editor rewritten in Go with MyGo's native UI<br>
  Pure Go · GPU-drawn · No WebView, HTML or JavaScript · Single binary
</p>

<p align="center">
  <a href="README.zh-CN.md">简体中文</a>
</p>

---

MyGoPad is a native text editor for Windows, Linux and macOS. Its entire interface — dialogs, file tree, command palette, status bar and editor — is drawn natively with [MyGo](https://github.com/egoist/mygo)'s `ui` and `ui/editor` packages. There is no Electron, WebView, HTML or JavaScript.

The project is a from-scratch Go rewrite of the editing experience of [BowPad](https://github.com/rkothe/BowPad). **Special thanks to the BowPad project and its author**: BowPad's long-standing design, attention to detail and workflow are the direct inspiration for MyGoPad. This project would not exist without BowPad.

> **Relationship with BowPad**
>
> - MyGoPad is an independent rewrite and tribute to BowPad — not an official BowPad project and not a port of BowPad's C++ source.
> - Ribbon layout, keyboard habits, file tree, printing and language styling closely follow BowPad's behavior.
> - By project choice, **BowPad's plugin system is not implemented** (JScript/VBScript plugins, plugin menus/configuration, online plugin lists).
> - Themes, cross-platform support and large-file protection are extended for Go and MyGo's native UI.

## Highlights

- **BowPad-style native ribbon**: merged Edit / View tabs, collapsible body, Small / Default / Large sizes, colorful icons and live checked states.
- **5 theme families with Light / Dark variants**: BowPad, VS Code, Eclipse, IntelliJ IDEA and Solarized, plus a visual **Theme Gallery** and Follow System appearance.
- **144 syntax languages**: 347 extensions and 29 exact file names, including dedicated BowPad tokenizers for Nginx, Log, Diff, Markdown, Makefile, SQL, AutoHotkey, CSV, Erlang, Tcl, JSON, EscSeq and more.
- **Complete editing workflow**: multi-cursor, find/replace, Find in Files, symbol/definition navigation, snippets, completion, bracket matching, folding, bookmarks, Custom Marks and Style Configurator.
- **Careful close and session behavior**: closing a dirty tab inside the app asks Save / Don't Save / Cancel; closing the app never interrupts with prompts — unsaved buffers are backed up silently and restored as modified on next launch.
- **Large-file and memory protection**: files are never rejected for “looking binary”; only files larger than total system memory are refused, memory-constrained large files open as a 16 MiB read-only preview, and closing a large tab runs a deferred GC plus `debug.FreeOSMemory()` to return memory to the OS.
- **Native Windows integration**: native print / print preview / Page Setup, Windows 11 top-level context menu (signed MSIX sparse package + COM DLL), classic Explorer context menu and multi-target `--package` builds.

## Quick Start

Requirements:

- Go **1.27.3** or newer
- `github.com/egoist/mygo v1.0.0-beta.16`

```powershell
# Run from the repository root
go run .

# Build a binary for the current platform
go build -o mygopad.exe .
.\mygopad.exe              # restore last session or create an untitled tab
.\mygopad.exe main.go      # open a file; the file tree follows its folder

# Tests and static checks
go test ./...
go vet ./...
```

### Packaging

```powershell
# Package the current platform into dist/
go run . --package

# Package every default target:
# windows/amd64, windows/arm64, linux/amd64, linux/arm64, darwin/amd64, darwin/arm64
go run . --package --all

# Custom targets and output directory
go run . --package --targets windows/amd64,windows/arm64 --out dist
```

- Windows builds get a multi-resolution `logo.ico`, embedded SVG assets and `-trimpath -ldflags "-s -w -H windowsgui"`.
- Windows packaging requires `windres` (MinGW binutils) on `PATH` to embed the executable icon.
- ARM64 Windows builds patch the COFF machine and relocation type and use ARM64 resources/embedded shell extension.

Module path: `github.com/jiangklijna/MyGoPad`

## Features

### Interface and themes

- Only **Edit / View** ribbon tabs remain at the top; clicking the active tab collapses or expands the ribbon body, keeping the top bar and giving the space back to the editor.
- **View → Ribbon** offers **Small / Default / Large** sizes with the current size highlighted; the command palette offers `Ribbon Size: Small / Default / Large` too.
- **View → Appearance** holds only the current family's **Light / Dark** switch and **Themes** entry; family names are not listed in the toolbar.
- Five theme families: **BowPad, VS Code, Eclipse, IntelliJ IDEA, Solarized**. Each has complete Light/Dark UI palettes and 25-token syntax colors.
  - **Themes** opens the Theme Gallery: the Appearance strip offers Light / Dark / Follow System, and below it all five families show side-by-side Light/Dark preview cards. Clicking a card selects both family and variant.
  - The command palette provides `Theme: <family>` and `Appearance: Light / Dark / Follow System`; `Ctrl+Alt+D` toggles the current family's Light/Dark variant.
- Tab strip: Tab List at the left edge, double-click empty space to create an untitled tab, and a context menu with **Open in File Explorer** (disabled for untitled tabs) plus Close / Close Others / Close Left / Close Right / Close All.
- Status bar: Summary document statistics, line/column/selection, read-only, lines/size, line ending, encoding, language and zoom.

### Editor and files

- Multi-tab, multi-cursor, selections, undo/redo, line operations (move, duplicate, join, sort, remove empty lines, trim, tabs↔spaces, case conversion, title case).
- **Ctrl + mouse wheel** (Cmd + wheel on macOS) zooms the font in 10% steps from 50% to 300%, with live status-bar update; `Ctrl+=` / `Ctrl+-` / `Ctrl+0` still work.
- Encodings: automatic BOM / UTF-8 / BOM-less UTF-16 / UTF-32 detection with ANSI fallback; supports UTF-8, UTF-8 BOM, UTF-16 LE/BE, UTF-32 LE/BE, Windows-1252, ISO-8859-1, GB18030, GBK, Big5, Shift_JIS, EUC-JP and EUC-KR.
- **Load as** and **Convert to**; saving preserves the encoding, BOM and per-line endings (CRLF, LF, CR, mixed); empty documents remember the default EOL too.
- Font family, size, bold, italic; line numbers, soft wrap, whitespace display, active-line highlight, bracket colors, folding, Minimap and wrap indent.
- **Settings is de-duplicated** and only keeps settings without a direct external entry:
  - **Font**: Font size (visible value with `−`/`+`), Font family, Bold / Italic
  - **Editor**: Highlight active line, Show minimap, Folding margin, Color matching brackets, Indent with tabs, Tab size, Wrap guide column
  - **Spell check**: Spell check language, Check words with uppercase letters, Check all words (including code)
  - **Files and session**: Auto save, Back up unsaved changes, Remember open tabs, Ask before closing unsaved files, Color tabs by file path, Default encoding / line ending
  - Theme/Appearance live in View → Appearance; Word wrap/Line numbers/Whitespace/Auto Braces/Autocomplete/Load Session live in View → Show; the Spell Check switch lives in View → Tools → Spelling.

### Search, tools and extensions

- Find/replace in the current file (case, whole word, regex, selection-only).
- **Find in Files**, **Find File** (substring / `*` and `?` wildcards), **Search Open Tabs**, **Replace in Folder / Open Tabs**.
- **Regex Capture** dialog (Edit → Search): `$&`, `$1`, `${name}`, copy or insert at cursor.
- **Snippet Manager** with built-in language snippets; command palette (`Ctrl+Shift+P`) searches every command and displays active shortcuts.
- **Style Configurator**: foreground/background colors and bold/italic/underline/font family/size scale for 10 token classes; persisted in `styleColors` / `styleColors.attributes`.
- **Custom Commands** and **Keyboard Shortcuts** (record overrides, conflict detection, restore defaults).
- **Clipboard history** (Paste History): native clipboard listener, 20-entry dedupe, click-to-paste, clear.
- **Spell checking**: Windows Spell Checking API (`ComprehensiveCheck` for plain text, word-based for code), built-in ~94k-word English dictionary, user dictionary, suggestions; configurable language, uppercase words and check-all.
- File tree: follows the active file or a pinned folder; Parent Folder, New File/Folder, Rename, Delete, Refresh, Enter Folder; draggable width (persisted, double-click resets).
- **Go to Line** non-modal bar: jumps while typing, no Enter required, never blocks editing.
- **Random File**, **Open Recent**, **New Copy**, **Delete File** (recycle bin) and **Show File Properties**.

### Sessions, backups and closing

- **Closing a dirty tab inside the app**: native **Save / Don't Save / Cancel** prompt (Save is default, Cancel is the cancel button, Don't Save is destructive).
  - Save writes to the existing path; untitled / New Copy documents ask for Save As first.
  - Don't Save discards changes without creating a `closed/` backup and does not restore next launch.
  - Cancel keeps the tab open; batch close stops at the first Cancel.
- **Closing the app** never prompts: dirty tabs are written to `backup/` and restored as modified next launch. If the original file changed externally after closing, the newer disk version wins.
- Per-tab selections, folds, scroll position and undo/redo history are saved on close (about 2 MB of text deltas, up to 200 steps; large files skip history capture) and reconstructed on next launch.
- Settings, session, recent files, window state, wrap indent, Page Setup margins, custom commands, shortcuts, snippets and user dictionary live in the config directory (`%APPDATA%\mygopad` on Windows).
- External change watching: clean documents reload automatically; dirty documents show a notice.

### Large files and memory behavior

MyGoPad has dedicated handling for large logs and unexpectedly huge files:

- **No content-based rejection**: there is no binary extension blocklist and no NUL/control-character “binary file” check; every file opens as text.
- **The only hard limit**: a file **larger than total system physical memory** is refused before reading, without creating a tab:
  - Windows uses `GlobalMemoryStatusEx` `TotalPhys`; Linux reads `MemTotal` from `/proc/meminfo`.
- **Read-only preview when available memory is tight**: if a file fits total memory but is larger than 16 MiB and its estimated full-load peak (about 2× file size + 128 MiB) exceeds the current available-memory budget (keeping 25% free), it still opens — showing the first 16 MiB as a **read-only preview**:
  - Tab title gets `(preview)`, status shows `<preview size> preview of <original size>`, and a notice explains the preview;
  - Read-only cannot be turned off and saving over the original is blocked, so a 3 GB video cannot exhaust memory.
- **No second copy of large text**: documents over 4 MiB do not allocate a duplicate `Saved`/`DiffBase` buffer; token-background scanning, custom-mark highlighting and session undo history are skipped for very large documents.
- **Fewer implicit full-text copies**: zero-copy UTF-8 loading; chunked hover word counting; streaming writes for UTF-8/UTF-8 BOM saves and `backup/`/`closed/` backups; language detection uses only the file name or first line.
- **Real memory release**: closing a tab waits for the next frame (so the old editor tree is no longer referenced), then runs GC and `debug.FreeOSMemory()` to return freed pages to the OS. View → Tools → **GC** uses the same mechanism.

### Syntax highlighting

`internal/bowpadlang` provides 144 languages (built-ins + project extensions):

- Highlights: Nginx, Log, Diff/Patch, Markdown, JSON/JSON Lines, Makefile, SQL (with SQL*Plus wrapper), AutoHotkey, AsciiDoc, CSV, PO, MPT Log, Rebol, Smalltalk, Erlang, Tcl, Forth, CSound, AviSynth, HEX Intel/S-Record/Tektronix, MetaPost, Modula, ECL, OCaml, Snippets, Errorlist, EscSeq and ASN.1.
- Most BowPad additions are line-by-line ports of Lexilla lexers (state machines, literal styles, keyword tables, background colors).
- Templates and shaders: Handlebars, Twig, Liquid, GLSL, WGSL, HLSL, Razor, JSP, ASP and more.
- Editor syntax colors and print styles share `internal/printstyle`'s BowPad `Properties.ini` palette, per-language literal overrides and token background rules.

### Printing

- **Print…** uses the native Windows `PrintDlgExW`; **Print Now** uses the default printer; **Print Preview** renders at 192 DPI.
- **Page Setup…** calls the native `PageSetupDlgW`, adjusting only margins and persisting them.
- BowPad/Scintilla pagination rules: always word-wrap, style-boundary wrapping, wrap indent, line-number column, selection printing, syntax token colors/bold/italic/underline/font/size, literal backgrounds for Diff/Markdown and more, custom styles and token backgrounds.
- Non-Windows platforms provide a pure-Go preview and a DSC PostScript fallback.

### Packaging and Windows integration

- `--package` builds the current platform into `dist/`; `--all` builds the six default targets; outputs `logo.ico`, `logo.svg` and `logo-wordmark.svg`.
- **Windows 11 top-level context menu**: `internal/win11menu` prepares a sparse MSIX package and embedded COM server `ExplorerCommandVerb.dll` (x64/ARM64), registers via `Add-AppxPackage`, manages certificate trust, and falls back to the classic registry menu on failure.
- **Classic Explorer context menu**: `HKCU\Software\Classes\*\shell\MyGoPad` (“Open with MyGoPad”), no administrator rights required.
- The Tools command palette offers **Register / Unregister Explorer Context Menu**.

## Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| `Ctrl+N` | New untitled document |
| `Ctrl+O` | Open files |
| `Ctrl+S` / `Ctrl+Shift+S` | Save / Save As |
| `Ctrl+W` / `Ctrl+F4` | Close tab (prompts when dirty) |
| `Ctrl+F` / `Ctrl+H` | Find / Replace |
| `Ctrl+G` | Open the non-modal Go to Line bar |
| `Ctrl+Shift+F` / `Ctrl+P` | Toggle file tree / Print |
| `Ctrl+Shift+P` | Command palette |
| `Ctrl+=` / `Ctrl+-` / `Ctrl+0` | Zoom in / out / reset |
| `Ctrl` + mouse wheel | Zoom current tab's font (50%–300%) |
| `Ctrl+Alt+D` | Toggle current theme family Light / Dark |
| `Ctrl+M` | Toggle bookmark |
| `Ctrl+D` | Delete current line |
| `F11` | Full screen |

## Code Structure

```text
.
├── main.go                     # Entry point, calls app.Main
├── go.mod / go.sum             # module github.com/jiangklijna/MyGoPad
├── app/                        # Application shell: App model, views, commands, dialogs, sessions, platform services
│   ├── main.go                 # Startup, window, close backup, platform services
│   ├── app.go / app_docs.go / document.go
│   ├── session*.go / clipboardhistory.go
│   ├── actions_*.go / editor_ops.go / search.go / fileops.go / browse.go
│   ├── settings.go / fileguard.go / watch.go / tree.go / gc.go
│   ├── spell*.go / regexcapture.go / snippets.go / customcmds.go
│   ├── print_layout.go / printsetup.go / print_*.go / styleconfig.go
│   ├── ribbon*.go / icons.go / theme_gallery.go / language_dialog.go
│   ├── view*.go / dialogs.go / overlays.go
│   ├── shellmenu*.go / fileops_platform_*.go
│   └── *_test.go
└── internal/                   # Feature packages
    ├── bowpadlang/             # Language definitions, BowPad tokenizers and tests
    ├── printstyle/             # Token style tables, StyleColors, language overrides, token backgrounds
    ├── theme/                  # Theme families, Light/Dark palettes, syntax colors
    ├── encoding/               # Encoding detection, decoding/encoding, BOM
    ├── branding/               # Logo and SVG assets (go:embed)
    ├── packaging/              # --package command and tests
    └── win11menu/              # Windows 11 MSIX/COM menu integration and assets
```

### Design notes

- State lives in `ui.Signal`s on `App` and `Document`; the view is built once and bindings follow the signals.
- Each open document owns its own `editor.Buffer` / `editor.State`; switching tabs only re-mounts the editor view and keeps undo history, scroll position and selections.
- Encoding, themes, languages, styles and packaging are split into `internal` packages with thin compatibility layers in `app`; editing/saving logic is separated from UI for direct unit testing.
- Slow operations (file dialogs, folder search/replace) run in goroutines when a window exists and post back through `Window.Update`; headless tests run them synchronously for determinism.

## Tests and Quality

```powershell
go test ./...          # 204 tests, all passing
go vet ./...
```

Coverage includes:

- theme families/variants, migration, Theme Gallery and WCAG AA contrast checks;
- ribbon layout, three ribbon sizes, collapse/expand, command palette and shortcuts;
- de-duplicated Settings with numeric steppers and Ctrl+wheel zoom;
- document editing, saving, reloading, encoding round-trips, Find/Replace, regex capture, snippets and custom commands;
- close-tab Save/Don't Save/Cancel prompts, silent app-close backup and restore, per-tab undo history;
- detection, keywords, literals and multi-line states for all 144 languages plus BowPad language-port parity tests;
- print pagination, GDI/pure-Go preview, PostScript, syntax styles and token backgrounds;
- large-file memory optimizations, deferred GC and memory release after closing, opening arbitrary files, the hard system-memory limit and read-only preview;
- Windows 11 MSIX/COM manifest and artifact validation, plus native UI Tester interaction for cursor, tabs and file tree.

## Known Differences and Limitations

- **BowPad's plugin system is intentionally not included** (JScript/VBScript plugins, online plugin lists, etc.).
- Windows is the primary verified platform; Linux/macOS cross-compile and provide pure-Go print/preview fallbacks, but full interactive testing on those systems is limited.
- The signed Windows 11 MSIX sparse package requires administrator approval in UAC on first registration; ARM64 targets are cross-compiled and PE/resource-validated, not yet fully exercised on ARM64 hardware.
- CJK system spell checking requires the corresponding Windows spell-check language pack.
- Some languages use MyGo lexers or project-maintained approximate parser/lexer rules rather than porting every literal style of every Scintilla lexer.
- Files larger than total system memory are refused; files that fit system memory but exceed the available-memory loading budget open as a 16 MiB read-only preview.
- Theme coverage goes beyond BowPad's original light/dark pair with VS Code, Eclipse, IntelliJ IDEA and Solarized families plus the Theme Gallery.

## Acknowledgements

- **BowPad** — special thanks to the BowPad project and its author. MyGoPad's interface vision, ribbon workflow, editing habits, language highlighting, printing rules and many details come from BowPad. This project is a Go/MyGo rewrite and tribute: <https://github.com/rkothe/BowPad>
- **MyGo** — thanks for the native UI, editor Buffer/highlighting, window, printing and graphics foundation: <https://github.com/egoist/mygo>
- Thanks to the Go community and the authors of `golang.org/x/text`, `golang.org/x/image` and the other dependencies.

---

<p align="center">MyGoPad · Rewriting the BowPad experience in Go</p>
