<p align="center">
  <img src="internal/branding/assets/logo.svg" width="112" alt="MyGoPad logo">
</p>

<h1 align="center">MyGoPad</h1>

<p align="center">
  用 Go 和 MyGo 原生 UI 重写的 BowPad 风格文本编辑器<br>
  纯 Go、GPU 绘制、无 WebView / HTML / JavaScript，单个二进制即可运行
</p>

<p align="center">
  <a href="README.md">English</a>
</p>

---

MyGoPad 是一个面向 Windows、Linux 和 macOS 的原生文本编辑器。它使用
[MyGo](https://github.com/egoist/mygo) 的 `ui` 与 `ui/editor` 绘制整个界面、对话框、文件树、命令面板和编辑器，不使用 Electron、WebView 或任何网页技术。

项目以 [BowPad](https://github.com/rkothe/BowPad) 为蓝本，用 Go 从零重写了它的功能区交互、编辑工作流、语言高亮、会话安全和打印行为。**特别感谢 BowPad 项目及其作者**：BowPad 多年来积累的设计、细节和体验是 MyGoPad 的直接灵感来源；没有 BowPad，就没有这个项目。

> **与 BowPad 的关系**
>
> - MyGoPad 是对 BowPad 的独立重写与致敬，不是 BowPad 官方项目，也不是对 BowPad C++ 源码的移植。
> - 功能区布局、快捷键习惯、文件树、打印/语言样式等大量行为参考了 BowPad。
> - 按项目选择，**不实现 BowPad 的插件系统**（JScript/VBScript 插件、插件菜单/配置、在线插件列表）。
> - 在主题、跨平台、超大文件防护等方面，MyGoPad 做了面向 Go 与 MyGo 原生 UI 的扩展。

## 亮点

- **BowPad 风格原生功能区**：合并后的 Edit / View 标签、可折叠功能区、Small / Default / Large 三档大小，彩色图标与当前状态高亮。
- **5 个主题家族，各带 Light / Dark 变体**：BowPad、VS Code、Eclipse、IntelliJ IDEA、Solarized；内置 **Theme Gallery** 可视化选主题，并支持 Follow System。
- **144 种语法语言**：覆盖 347 个扩展名与 29 个精确文件名，包含 BowPad 的 Nginx、Log、Diff、Markdown、Makefile、SQL、AutoHotkey、CSV、Erlang、Tcl、JSON、EscSeq 等专用 tokenizer。
- **完整编辑体验**：多光标、查找/替换、Find in Files、符号/定义跳转、代码片段、自动补全、括号匹配、折叠、书签、Custom Marks、Style Configurator。
- **谨慎的会话与关闭策略**：软件内部关闭脏标签询问 Save / Don't Save / Cancel；关闭应用不打断操作，而是静默备份未保存内容并在下次启动恢复为修改状态。
- **大文件与内存防护**：不按“看起来像二进制”拒绝文件；只有文件大于系统物理内存时才拒绝；可用内存不足时自动使用 16 MiB 只读预览；关闭大文件后延迟 GC 并使用 `debug.FreeOSMemory()` 把空闲内存还给操作系统。
- **原生 Windows 集成**：原生打印/打印预览/Page Setup、Windows 11 顶层右键菜单（MSIX sparse package + COM DLL）、经典资源管理器右键菜单、多目标 `--package` 打包。

## 快速开始

环境要求：

- Go **1.27.3** 或更新版本
- 依赖 `github.com/egoist/mygo v1.0.0-beta.16`

```powershell
# 在仓库根目录运行
go run .

# 构建当前平台可执行文件
go build -o mygopad.exe .
.\mygopad.exe              # 恢复上次会话或新建空白文档
.\mygopad.exe main.go      # 打开文件，文件树自动跟随所在目录

# 运行测试与静态检查
go test ./...
go vet ./...
```

### 打包

```powershell
# 打包当前平台到 dist/
go run . --package

# 打包全部默认目标：
# windows/amd64, windows/arm64, linux/amd64, linux/arm64, darwin/amd64, darwin/arm64
go run . --package --all

# 自定义目标与输出目录
go run . --package --targets windows/amd64,windows/arm64 --out dist
```

- Windows 目标会生成多尺寸 `logo.ico`、嵌入 SVG 资源并设置 `-trimpath -ldflags "-s -w -H windowsgui"`。
- Windows 打包需要 PATH 中有 `windres`（MinGW binutils）来嵌入 exe 图标。
- ARM64 Windows 目标通过 COFF 补丁设置 machine 与 relocation 类型，并使用 ARM64 资源/内嵌 Shell 扩展。

模块路径：`github.com/jiangklijna/MyGoPad`

## 功能一览

### 界面与主题

- 顶部只保留 **Edit / View** 两个功能区标签；再次点击当前标签可折叠/展开功能区，折叠后保留顶栏并把空间让给编辑区。
- **View → Ribbon** 提供 **Small / Default / Large** 三档大小，当前档高亮；命令面板同样提供 `Ribbon Size: Small / Default / Large`。
- **View → Appearance** 只放当前主题家族的 **Light / Dark** 切换和 **Themes** 入口，不在工具栏列出各主题家族。
- 5 个主题家族：**BowPad、VS Code、Eclipse、IntelliJ IDEA、Solarized**，每个家族自带 Light/Dark 完整 UI 调色板与 25-token 语法色。
  - 点击 **Themes** 打开 Theme Gallery：顶部 Appearance 条提供 Light / Dark / Follow System，下方 5 个家族各并排显示 Light/Dark 预览卡片，点击卡片同时选定家族与变体。
  - 命令面板提供 `Theme: <家族>` 与 `Appearance: Light / Dark / Follow System`；`Ctrl+Alt+D` 切换当前家族明暗。
- 文件标签栏：左侧 Tab List，双击空白区域新建未命名标签，右键菜单含 **Open in File Explorer**（未命名文档禁用）、关闭当前/其他/左侧/右侧/全部标签。
- 状态栏：Summary 文档摘要、行列/选区、只读、行数/大小、行尾、编码、语言、缩放百分比。

### 编辑器与文件

- 多标签、多光标、选区、撤销/重做、行操作（移动/复制/合并/排序/去空行/Trim/Tab↔空格/大小写/标题）。
- **Ctrl + 鼠标滚轮**（macOS 为 Cmd + 滚轮）按 10% 步进缩放字体，范围 50%–300%，状态栏同步；`Ctrl+=` / `Ctrl+-` / `Ctrl+0` 仍可用。
- 编码：自动检测 BOM / UTF-8 / 无 BOM UTF-16 / UTF-32，回退 ANSI；支持 UTF-8、UTF-8 BOM、UTF-16 LE/BE、UTF-32 LE/BE、Windows-1252、ISO-8859-1、GB18030、GBK、Big5、Shift_JIS、EUC-JP、EUC-KR。
- 支持 **Load as** 与 **Convert to**，保存时保留原编码、BOM 和逐行换行（CRLF/LF/CR/混合）；空文档也会记住默认行尾。
- 字体族、字号、粗体、斜体；行号、软换行、空白显示、活动行高亮、括号着色、折叠、缩略图（Minimap）、换行缩进。
- **Settings 已去重**：只保留外部没有直接入口的设置：
  - **Font**：Font size（带 `−`/`+` 与可见数值）、Font family、Bold / Italic
  - **Editor**：Highlight active line、Show minimap、Folding margin、Color matching brackets、Indent with tabs、Tab size、Wrap guide column
  - **Spell check**：Spell check language、Check words with uppercase letters、Check all words (including code)
  - **Files and session**：Auto save、Back up unsaved changes、Remember open tabs、Ask before closing unsaved files、Color tabs by file path、Default encoding / Default line ending
  - Theme/Appearance 在 View → Appearance，Word wrap/Line numbers/Whitespace/Auto Braces/Autocomplete/Load Session 在 View → Show，Spell Check 开关在 View → Tools → Spelling。

### 查找、工具与扩展

- 当前文件查找/替换（大小写、全词、正则、选区内查找）。
- **Find in Files**、**Find File**（子串 / `*` `?` 通配符）、**Search Open Tabs**、**Replace in Folder / Open Tabs**。
- **Regex Capture** 对话框（Edit → Search）：`$&`、`$1`、`${name}`，可复制或插入光标处。
- **Snippet Manager** 与内置语言代码片段；命令面板 `Ctrl+Shift+P` 可搜索执行全部命令并显示快捷键。
- **Style Configurator**：10 类 token 前景色/背景色与粗体/斜体/下划线/字体族/字号缩放，保存在 `styleColors` / `styleColors.attributes`。
- **Custom Commands**、**Keyboard Shortcuts**（录制覆盖、冲突检测、恢复默认）。
- **剪贴板历史**（Paste History）：原生监听系统复制、20 条去重、点击粘贴、可清空。
- **拼写检查**：Windows 系统 Spell Checking API（纯文本 ComprehensiveCheck，代码按词检查）、内置约 9.4 万词英文词典、用户词典、建议菜单；可配置语言、大写词与全文检查。
- 文件树：跟随活动文件或固定目录、Parent Folder、New File/Folder、Rename、Delete、Refresh、Enter Folder；宽度可拖动并持久化，双击恢复默认。
- **Go to Line** 非模态细栏：输入即跳转，无需回车，不阻塞编辑。
- **Random File**、**Open Recent**、**New Copy**、**Delete File（回收站）**、**Show File Properties**。

### 会话、备份与关闭

- **软件内部关闭脏标签**：原生 **Save / Don't Save / Cancel** 确认（默认 Save，Cancel 为取消按钮，Don't Save 标为破坏性操作）。
  - Save：写回原路径；未命名/New Copy 先弹出 Save As。
  - Don't Save：丢弃修改，不创建 `closed/` 备份，下次不恢复。
  - Cancel：保持标签打开；批量关闭遇到 Cancel 即停止。
- **关闭应用**：不弹保存确认；脏标签写入 `backup/`，下次启动恢复为修改状态。若原文件在关闭后被外部更新，优先打开较新的磁盘版本。
- 关闭时保存每个标签的选区、折叠行、滚动位置与撤销/重做历史（约 2 MB 增量、最多 200 步；大文件跳过历史捕获）；下次启动重建完整的 undo/redo 栈。
- 设置、会话、最近文件、窗口状态、换行缩进、Page Setup 边距、自定义命令、快捷键、片段和用户词典保存在配置目录（Windows 为 `%APPDATA%\mygopad`）。
- 外部文件修改监视：干净文档自动重新加载，有未保存修改时提示。

### 大文件与内存策略

MyGoPad 针对大日志和意外打开的巨大文件做了专门处理：

- **不按内容拒绝**：没有二进制扩展名黑名单，也不根据 NUL/控制字符判断“这是二进制文件”；任何文件都可以按文本方式打开。
- **唯一硬限制**：当**文件大小大于系统物理内存总量**时直接拒绝，不读取文件、不创建标签：
  - Windows 使用 `GlobalMemoryStatusEx` 的 `TotalPhys`，Linux 使用 `/proc/meminfo` 的 `MemTotal`。
- **可用内存不足时只读预览**：文件不超过系统内存，但超过 16 MiB 且整份加载的估算峰值（约 2×文件大小 + 128 MiB）超过当前可用内存预算（保留 25% 余量）时，仍会打开该文件，但只读取前 16 MiB 作为 **只读预览**：
  - 标签标题带 `(preview)`，状态栏显示 `<预览大小> preview of <原大小>`，弹出说明提示；
  - 不能关闭只读，也不能保存覆盖原文件，避免 3 GB 级视频拖垮内存。
- **大文件不保留第二份文本**：超过 4 MiB 的文档不创建重复 `Saved`/`DiffBase` 缓冲区；token 背景扫描、自定义标记高亮、会话撤销历史等也会对超大文档跳过。
- **减少隐式全文复制**：UTF-8 加载零拷贝解码；悬停词频分块计数；UTF-8/UTF-8 BOM 保存与 `backup/`、`closed/` 备份流式写入；自动语言探测只取文件名/首行。
- **真正释放内存**：关闭标签后不在旧编辑器树仍被引用时同步 GC，而是等下一帧展示后延迟回收，并调用 `debug.FreeOSMemory()` 把空闲页归还操作系统；View → Tools → **GC** 也使用同样机制。

### 语法高亮

`internal/bowpadlang` 提供 144 种语言（内置语言 + 本项目扩展）：

- 重点实现：Nginx、Log、Diff/Patch、Markdown、JSON/JSON Lines、Makefile、SQL（含 SQL*Plus 包装）、AutoHotkey、AsciiDoc、CSV、PO、MPT Log、Rebol、Smalltalk、Erlang、Tcl、Forth、CSound、AviSynth、HEX Intel/S-Record/Tektronix、MetaPost、Modula、ECL、OCaml、Snippets、Errorlist、EscSeq、ASN.1 等。
- 多数 BowPad 新增语言按 Lexilla lexer 行为逐行移植（状态机、字面量样式、词表、背景色）。
- 模板与着色器：Handlebars、Twig、Liquid、GLSL、WGSL、HLSL、Razor、JSP、ASP 等。
- 编辑器语法色与打印样式共享 `internal/printstyle` 的 BowPad `Properties.ini` 调色板、语言字面量覆盖和 token 背景规则。

### 打印

- **Print…** 通过 Windows 原生 `PrintDlgExW`；**Print Now** 使用默认打印机；**Print Preview** 在 192 DPI 位图上预览。
- **Page Setup…** 调用原生 `PageSetupDlgW`，只调整边距并持久化。
- 按 BowPad/Scintilla 规则分页：始终按单词换行、样式边界换行、换行缩进、行号列、选区打印、语法 token 颜色/粗斜体/下划线/字体/字号缩放、Diff/Markdown 等字面量背景、自定义样式和 token 背景。
- 非 Windows 平台提供纯 Go 预览和 DSC PostScript 回退。

### 打包与 Windows 集成

- `--package` 默认打包当前平台到 `dist/`，`--all` 打包 6 个默认目标；生成 `logo.ico`、`logo.svg`、`logo-wordmark.svg`。
- **Windows 11 顶层现代右键菜单**：`internal/win11menu` 准备稀疏 MSIX 包与内嵌 COM 服务器 `ExplorerCommandVerb.dll`（x64/ARM64），通过 `Add-AppxPackage` 注册并管理证书信任；失败时回退到经典注册表菜单。
- **经典资源管理器右键菜单**：`HKCU\Software\Classes\*\shell\MyGoPad`（“Open with MyGoPad”），无需管理员权限。
- Tools 命令面板提供 **Register / Unregister Explorer Context Menu**。

## 常用快捷键

| 快捷键 | 功能 |
|---|---|
| `Ctrl+N` | 新建未命名文档 |
| `Ctrl+O` | 打开文件 |
| `Ctrl+S` / `Ctrl+Shift+S` | 保存 / 另存为 |
| `Ctrl+W` / `Ctrl+F4` | 关闭当前标签（脏标签询问保存） |
| `Ctrl+F` / `Ctrl+H` | 查找 / 替换 |
| `Ctrl+G` | 打开 Go to Line 非模态栏 |
| `Ctrl+Shift+F` / `Ctrl+P` | 切换文件树 / 打印 |
| `Ctrl+Shift+P` | 命令面板 |
| `Ctrl+=` / `Ctrl+-` / `Ctrl+0` | 放大 / 缩小 / 重置缩放 |
| `Ctrl+` 鼠标滚轮 | 缩放当前标签字体（50%–300%） |
| `Ctrl+Alt+D` | 切换当前主题家族的 Light / Dark |
| `Ctrl+M` | 切换书签 |
| `Ctrl+D` | 删除当前行 |
| `F11` | 全屏 |

## 代码结构

```text
.
├── main.go                     # 程序入口，调用 app.Main
├── go.mod / go.sum             # module github.com/jiangklijna/MyGoPad
├── app/                        # 应用外壳：App 模型、视图、命令、对话框、会话与平台服务
│   ├── main.go                 # 启动、窗口挂载、关闭备份、平台服务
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
└── internal/                   # 按功能拆分的独立包
    ├── bowpadlang/             # 语言规则、BowPad tokenizer、语言测试
    ├── printstyle/             # token 样式表、StyleColors、语言覆盖、背景范围
    ├── theme/                  # 主题家族、Light/Dark 调色板、语法配色
    ├── encoding/               # 编码检测、解码/编码、BOM
    ├── branding/               # logo 与 SVG 资源（go:embed）
    ├── packaging/              # --package 打包命令与测试
    └── win11menu/              # Windows 11 MSIX/COM 菜单集成与资源
```

### 设计要点

- 状态放在 `App` 与 `Document` 的 `ui.Signal` 中；视图只构建一次，属性通过绑定跟随信号。
- 每个打开的文档持有独立的 `editor.Buffer` / `editor.State`；切换标签只重挂编辑器视图，不丢失撤销历史、滚动位置或选区。
- 编码、主题、语言、样式和打包逻辑拆分为 `internal` 包，应用层保留薄封装；编码/行尾/保存逻辑与 UI 分离，便于直接单元测试。
- 耗时操作（文件对话框、查找/替换文件夹）在有窗口时走 goroutine，再通过 `Window.Update` 回到主线程；无窗口测试中同步执行，保证确定性。

## 测试与质量

```powershell
go test ./...          # 204 个测试，全部通过
go vet ./...
```

测试覆盖包括：

- 主题家族/变体迁移、Theme Gallery、对比度 WCAG AA 校验；
- 功能区布局、三档大小、折叠/展开、命令面板与快捷键；
- Settings 去重与数值步进、Ctrl+滚轮缩放；
- 文档编辑/保存/重载/编码往返、Find/Replace、正则捕获、片段、自定义命令；
- 会话关闭询问 Save/Don't Save/Cancel、关闭应用备份与恢复、逐标签撤销历史；
- 144 种语言检测、关键字/字面量/多行状态与 BowPad 语言移植一致性；
- 打印分页、GDI/纯 Go 预览、PostScript、语法样式与 token 背景；
- 大文件内存优化、关闭后延迟 GC 与内存归还、任意文件可打开、系统内存硬限制、超大文件只读预览；
- Windows 11 MSIX/COM 清单与资源校验、光标/标签栏/文件树等原生 UI Tester 交互。

## 已知差异与限制

- **不包含 BowPad 插件系统**（JScript/VBScript 插件、在线插件列表等）。
- Windows 是主要验证平台；Linux/macOS 支持交叉编译与纯 Go 打印/预览回退，但实机完整交互验证有限。
- Windows 11 签名 MSIX 稀疏包首次注册需要管理员在 UAC 中确认；ARM64 目标已交叉编译和校验 PE/资源，未在 ARM64 实机完整运行验证。
- 中文/日文/韩文系统拼写检查需要安装对应的 Windows 拼写语言包。
- 部分语言使用 MyGo 词法或本项目移植/近似规则，未逐一复刻全部 Scintilla lexer 的每一个字面量样式。
- 当文件大小超过系统物理内存时会直接拒绝打开；文件小于系统内存但整份加载超出当前可用内存预算时，会以 16 MiB 只读预览打开。
- 主题数量超出 BowPad 原始的亮/暗两套，加入了 VS Code、Eclipse、IntelliJ IDEA、Solarized 家族与 Theme Gallery。

## 致谢

- **BowPad** —— 特别感谢 BowPad 项目及其作者。MyGoPad 的界面愿景、功能区工作流、编辑习惯、语言高亮、打印规则和许多细节都源于 BowPad。本项目是用 Go 与 MyGo 对它的重写和致敬：<https://github.com/rkothe/BowPad>
- **MyGo** —— 感谢 MyGo 提供的原生 UI、编辑器 Buffer/高亮、窗口、打印与图形基础设施：<https://github.com/egoist/mygo>
- 以及 Go 社区和 `golang.org/x/text`、`golang.org/x/image` 等依赖的作者。

---

<p align="center">MyGoPad · 用 Go 重写 BowPad 的体验</p>
