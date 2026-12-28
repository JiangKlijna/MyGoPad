<p align="center">
  <img src="internal/branding/assets/logo.svg" width="112" alt="MyGoPad logo">
</p>

<h1 align="center">MyGoPad</h1>

<p align="center">
  A BowPad-style native text editor built in Go with MyGo's native UI<br>
  Pure Go · GPU-drawn · No WebView or HTML · Single executable
</p>

<p align="center">
  <a href="README.zh-CN.md">简体中文</a>
</p>

---

MyGoPad is a fast native text editor for Windows, Linux and macOS. Its entire
interface — ribbon, dialogs, file tree, command palette, status bar and editor —
is drawn with [MyGo](https://github.com/egoist/mygo)'s native UI. There is no
Electron, WebView or HTML, and it ships as a single executable.

## A tribute to BowPad

MyGoPad is an independent rewrite and tribute to [BowPad](https://github.com/rkothe/BowPad).
**Special thanks to the BowPad project and its author**: BowPad's ribbon
workflow, editing habits, language highlighting, printing rules and attention to
detail are the direct inspiration for MyGoPad. This project would not exist
without BowPad.

MyGoPad is not an official BowPad project and is not a port of BowPad's C++
source. It has its own plugin system inspired by BowPad's plugin idea; BowPad's
JScript/VBScript `.bpj`/`.bpv` plugins are not compatible.

## Highlights

- **Native BowPad-style ribbon** — **Main** and **Tool** tabs, collapsible
  body, Small / Default / Large sizes, colorful icons and live checked states.
- **5 theme families with Light / Dark variants** — BowPad, VS Code, Eclipse,
  IntelliJ IDEA and Solarized, plus a visual **Theme Gallery** and Follow System
  appearance.
- **144 syntax languages** — including dedicated BowPad-style highlighting for
  Nginx, Log, Diff, Markdown, Makefile, SQL, AutoHotkey, CSV, Erlang, Tcl, JSON
  and more. Plain `.txt` files use the Log highlighting.
- **Complete editing workflow** — Alt+click multi-cursor, Alt+drag column
  selection, find/replace, Find in Files, symbol navigation, snippets,
  autocomplete, bracket matching, folding, bookmarks, Custom Marks and Style
  Configurator.
- **JavaScript plugins** — configurable buttons at the end of the Tool ribbon
  with custom icon, color and shortcut; scripts can edit the selection or whole
  document, run shell commands and fetch HTTP(S) URLs. Includes a Plugin Manager
  with a visual icon picker and default **Format JSON**, **Date** and
  **Public IP** plugins.
- **Careful sessions and closing** — closing a dirty tab asks Save / Don't Save /
  Cancel; closing the app never interrupts you and silently backs up unsaved
  work for the next launch.
- **Large-file protection** — files are never rejected for looking binary; only
  files larger than total system memory are refused. Memory-constrained large
  files open as a read-only 16 MiB preview, and closing a large tab returns its
  memory to the OS.
- **Native printing and Windows integration** — native Print, Print Preview and
  Page Setup, Windows 11 Explorer context menu, classic Explorer context menu
  and multi-platform builds.

## Features

### Interface and themes

- Two ribbon tabs: **Main** (file and editing commands) and **Tool** (Show, Zoom,
  Print, Appearance, Ribbon, Tools and Plugins). Clicking the active tab
  collapses or expands the ribbon body.
- **Tool → Ribbon** offers **Small / Default / Large** toolbar sizes; the
  command palette offers `Ribbon Size: Small / Default / Large` too.
- **Tool → Tools** contains Full Screen, Console, Explorer, Spelling, Snippets,
  Style Colors, Shortcuts, GC, Settings, About and **Plugin Manager**.
- **Tool → Appearance** holds the current theme family's **Light / Dark** switch
  and **Themes** entry. The Theme Gallery offers Light / Dark / Follow System and
  side-by-side Light/Dark preview cards for all five families.
- The tab strip has Tab List on the left, double-click empty space to create an
  untitled tab, a right-click menu with **Open in File Explorer** (disabled for
  untitled tabs) and close commands, plus drag-to-reorder tabs.
- The status bar shows document summary, line/column/selection, read-only,
  lines/size, line ending, encoding, language and zoom.

### Editor and files

- Multi-tab editing, multi-cursor, selections, undo/redo, and line operations
  (move, duplicate, join, sort, remove empty lines, trim, tabs↔spaces, case
  conversion, title case).
- **Alt + click** adds or removes a caret; **Alt + drag** selects a rectangular
  column across lines without needing Shift.
- **Ctrl + mouse wheel** (Cmd + wheel on macOS) zooms the font in 10% steps from
  50% to 300%; `Ctrl+=` / `Ctrl+-` / `Ctrl+0` also work.
- Encodings: automatic BOM / UTF-8 / BOM-less UTF-16 / UTF-32 detection, plus
  automatic recognition of legacy CJK files (GBK, GB18030, Big5, Shift_JIS,
  EUC-JP, EUC-KR) before falling back to Windows-1252. **Load as** and
  **Convert to** cover UTF-8, UTF-8 BOM, UTF-16 LE/BE, UTF-32 LE/BE,
  Windows-1252, ISO-8859-1, GB18030, GBK, Big5, Shift_JIS, EUC-JP and EUC-KR.
- Saving preserves each file's encoding, BOM and per-line endings (CRLF, LF, CR
  and mixed); empty documents remember the default line ending.
- Font family, size, bold and italic; line numbers, soft wrap, whitespace
  display, active-line highlight, bracket colors, folding, Minimap and wrap
  indent.
- Settings are de-duplicated: Theme and Light/Dark live in **Tool → Appearance**;
  Word Wrap, Line Numbers, Whitespace, Auto Braces, Autocomplete and Load Session
  live in **Tool → Show**; the Spell Check switch lives in **Tool → Tools →
  Spelling**. Settings itself covers font, editor, spell-check options, files and
  session behavior, with visible `− / value / +` controls for numeric values.
- Open files from the command line or drag and drop them onto the window; the
  file tree follows the active file's folder or a pinned folder.

### Search, tools and extensions

- Find/replace in the current file with case, whole-word, regex and selection
  options; Find in Files, Find File (substring and `*`/`?` wildcards), Search
  Open Tabs, Replace in Folder / Open Tabs and Regex Capture.
- **Highlight text in the document** with Custom Marks 1–4.
- **Snippet Manager** with built-in language snippets; command palette
  (`Ctrl+Shift+P`) searches every command and shows active shortcuts.
- **Style Configurator** for foreground/background colors and bold, italic,
  underline, font family and size scale of 10 token classes.
- **Keyboard Shortcuts** editor for recording overrides, conflict detection and
  restoring defaults (plugin shortcuts are edited in the Plugin Manager).
- **Clipboard history** (Paste History): native clipboard monitoring, 20-entry
  de-duplication, click-to-paste and clear.
- **Spell checking**: Windows system Spell Checking API for plain text and code,
  built-in English dictionary, user dictionary and suggestions; configurable
  language, uppercase-word and check-all options.
- **Go to Line** non-modal bar that jumps as you type; Go to Symbol; Go to
  Matching Brace; Random File; Open Recent; New Copy; Delete File (recycle bin);
  Show File Properties.

### Plugins

- Open the **Plugin Manager** from **Tool → Tools → Plugin Manager**. The last
  group of the Tool ribbon — **Plugins** — contains only your configured plugin
  buttons.
- Each plugin has a name, description, icon, color and optional shortcut. The
  Plugin Manager uses a roomy left/right layout: the plugin list is a sidebar on
  the left, and the right side has the fields, color swatches, a large script
  editor and a **visual icon grid** with 60+ icons (click the icon itself, not a
  text-only dropdown).
- Plugins are JavaScript (ES5) scripts with an `Execute()` function. The
  `MyGoPad` object lets scripts read and replace the selection or whole document,
  insert text at the caret, inspect the current file and cursor, execute shell
  commands and fetch HTTP(S) URLs. Commands launched by plugins run without
  flashing a console window on Windows.
- Three plugins are created on first launch and added once on upgrade without
  recreating plugins you deleted:
  - **Format JSON** — pretty-prints the selected JSON or the whole document.
  - **Date** — runs the system date command and inserts the result in the
    unified `YYYY-MM-DD HH:MM:SS` format.
  - **Public IP** — fetches the current public IP from `ifconfig.me` and inserts
    it into the document.
- Existing Custom Commands from older versions are migrated to plugins
  automatically. Each plugin lives in its own folder under the configuration
  directory.

### Sessions, backups and closing

- **Closing a dirty tab inside the app** asks **Save / Don't Save / Cancel**:
  - Save writes back to the existing path (untitled documents ask for Save As);
  - Don't Save discards changes and closes the tab;
  - Cancel keeps the tab open.
- **Closing the app** never prompts: unsaved changes are silently backed up and
  restored as modified tabs on the next launch. If the original file was changed
  on disk after closing, the newer disk version wins.
- Selections, folds, scroll positions and undo/redo history are saved per tab
  and restored on the next launch.
- Settings, session, recent files, window state, Page Setup margins, plugins,
  shortcuts, snippets and the user dictionary live in the configuration
  directory (`%APPDATA%\mygopad` on Windows).
- External file changes are watched: clean documents reload automatically and
  modified documents show a notice.

### Large files and memory

- There is no binary/extension rejection: every file opens as text.
- The only hard limit is total physical system memory: files larger than that
  are refused before reading.
- If a file fits system memory but exceeding the safe loading budget for current
  available memory, MyGoPad opens the first 16 MiB as a read-only preview. The
  tab title shows `(preview)`, the status bar shows `<preview> preview of
  <original>`, saving over the original is blocked, and the preview cannot be
  made writable.
- Large documents automatically skip unnecessary background work so big logs
  stay responsive.
- Closing a large tab triggers a deferred garbage collection and returns freed
  memory to the operating system; **Tool → Tools → GC** does the same on demand.

### Syntax highlighting

MyGoPad ships with 144 syntax languages:

- BowPad-style highlighting for Nginx, Log (also used for `.txt`), Diff/Patch,
  Markdown, JSON/JSON Lines, Makefile, SQL (with SQL*Plus variant), AutoHotkey,
  AsciiDoc, CSV, PO, MPT Log, Rebol, Smalltalk, Erlang, Tcl, Forth, CSound,
  AviSynth, HEX Intel/S-Record/Tektronix, MetaPost, Modula, ECL, OCaml,
  Snippets, Errorlist, EscSeq, ASN.1 and more.
- Templates and shaders: Handlebars, Twig, Liquid, GLSL, WGSL, HLSL, Razor, JSP,
  ASP and others.
- Syntax colors and print styles follow BowPad's palette, with per-language
  color overrides and token background rules.

### Printing

- **Print…** uses the native Windows print dialog; **Print Now** prints to the
  default printer; **Print Preview** renders at 192 DPI; **Page Setup…** adjusts
  margins.
- Pagination follows BowPad/Scintilla rules: word wrapping, style-boundary
  wrapping, wrap indent, line-number column, selection printing, syntax token
  colors and attributes, literal backgrounds, custom styles and token
  backgrounds.
- Non-Windows platforms provide a pure-Go preview and a DSC PostScript fallback.

### Windows integration

- **Windows 11 modern Explorer context menu** for files.
- **Classic Explorer context menu** fallback ("Open with MyGoPad"), requiring no
  administrator rights.
- Register and unregister the context menu from the command palette.
- Multi-platform packaged builds include support for Windows (x64 and ARM64),
  Linux (x64 and ARM64) and macOS (Intel and Apple Silicon).

## Keyboard shortcuts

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
| `Alt` + click / `Alt` + drag | Add or remove a caret / select a column across lines |
| `Ctrl+Alt+D` | Toggle current theme family Light / Dark |
| `Ctrl+M` | Toggle bookmark |
| `Ctrl+D` | Delete current line |
| `F11` | Full screen |

## Notes and limitations

- Plugins use MyGoPad's own JavaScript (ES5) system; BowPad's JScript/VBScript
  `.bpj`/`.bpv` scripts, plugin menus and online plugin list are not compatible.
- Windows is the primary tested platform. Linux/macOS builds provide pure-Go
  print preview fallbacks; plugin HTTP requests on Linux/macOS use the system
  `curl`.
- The Windows 11 signed MSIX sparse package may ask for administrator approval
  via UAC on first registration; ARM64 builds have not been fully exercised on
  ARM64 hardware.
- CJK system spell checking requires the corresponding Windows spell-check
  language pack.
- Some languages use MyGo lexers or project-maintained rules rather than porting
  every literal style of every Scintilla lexer.

## Acknowledgements

- **BowPad** — special thanks to the BowPad project and its author. MyGoPad's
  interface vision, ribbon workflow, editing habits, language highlighting,
  printing rules and many details come from BowPad. This project is a Go/MyGo
  rewrite and tribute: <https://github.com/rkothe/BowPad>
- **MyGo** — for the native UI, editor buffer/highlighting, window, printing and
  graphics foundation: <https://github.com/egoist/mygo>
- **Otto** — for the small pure-Go ES5 JavaScript engine that powers plugins:
  <https://github.com/robertkrimen/otto>
- Thanks to the Go community and the authors of `golang.org/x/text`,
  `golang.org/x/image` and the other dependencies.

---

<p align="center">MyGoPad · Rewriting the BowPad experience in Go</p>
