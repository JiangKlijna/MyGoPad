<p align="center">
  <img src="internal/branding/assets/logo.svg" width="112" alt="MyGoPad logo">
</p>

<h1 align="center">MyGoPad</h1>

<p align="center">
  用 Go 和 MyGo 原生 UI 重写的 BowPad 风格文本编辑器<br>
  纯 Go、GPU 绘制、无 WebView / HTML，单个可执行文件即可运行
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="https://github.com/JiangKlijna/MyGoPad">GitHub</a>
</p>

---

MyGoPad 是一个面向 Windows、Linux 和 macOS 的原生文本编辑器。整个界面——功能区、对话框、文件树、命令面板、状态栏和编辑器——都由
[MyGo](https://github.com/egoist/mygo) 的原生 UI 绘制，不使用 Electron、WebView 或 HTML，以单个可执行文件运行。

## 致敬 BowPad

MyGoPad 是对 Stefan Küng 的 [BowPad](https://github.com/stefankueng/BowPad) 的独立重写与致敬。
**特别感谢 BowPad 项目及其作者**：BowPad 的功能区工作流、编辑习惯、语言高亮、打印规则和对细节的追求是 MyGoPad 的直接灵感来源；没有 BowPad，就没有这个项目。

MyGoPad 不是 BowPad 官方项目，也不是对 BowPad C++ 源码的移植。它参考 BowPad 的插件思路实现了自己的插件系统，与 BowPad 的 JScript/VBScript `.bpj`/`.bpv` 插件不兼容。

## 亮点

- **BowPad 风格原生功能区** — **Main** 与 **Tool** 两个标签、可折叠功能区、Small / Default / Large 三档大小、彩色图标与实时选中状态。
- **5 个主题家族，各带 Light / Dark 变体** — BowPad、VS Code、Eclipse、IntelliJ IDEA、Solarized，另有可视化 **Theme Gallery** 和 Follow System 外观。
- **144 种语法语言** — 包含 BowPad 风格的 Nginx、Log、Diff、Markdown、Makefile、SQL、AutoHotkey、CSV、Erlang、Tcl、JSON 等专用高亮；普通 `.txt` 文件也使用 Log 高亮。
- **完整编辑体验** — Alt+点击多光标、Alt+拖动列选择、Ctrl+点击在浏览器打开 URL、查找/替换、Find in Files、符号跳转、代码片段、自动补全、括号匹配、折叠、书签、Custom Marks、Style Configurator。
- **VS Code 风格文件图标** — 文件树和每个标签都显示彩色、按语言区分的文件图标；编辑器右键菜单保持精简，文件相关操作放在标签页和文件树的右键菜单中。
- **JavaScript 插件** — Tool 功能区末尾的插件按钮可使用预设图标、VS Code 风格文件图标或自己写的 SVG，并可自定义颜色和快捷键；脚本可以编辑选区或整篇文档、执行命令行、访问 HTTP(S)。内置可视化图标选择器的 Plugin Manager，默认提供 **Format JSON**、**Date**、**Public IP** 三个插件。
- **单例编辑** — 再次启动 MyGoPad（或从资源管理器 / 命令行打开文件）会把已有窗口带到前台，并把新文件作为新标签打开，保留当前所有标签，而不是另开一个只有一个文件的新窗口。
- **谨慎的会话与关闭策略** — 软件内关闭脏标签询问 Save / Don't Save / Cancel；关闭应用不打断操作，静默备份未保存内容并在下次启动恢复。
- **大文件保护** — 不按“看起来像二进制”拒绝文件，只有大于系统物理内存才拒绝；可用内存不足时打开 16 MiB 只读预览，关闭大标签、隐藏/最小化/失去焦点后都会把未使用内存归还操作系统。
- **原生打印与 Windows 集成** — 原生打印、打印预览、Page Setup、Windows 11 与经典资源管理器右键菜单，以及软件内的 **Register / Unregister** 注册流程（可选择默认文件关联）和多平台打包。

## 功能一览

### 界面与主题

- 顶部有两个功能区标签：**Main**（文件与编辑命令）与 **Tool**（Show、Zoom、Print、Appearance、Ribbon、Tools、Plugins）。再次点击当前标签可折叠/展开功能区内容。
- **Tool → Ribbon** 提供 **Small / Default / Large** 三档大小；命令面板同样提供 `Ribbon Size: Small / Default / Large`。
- **Tool → Tools** 包含 Full Screen、Console、Explorer、Spelling、Snippets、Style Colors、Shortcuts、GC、Settings、About 以及 **Plugin Manager**；Windows 下 **Register** 和 **Unregister** 放在 Tools 与 Plugins 之间独立的 **Windows** 分组中，不再挤在 Tools 里。
- **Tool → Appearance** 提供当前主题家族的 **Light / Dark** 切换与 **Themes** 入口。Theme Gallery 顶部提供 Light / Dark / Follow System，下方并排展示 5 个家族的 Light/Dark 预览卡片。
- 标签栏每个标签开头显示 VS Code 风格文件图标，左侧为 Tab List，双击空白处新建未命名标签，右键菜单含 **Open in File Explorer**、**Copy Full Path**、**Copy File Name** 及关闭标签命令，标签可拖动排序。
- 状态栏显示文档摘要、行列/选区、只读、行数/大小、行尾、编码、语言和缩放百分比。

### 编辑器与文件

- 多标签编辑、多光标、选区、撤销/重做，以及行操作（移动、复制、合并、排序、去空行、Trim、Tab↔空格、大小写转换、标题格式）。
- **Alt + 点击** 添加/移除光标；**Alt + 拖动** 无需按 Shift 直接跨行选择矩形列。
- 在编辑器中 **Ctrl + 点击**（macOS 为 Cmd + 点击）http(s)、`www.` 或 `mailto:` 链接会在默认浏览器中打开；链接末尾的句号、逗号等标点会被忽略。
- 编辑器右键菜单已替换为精简菜单——Cut、Copy、Paste、Select All，以及光标位于拼写错误单词上时的拼写建议——不再显示冗长的默认编辑菜单。Copy Full Path、Copy File Name、Reveal in File Explorer 等文件操作放在文件标签和文件树的右键菜单中。
- **Ctrl + 鼠标滚轮**（macOS 为 Cmd + 滚轮）按 10% 步进缩放字体，范围 50%–300%；`Ctrl+=` / `Ctrl+-` / `Ctrl+0` 同样可用。
- 编码：自动检测 BOM / UTF-8 / 无 BOM 的 UTF-16 / UTF-32，并自动识别 GBK、GB18030、Big5、Shift_JIS、EUC-JP、EUC-KR 等旧编码文件，西文文本回退 Windows-1252；**Load as** 与 **Convert to** 支持 UTF-8、UTF-8 BOM、UTF-16 LE/BE、UTF-32 LE/BE、Windows-1252、ISO-8859-1、GB18030、GBK、Big5、Shift_JIS、EUC-JP、EUC-KR。
- 保存时保留原编码、BOM 和逐行换行（CRLF、LF、CR、混合）；空文档也会记住默认行尾。
- 字体族、字号、粗体、斜体；行号、软换行、空白显示、活动行高亮、括号着色、折叠、Minimap、换行缩进。
- Settings 已去重：Theme 和 Light/Dark 在 **Tool → Appearance**；Word Wrap、Line Numbers、Whitespace、Auto Braces、Autocomplete、Load Session 在 **Tool → Show**；Spell Check 开关在 **Tool → Tools → Spelling**。Settings 中提供字体、编辑器、拼写检查选项、文件与会话等设置，数值项使用可见的 `− / 数值 / +` 控件。
- 支持从命令行打开文件或拖放文件到窗口；文件树跟随当前文件所在目录或固定的目录，并使用 VS Code 风格的文件夹/文件图标。
- MyGoPad 以单例运行：软件已经打开时再次双击文件或启动程序，会把文件转发给已有窗口（相对路径按新启动进程的工作目录解析），最小化时恢复窗口并聚焦，当前标签不会被替换。
- 开启 **Load Session**（默认开启）时，关闭软件后再次通过文件启动会先恢复上次的标签，再把新文件**追加**为额外标签——例如关掉两个文件后再打开第三个，会显示全部三个；如果打开的文件已经在会话中，则聚焦已有标签而不重复打开。

### 查找、工具与扩展

- 当前文件查找/替换支持大小写、全词、正则和选区内查找；另有 Find in Files、Find File（子串与 `*`/`?` 通配符）、Search Open Tabs、Replace in Folder / Open Tabs、Regex Capture。
- 使用 **Custom Marks 1–4** 高亮文档中的指定文本。
- **Snippet Manager** 与内置语言代码片段；命令面板（`Ctrl+Shift+P`）可搜索执行全部命令并显示当前快捷键。
- **Style Configurator**：为 10 类 token 设置前景色/背景色以及粗体、斜体、下划线、字体族、字号缩放。
- **Keyboard Shortcuts** 编辑器：录制快捷键覆盖、检测冲突、恢复默认（插件快捷键在 Plugin Manager 中编辑）。
- **剪贴板历史**（Paste History）：监听系统剪贴板、20 条去重、点击粘贴、可清空。
- **拼写检查**：Windows 系统 Spell Checking API（纯文本与代码）、内置英文词典、用户词典与建议菜单；可设置语言、大写词与全词检查。
- **Go to Line** 非模态跳转栏（输入即跳转）、Go to Symbol、Go to Matching Brace、Random File、Open Recent、New Copy、Delete File（回收站）、Show File Properties。

### 插件

- 从 **Tool → Tools → Plugin Manager** 打开插件管理器。Tool 功能区最后的 **Plugins** 组里只有配置好的插件按钮。
- 每个插件有简短名称（按钮标签）、较长的描述（Tooltip）、图标、可选颜色和快捷键。Plugin Manager 使用宽松的左右布局：左侧是插件列表侧栏，右侧是表单字段、颜色色板、大尺寸脚本编辑区和 **可视化图标选择器**，支持三种模式：完整的 2537 个 Lucide 预设图标、完整的 1860 个 VS Code 风格文件/文件夹图标，以及可实时预览的自定义 SVG 代码（直接点击图标，而非纯文字下拉）。
- 预设图标和 VS Code 图标网格都带搜索框，输入时按名称或 ID 实时过滤，并显示匹配数量与无结果提示。
- 只有预设图标会用按钮颜色着色，颜色色板只在预设模式下显示；VS Code 图标和自定义 SVG 使用图标自身颜色。
- 插件是带 `Execute()` 函数的 JavaScript（ES5）脚本。`MyGoPad` 对象让脚本读取和替换选区或整篇文档、在光标处插入文本、读取当前文件与光标信息、执行命令行和访问 HTTP(S)。插件执行的命令在 Windows 上不会闪出控制台窗口。
- 首次启动会生成三个插件，升级时只补充一次，不会恢复用户已删除的插件：
  - **Format JSON** — 美化选中的 JSON 或整篇文档。
  - **Date** — 执行系统日期命令，并按统一的 `YYYY-MM-DD HH:MM:SS` 格式插入结果。
  - **Public IP** — 从 `ifconfig.me` 获取当前公网 IP 并写入文档。
- 旧版本的 Custom Commands 会自动迁移为插件。每个插件都保存在配置目录下自己的文件夹中。

### 会话、备份与关闭

- **软件内部关闭脏标签**时询问 **Save / Don't Save / Cancel**：
  - Save：写回原路径（未命名文档先弹出 Save As）；
  - Don't Save：丢弃修改并关闭标签；
  - Cancel：保持标签打开。
- **关闭应用**不弹确认：未保存内容会静默备份，并在下次启动时恢复为修改状态。若原文件在关闭后被外部更新，优先打开较新的磁盘版本。
- 每个标签的选区、折叠状态、滚动位置和撤销/重做历史都会保存并在下次启动恢复。
- 设置、会话、最近文件、窗口状态、Page Setup 边距、插件、快捷键、片段和用户词典保存在配置目录（Windows 为 `%APPDATA%\mygopad`）。
- 监视外部文件修改：干净文档自动重新加载，有未保存修改时给出提示。

### 大文件与内存

- 不按二进制内容或扩展名拒绝文件：任何文件都可以按文本打开。
- 唯一硬限制是系统物理内存总量：大于它的文件会在读取前被拒绝。
- 文件不超过系统内存但超出当前可用内存的安全加载预算时，MyGoPad 会把前 16 MiB 作为只读预览打开：标签标题带 `(preview)`，状态栏显示 `<预览大小> preview of <原大小>`，禁止覆盖保存，也不能关闭只读。
- 大文档会自动跳过不必要的后台工作，让大日志保持流畅。
- 关闭大标签后会延迟触发垃圾回收并把空闲内存归还操作系统；**Tool → Tools → GC** 可随时执行同样的回收。
- 软件隐藏到后台、最小化或失去焦点时，也会在后台触发一次垃圾回收并把未使用内存归还操作系统。

### 语法高亮

MyGoPad 内置 144 种语法语言：

- BowPad 风格高亮：Nginx、Log（`.txt` 也使用它）、Diff/Patch、Markdown、JSON/JSON Lines、Makefile、SQL（含 SQL*Plus 变体）、AutoHotkey、AsciiDoc、CSV、PO、MPT Log、Rebol、Smalltalk、Erlang、Tcl、Forth、CSound、AviSynth、HEX Intel/S-Record/Tektronix、MetaPost、Modula、ECL、OCaml、Snippets、Errorlist、EscSeq、ASN.1 等。
- 模板与着色器：Handlebars、Twig、Liquid、GLSL、WGSL、HLSL、Razor、JSP、ASP 等。
- 语法色与打印样式沿用 BowPad 的调色板，并支持按语言覆盖颜色和 token 背景规则。

### 打印

- **Print…** 使用 Windows 原生打印对话框；**Print Now** 直接发送到默认打印机；**Print Preview** 按 192 DPI 渲染；**Page Setup…** 调整边距。
- 按 BowPad/Scintilla 规则分页：自动换行、样式边界换行、换行缩进、行号列、选区打印、语法 token 颜色与粗斜体/下划线、字面量背景、自定义样式和 token 背景。
- 非 Windows 平台提供纯 Go 预览和 DSC PostScript 回退。

### Windows 集成

- **Windows 11 现代资源管理器右键菜单**。
- **经典资源管理器右键菜单**回退（"Open with MyGoPad"），不需要管理员权限。
- Windows 下点击 **Tool → Windows → Register** 会打开类似 Bandizip 首次启动的对话框，勾选希望默认用 MyGoPad 打开的文件后缀；列出的后缀默认全部选中，只需取消不想要的后缀（也可以全选/清空）。点击 **Register** 会在后台同时注册资源管理器右键菜单和这些默认文件关联，不会卡住窗口。像 `.md` 这样已经关联到其他编辑器的文件类型也会覆盖：注册时会清除 Windows 为这些后缀保存的 `UserChoice` / `UserChoiceLatest` 记录，使关联改用 MyGoPad。
- Windows 首次启动时会自动弹出一次 Register 对话框，让用户选择默认关联的后缀（只提示一次）。
- **Tool → Windows → Unregister** 会移除资源管理器右键菜单和 MyGoPad 的文件关联；如果某个后缀后来已被用户指定给其他程序，不会改动它。这两个操作也可以从命令面板执行。
- Windows 10/11 首次用某后缀打开文件时，系统仍可能弹出“选择默认应用”确认；此时关联已经注册，也会出现在“默认应用 / 打开方式”中。
- 多平台构建覆盖 Windows（x64、ARM64）、Linux（x64、ARM64）和 macOS（Intel、Apple Silicon）。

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
| `Ctrl` + 鼠标滚轮 | 缩放当前标签字体（50%–300%） |
| `Alt` + 点击 / `Alt` + 拖动 | 添加或移除光标 / 跨行选择矩形列 |
| `Ctrl+Alt+D` | 切换当前主题家族的 Light / Dark |
| `Ctrl+M` | 切换书签 |
| `Ctrl+D` | 删除当前行 |
| `F11` | 全屏 |

## 说明与限制

- 插件使用 MyGoPad 自己的 JavaScript（ES5）插件系统；与 BowPad 的 JScript/VBScript `.bpj`/`.bpv` 脚本、插件菜单和在线插件列表不兼容。
- Windows 是主要验证平台；Linux/macOS 提供纯 Go 打印预览回退，插件 HTTP 请求在 Linux/macOS 上使用系统 `curl`。
- Windows 11 签名的 MSIX 稀疏包首次注册可能需要管理员在 UAC 中确认；ARM64 构建尚未在 ARM64 实机上完整验证。
- 中文/日文/韩文系统拼写检查需要安装对应的 Windows 拼写检查语言包。
- 部分语言使用 MyGo 词法或项目维护的规则，未逐一复刻所有 Scintilla lexer 的每一种字面量样式。

## 致谢

- **MyGoPad** —— 本项目源码仓库：<https://github.com/JiangKlijna/MyGoPad>
- **BowPad** —— 特别感谢 BowPad 项目及其作者 Stefan Küng。MyGoPad 的界面愿景、功能区工作流、编辑习惯、语言高亮、打印规则和许多细节都源于 BowPad。本项目是用 Go 与 MyGo 对它的重写和致敬：<https://github.com/stefankueng/BowPad>
- **MyGo** —— 感谢 MyGo 提供的原生 UI、编辑器 Buffer/高亮、窗口、打印与图形基础设施：<https://github.com/egoist/mygo>
- **Otto** —— 感谢驱动插件系统的小巧纯 Go ES5 JavaScript 引擎：<https://github.com/robertkrimen/otto>
- **Lucide** —— 感谢 ISC 许可的预设图标集（用于插件图标选择器）：<https://github.com/lucide-icons/lucide>
- **vscode-icons** —— 感谢 MIT 许可的 VS Code 风格文件图标（用于文件树、标签页和插件图标选择器）：<https://github.com/vscode-icons/vscode-icons>
- 以及 Go 社区和 `golang.org/x/text`、`golang.org/x/image` 等依赖的作者。

---

<p align="center">MyGoPad · 用 Go 重写 BowPad 的体验</p>
