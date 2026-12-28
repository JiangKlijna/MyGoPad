# AGENTS.md — MyGoPad development guide

This file is for developers and coding agents working on MyGoPad. User-facing
documentation lives in `README.md` (English, default) and `README.zh-CN.md`
(Simplified Chinese); keep those two files product-focused (features, usage and
high-level limitations only — no build commands, package flags, code layout,
test counts or internal implementation details).

## Project facts

- Module: `github.com/jiangklijna/MyGoPad`
- Go: **1.27.3** (see `go.mod`)
- UI: [`github.com/egoist/mygo`](https://github.com/egoist/mygo) `v1.0.0-beta.16`
  (`ui`, `ui/editor`, `style`). No WebView/HTML/JavaScript for the UI.
- Plugin engine: `github.com/robertkrimen/otto v0.5.1` (pure-Go **ES5**).
  go-quickjs and goja were tried and removed for binary size; do not reintroduce
  them without explicit approval.
- Other direct deps: `golang.org/x/text`, `golang.org/x/image`.
- The app is a BowPad-inspired independent rewrite/tribute, not an official
  BowPad project and not a port of BowPad's C++/JScript plugins.

## Commands

```powershell
go run .                     # run from the repo root
go build -o mygopad.exe .    # build for the current platform
go test ./...                # all tests
go vet ./...                 # static checks
gofmt -w <changed .go files> # format changed files
```

- Windows packaging needs `windres` (MinGW binutils) on `PATH` for the exe icon.
- Windows ARM64 packaging patches the COFF machine/relocation types in
  `internal/packaging`.

### Full packaging (required after every completed change)

The user requires a full rebuild of all targets after each finished change:

```powershell
go run . --package --all
```

This writes to `dist/` (gitignored):

- `mygopad-windows-amd64.exe`, `mygopad-windows-arm64.exe`
- `mygopad-linux-amd64`, `mygopad-linux-arm64`
- `mygopad-darwin-amd64`, `mygopad-darwin-arm64`
- `logo.ico`, `logo.svg`, `logo-wordmark.svg`

Packaging in `internal/packaging/package.go` uses:

- `go build -trimpath -buildvcs=false -gcflags=all=-l`
- `-ldflags "-s -w -buildid="` plus `-H windowsgui` on Windows.

Constraints:

- **Every packaged binary must stay under 25 MiB** (currently ~20.8–24.2 MiB).
- **Do not use UPX** or any runtime self-unpacking wrapper; the user explicitly
  rejected it. Size is controlled by the Otto engine, avoiding `net/http` in
  plugins, and the build flags above.
- If an old `dist\mygopad-windows-amd64.exe` is running, Go may leave a locked
  `mygopad-windows-amd64.exe~` backup; it can be deleted after closing the app.

## Code layout

```text
main.go                     entry point, calls app.Main
app/                        application layer (App, Document, views, commands, dialogs, platform glue)
internal/bowpadlang/        144 languages, BowPad tokenizers, language tests (.txt maps to Log)
internal/printstyle/        editor/print token styles, StyleColors, language overrides, token backgrounds
internal/theme/             5 theme families, UI palettes, 25-token syntax colors
internal/encoding/          BOM/UTF detection, legacy CJK encoding scoring, decode/encode helpers
internal/plugins/           plugin folder storage, Otto runner, shell command execution, HTTP client
internal/branding/          logo code and embedded SVG assets
internal/packaging/         --package CLI, cross-target builds, ICO/resource/COFF checks
internal/win11menu/         Windows 11 MSIX sparse package + COM DLL integration and assets
```

Keep new code in the appropriate package. `app` holds UI-coupled code and thin
compatibility wrappers; standalone logic belongs in `internal/*` with direct
tests. `internal/plugins` must not import `net/http` (size); see HTTP below.

## Architecture and conventions

- State lives in `ui.Signal`s on `App` / `Document`; the view is built once and
  bindings follow signals. Long operations use `a.runAsync` + `a.uiDo`; headless
  tests execute both synchronously for determinism.
- Each open document owns `editor.Buffer` and `editor.State`; switching tabs
  re-mounts the editor view without losing undo history/selections/scroll.
- Settings: de-duplicated. Theme/Appearance (Tool → Appearance), Word wrap/Line
  numbers/Whitespace/Auto Braces/Autocomplete/Load Session (Tool → Show), Spell
  Check switch (Tool → Tools → Spelling), file-tree width (divider drag) have no
  Settings-dialog duplicates. Numeric settings use visible `− / value / +`
  controls. The top-right Settings gear was removed; Settings lives in
  Tool → Tools and the command palette.
- Ribbon: two tabs **Main** and **Tool** (clicking the active tab collapses the
  body). Tool groups in order: Show, Zoom, Print, Appearance, Ribbon, Tools,
  Plugins. `Plugin Manager` is in the Tools group (second column, after
  Shortcuts); the final `Plugins` group holds only configured plugin buttons and
  is omitted when there are none.
- Themes: families `bowpad` (default), `vscode`, `eclipse`, `idea`, `solarized`,
  each with `light`/`dark` and `system` (follow desktop). `View`/`Appearance` in
  the ribbon is now Tool → Appearance: Light, Dark, Themes. Theme Gallery shows
  family Light/Dark cards. Old theme IDs migrate in `internal/theme`.
- Editor interactions:
  - Ctrl/Cmd + mouse wheel zoom: 10% steps, 50%–300%, plain wheel scrolls.
  - Alt+click toggles carets; **Alt+drag selects columns** without Shift. MyGo's
    editor only does column selection with Alt+Shift by default, so
    `app/altdrag.go` intercepts Alt pointer gestures through `State.OnInput`
    (columns clamp to UTF-8 rune boundaries). Keep this behavior.
  - `.txt` files use the Log syntax language (`internal/bowpadlang`).
- File opening / memory policy (`app/fileguard.go`, `app/document.go`):
  - Never reject by extension or “looks binary” content checks.
  - Only hard rejection: file size > total physical system memory
    (`systemMemoryLimitError`; Windows `GlobalMemoryStatusEx`, Linux
    `/proc/meminfo`).
  - If size > 16 MiB and estimated peak (`2*size + 128 MiB`) exceeds available
    memory budget (25% headroom), open the first 16 MiB as a read-only preview:
    title `(preview)`, status `<n> preview of <file>`, toast; saving over the
    original and turning off read-only are blocked.
  - No duplicate `Saved`/`DiffBase` buffer over 4 MiB; skip token background
    scans, custom mark scans and session undo capture for large docs; zero-copy
    UTF-8 load; stream UTF-8 saves/backups; defer GC until after the next frame
    (`AfterFrame` + ~20 ms timer in `app/gc.go`) and call `debug.FreeOSMemory()`.
  - Tool → Tools → GC uses the same FreeOSMemory path.
- Encoding (`internal/encoding`): BOM checks first; BOM-less UTF-16/32; valid
  UTF-8; explicit non-UTF-8 fallback wins; otherwise scored legacy CJK detection
  (GBK, then Big5, Shift_JIS, EUC-JP, EUC-KR; GB18030 if GBK fails) before
  Windows-1252. Score common Han/kana/Hangul vs control/replacement runs.
- Close/session: closing a dirty *tab* prompts native Save / Don't Save / Cancel
  (Save default, Cancel cancel, Don't Save destructive). Save/discard semantics:
  Don't Save does not create a `closed/` backup. Closing the *app* never prompts:
  dirty buffers go to `backup/` and restore as modified; external newer disk
  copies win. Per-tab selections/folds/scroll/undo history are persisted.
- Windows printing uses native `PrintDlgExW` / `Print Now` / `PageSetupDlgW`;
  other OSes use pure-Go preview + DSC PostScript.
- Windows 11 context menu uses embedded MSIX/DLL resources in
  `internal/win11menu`; classic registry menu is the fallback.

## Plugin system (`internal/plugins`, `app/plugins.go`, `app/plugin_dialog.go`)

- Storage: one folder per plugin under `<config>/plugins/<id>/` with
  `plugin.json` (name, description, icon, color, shortcut) and `plugin.js`.
  Plugins are **JavaScript (ES5) only**; there is no declarative command-line
  field in the UI/model. Legacy `plugin.json` files with `"command"` are loaded
  through `CommandTemplateScript` into JS scripts.
- Seeding: `.defaults.json` in the plugins dir records seeded defaults. Fresh
  installs get **Format JSON**, **Date**, **Public IP**. New defaults are added
  once on upgrade; defaults the user deleted are not recreated. Migrations in
  `Ensure`:
  - old bundled `go-fmt` / “Go fmt” is removed and replaced by Date;
  - old Date scripts containing `date /t` or `yyyy-MM-dd ddd HH:mm:ss` are
    upgraded to the current numeric format script.
- Default Date script: unified `YYYY-MM-DD HH:MM:SS` (e.g.
  `2026-12-28 22:17:27`). Windows: PowerShell
  `[DateTime]::Now.ToString('yyyy-MM-dd HH:mm:ss',[Globalization.CultureInfo]::InvariantCulture)`;
  Unix: `LC_ALL=C date '+%Y-%m-%d %H:%M:%S'`. Output is inserted at the caret
  with a trailing newline. Keep this format numeric — no weekday/locale text.
- Legacy Custom Commands in `Settings.CustomCommands` are migrated on startup
  into JS plugins via `plugins.CommandTemplateScript(cmd)` (expands `{file}`,
  `{dir}`, `{name}`, `{line}`, `{sel}` via `MyGoPad.*` inside JS), then the
  settings field is cleared.
- `MyGoPad` API: `getText()`, `setText(v)` (selection if one exists, otherwise
  whole document), `insertText(v)` (at caret, collapses/replaces selection),
  `getSelectedText()`, `getDocumentText()`, `setDocumentText(v)`,
  `hasSelection()`, `getFilePath()`, `getFileName()`, `getDir()`, `getLine()`,
  `getColumn()`, `getLanguage()`, `getEncoding()`, `getOS()`,
  `runCommand(command, input)` → `{code, stdout, stderr}`, `httpGet(url)` →
  `{status, body}`, `alert()`/`log()`/`debugprint()`. Scripts implement
  `Execute()` and return `true` for success (false/undefined handling: only
  boolean `false` marks failure; returning `undefined` is accepted).
- Execution: `app.runPlugin` snapshots active doc/selection/cursor on the UI
  thread, runs `plugins.Execute` on a goroutine (`runAsync`), and applies the
  result via `uiDo`. Reject read-only/preview edits; discard output if the
  buffer version changed meanwhile. The host applies the minimal UTF-8-safe byte
  edit as one undo step named `Plugin: <name>`, preserving or overriding
  selection as returned by the script. Otto script timeout is 10 s via
  `vm.Interrupt`; stack depth limit 512; panics are recovered.
- Shell commands (`RunShellCommand`): `cmd /C` on Windows, `sh -c` elsewhere.
  - Output decoding: on Windows, stdout/stderr are decoded from the console/OEM
    code page (`GetConsoleOutputCP`/`GetOEMCP`; 936 GBK etc.) to UTF-8 in
    `output_windows.go` / `output.go`; never treat raw Windows console bytes as
    UTF-8 directly.
  - Console flashing: Windows commands must go through `hideCommandWindow`
    (`proc_windows.go`, `HideWindow + CREATE_NO_WINDOW`) so plugin commands do
    not flash a black console window. Keep this for any new command execution.
- `httpGet`: no `net/http` import to keep binaries small.
  - Windows: direct WinHTTP via `syscall` (`http_windows.go`).
  - Linux/macOS: system `curl` (`http_other.go`).
  - Shared validation/redirect logic in `http.go` (custom URL parsing, no
    `net/url`); http/https only, max 5 redirects, 1 MiB body limit, 15 s timeout.
- Plugin manager UI (`app/plugin_dialog.go`): 1060×740 left/right layout.
  - Left sidebar: plugin list (`Plugin: <name>`), New Plugin, Open Folder.
  - Right panel: Name/Description, a **visual icon grid** (never a text-only
    dropdown), color swatches + hex input, Shortcut + hint, a large script
    `TextArea` (`Plugin script`), Save Plugin / Run / Delete Plugin.
  - There is intentionally **no Command line field**; do not add it back.
  - Icon catalog `pluginIconChoices` in `app/plugins.go` has 60+ entries; SVG
    icons live in `app/icons.go`. Keys and labels must be unique; tests require
    at least 60 choices. Each icon button label is `Plugin icon <Label>`.
- Ribbon plugin buttons are colored/tinted using the plugin color and icon;
  shortcuts register through `effectiveAppShortcuts`; command palette includes
  `plugin:<id>` entries. `Plugin Manager` palette command ID is `tools.plugins`.

## Testing

- Run `go test ./...`, `go vet ./...`, and `gofmt -l` on changed files.
- App tests use `ui.NewTester(a.view, 1360, 860)` and `newTestApp(t)` from
  `app/app_test.go` (temp config dir, stubbed platform services). Headless
  `runAsync`/`uiDo` run synchronously; `a.gc` is injectable.
- Plugin tests in `internal/plugins` cover folder storage, defaults/upgrades,
  JS execution, placeholders, timeout, HTTP redirects/chunked, Windows code-page
  decoding, hidden console attributes, and real `date` output format.
- Tests currently total ~228; do not mention test counts in README.

## Known constraints / environment notes

- Windows is the primary verified platform; Linux/macOS are cross-compiled and
  have pure-Go print preview fallback. Linux/macOS `httpGet` requires `curl` in
  `PATH`.
- Windows 11 signed MSIX sparse package registration still needs admin UAC on
  first run; ARM64 builds are cross-compiled/PE-validated, not fully run on
  hardware. CJK system spell-checking needs the corresponding Windows language
  pack.
- Keep `README.md` / `README.zh-CN.md` free of development instructions. Put
  build, packaging, code structure, architecture, test and agent guidance here.
