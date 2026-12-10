// Package settings holds the Settings window's pages as data: the rail,
// the rows and the words search matches. The app renders it and applies
// the preferences; this package has no dependency on the window.
package settings

type Kind uint8

const (
	Toggle Kind = iota
	Choice
	Slider
	Text
	Font
	Info
	Custom
)

const (
	General = iota
	Appearance
	Editor
	Terminal
	Keyboard
	Hosts
	Advanced
	About
)

type Category struct {
	Title  string
	Detail string
	Glyph  string
	Words  string
}

// Categories is the rail, in order. Words keep the English names too, so
// typing either language finds the page.
var Categories = []Category{
	{"常规", "启动、项目和 Git 工作区", "settings", "常规 启动 恢复 标签页 项目 服务器 git 工作区 startup restore tabs project server git working tree refresh"},
	{"外观", "Mojian 的样子", "palette", "外观 主题 浅色 深色 配色 模式 theme light dark appearance look colors mode auto palette"},
	{"编辑器", "打字、写作和 Markdown", "pencil", "编辑器 代码 字体 行高 制表符 折行 markdown 当前行 缩进 括号 滚动 editor code font line height tab wrap markdown active line indent brackets scroll"},
	{"终端", "字体、输入、通知和 shell", "square-terminal", "终端 shell 字体 光标 闪烁 回滚 剪贴板 option alt 通知 响铃 退出 terminal shell font cursor blink scrollback clipboard option alt notifications bell exit"},
	{"快捷键", "这个应用用到的按键", "command", "快捷键 按键 热键 绑定 keyboard shortcut keys hotkeys keybindings commands"},
	{"主机", "SSH 服务器和远程项目", "server", "主机 服务器 ssh 远程 项目 地址 host server ssh remote project address"},
	{"高级", "shell 命令、数据、设置文件和重置", "sliders-horizontal", "高级 shell 命令 zsh bash 别名 安装 数据 设置文件 重置 路径 服务器 会话 advanced shell command zsh bash alias install data settings file reset paths server session socket"},
	{"关于", "版本、更新和系统", "info", "关于 mojian 版本 更新 发布 安装 重启 系统 字体 项目 about mojian version updates release install restart system fonts project"},
}

// Row is one setting, info line or action. Pref names an exported field
// of the app's prefs struct; the app reads and writes it.
type Row struct {
	ID      string
	Cat     int
	Section string
	Title   string
	Detail  string
	Words   string
	Kind    Kind
	Pref    string
	Invert  bool
	Min     float64
	Max     float64
	Format  string
	Options []string
	Values  []int
	// FontWhich is 0 for the editor face, 1 for the terminal face.
	FontWhich int
	// Placeholder is the empty text of a Text row.
	Placeholder string
}

// Rows are the pages' contents, in display order. Keyboard, Hosts,
// Advanced and About paint custom controls; their rows still feed search
// and their section headers.
var Rows = []Row{
	// General
	{ID: "restore-tabs", Cat: General, Section: "会话", Title: "启动时恢复标签页",
		Detail: "把上次项目里的标签页和窗格带回来。", Words: "启动 恢复 布局 标签页 窗格 startup restore layout tabs panes launch",
		Kind: Toggle, Pref: "NoRestoreLayout", Invert: true},
	{ID: "current-project", Cat: General, Section: "项目", Title: "当前项目",
		Words: "项目 文件夹 路径 当前 project folder path current", Kind: Info},
	{ID: "server", Cat: General, Section: "项目", Title: "服务器",
		Words: "服务器 ssh 本地 远程 主机 server ssh local remote host", Kind: Info},
	{ID: "git-refresh", Cat: General, Section: "工作区", Title: "窗口回到前台时刷新",
		Detail: "应用重新获得焦点时再读一次工作区。", Words: "git 刷新 焦点 自动 工作区 git refresh focus auto worktree",
		Kind: Toggle, Pref: "NoGitAutoRefresh", Invert: true},

	// Appearance (the page paints the mode row and the theme grid; these
	// rows feed search)
	{ID: "appearance", Cat: Appearance, Section: "主题", Title: "模式",
		Detail: "跟随系统、浅色或深色。",
		Words:  "外观 模式 系统 浅色 深色 自动 跟随 appearance mode system light dark auto follow", Kind: Choice, Pref: "Appearance",
		Options: []string{"跟随系统", "浅色", "深色"}},
	{ID: "appearance-theme", Cat: Appearance, Section: "主题", Title: "主题",
		Detail: "窗口的配色。", Words: "主题 配色 调色板 theme color colors colour palette " +
			"petal mist meadow dusk tide apricot aurora dune paper plain",
		Kind: Text, Pref: "Theme"},

	// Editor
	{ID: "editor-font", Cat: Editor, Section: "字体", Title: "编辑器字体",
		Detail: "源码和文章用的字族。", Words: "字体 字族 编辑器 等宽 font family editor typeface monospace",
		Kind: Font, Pref: "EditorFontFamily", FontWhich: 0},
	{ID: "editor-font-size", Cat: Editor, Section: "字体", Title: "字号",
		Detail: "以磅计，9 到 28。", Words: "字号 字体 大小 编辑器 调大 调小 font size editor text bigger smaller",
		Kind: Slider, Pref: "EditorFontSize", Min: 9, Max: 28, Format: "%.1f"},
	{ID: "editor-line-height", Cat: Editor, Section: "字体", Title: "行高",
		Detail: "每行占的空间，按字号的倍数算。", Words: "行高 行距 间距 编辑器 line height leading spacing editor",
		Kind: Slider, Pref: "EditorLineHeight", Min: 1.1, Max: 2.2, Format: "%.2f"},
	{ID: "editor-tab-size", Cat: Editor, Section: "字体", Title: "制表符宽度",
		Detail: "一个制表符占几列。", Words: "制表符 宽度 缩进 列 空格 tab size indent columns spaces", Kind: Choice, Pref: "EditorTabSize",
		Options: []string{"2", "4", "8"}, Values: []int{2, 4, 8}},
	{ID: "line-numbers", Cat: Editor, Section: "写作", Title: "行号",
		Detail: "代码文件显示行号；Markdown 保持干净。", Words: "行号 边栏 代码 markdown line numbers gutter code markdown",
		Kind: Toggle, Pref: "HideLineNumbers", Invert: true},
	{ID: "soft-wrap", Cat: Editor, Section: "写作", Title: "代码自动折行",
		Detail: "长代码行按窗格宽度折行。", Words: "折行 长行 代码 宽度 soft wrap long lines code width",
		Kind: Toggle, Pref: "EditorSoftWrap"},
	{ID: "active-line", Cat: Editor, Section: "写作", Title: "高亮当前行",
		Detail: "在光标所在行铺一层很淡的底色。", Words: "当前行 光标 高亮 底色 active line caret highlight tint",
		Kind: Toggle, Pref: "NoActiveLine", Invert: true},
	{ID: "indent-guides", Cat: Editor, Section: "写作", Title: "缩进参考线",
		Detail: "用竖线画出每一层缩进。", Words: "缩进 参考线 层级 竖线 indent guides levels lines",
		Kind: Toggle, Pref: "NoIndentGuides", Invert: true},
	{ID: "auto-close", Cat: Editor, Section: "写作", Title: "自动闭合括号",
		Detail: "打字时自动补上引号和括号。", Words: "括号 引号 自动 闭合 打字 brackets quotes auto close typing",
		Kind: Toggle, Pref: "NoAutoClose", Invert: true},
	{ID: "scroll-past-end", Cat: Editor, Section: "写作", Title: "滚过最后一行",
		Detail: "文件结尾下面留一点空白。", Words: "滚动 结尾 空白 底部 行 scroll past end air bottom line",
		Kind: Toggle, Pref: "NoScrollPastEnd", Invert: true},
	{ID: "scroll-margin", Cat: Editor, Section: "写作", Title: "光标周围保留行数",
		Detail: "光标移动时与窗格边缘保持的距离。", Words: "滚动 边距 光标 边缘 行 scroll margin scrolloff caret edge lines",
		Kind: Choice, Pref: "EditorScrollMargin",
		Options: []string{"无", "1 行", "3 行", "5 行", "8 行"},
		Values:  []int{-1, 1, 3, 5, 8}},
	{ID: "editor-whitespace", Cat: Editor, Section: "写作", Title: "显示空白字符",
		Detail: "把空格和制表符画成淡淡的点和箭头。", Words: "空白 空格 制表符 点 不可见字符 whitespace spaces tabs dots invisible characters render",
		Kind: Choice, Pref: "EditorWhitespace",
		Options: []string{"选区", "无", "边界", "行尾", "全部"}},
	{ID: "editor-wrap-guides", Cat: Editor, Section: "写作", Title: "列标尺",
		Detail: "用英文逗号分隔的参考列，例如 80, 100。", Words: "标尺 列 80 100 行宽 边距 wrap guides rulers columns 80 100 line length margin",
		Kind: Text, Pref: "EditorWrapGuides", Placeholder: "80, 100"},
	{ID: "editor-git-blame", Cat: Editor, Section: "写作", Title: "行内 Git 追溯",
		Detail: "在当前行末尾显示提交作者和摘要。", Words: "git 追溯 行内 历史 提交 作者 inlay blame history commit author",
		Kind: Toggle, Pref: "EditorGitBlame"},
	{ID: "editor-inlay-hints", Cat: Editor, Section: "写作", Title: "内联提示",
		Detail: "显示语言服务给出的参数名和推断类型。", Words: "内联 提示 语言服务 类型 参数 注解 inlay hints lsp types parameter inline annotations",
		Kind: Toggle, Pref: "NoInlayHints", Invert: true},
	{ID: "editor-vim-mode", Cat: Editor, Section: "写作", Title: "Vim 模式",
		Detail: "普通、插入和可视三种模式的编辑方式；普通模式下会屏蔽输入法。", Words: "vim 模式 普通 插入 可视 按键 相对行号 modal normal insert visual keybindings relative line numbers",
		Kind: Toggle, Pref: "EditorVimMode"},
	{ID: "editor-format-on-save", Cat: Editor, Section: "写作", Title: "保存时格式化",
		Detail: "保存时用文件对应的语言服务格式化有改动的文件。", Words: "格式化 保存 语言服务 自动 gofmt prettier 缩进 format on save lsp auto gofmt prettier indent",
		Kind: Toggle, Pref: "EditorFormatOnSave"},
	{ID: "show-status-bar", Cat: Editor, Section: "写作", Title: "状态栏",
		Detail: "在底部显示一条安静的状态栏：文件窗格显示编辑器信息，终端窗格显示系统状态。", Words: "状态栏 底部 光标 行列 诊断 语言服务 vim status bar footer cursor line column diagnostics lsp vim",
		Kind: Toggle, Pref: "ShowStatusBar"},

	// Terminal
	{ID: "terminal-font", Cat: Terminal, Section: "字体", Title: "终端字体",
		Detail: "新开的 shell 用的字族。", Words: "字体 字族 终端 shell 等宽 font family terminal shell typeface monospace",
		Kind: Font, Pref: "TerminalFontFamily", FontWhich: 1},
	{ID: "terminal-font-size", Cat: Terminal, Section: "字体", Title: "字号",
		Detail: "以磅计，9 到 28。", Words: "字号 字体 终端 font size terminal text",
		Kind: Slider, Pref: "TerminalFontSize", Min: 9, Max: 28, Format: "%.1f"},
	{ID: "terminal-line-height", Cat: Terminal, Section: "字体", Title: "行高",
		Detail: "终端每一行占的高度。", Words: "行高 终端 行 间距 line height terminal rows spacing",
		Kind: Slider, Pref: "TerminalLineHeight", Min: 0.8, Max: 2, Format: "%.2f"},
	{ID: "cursor-shape", Cat: Terminal, Section: "光标", Title: "光标形状",
		Words: "光标 形状 方块 竖线 下划线 caret cursor shape block bar underline", Kind: Choice, Pref: "TerminalCursor",
		Options: []string{"方块", "竖线", "下划线"}},
	{ID: "cursor-blink", Cat: Terminal, Section: "光标", Title: "光标闪烁",
		Detail: "程序允许时让终端光标闪烁。", Words: "光标 闪烁 cursor blink caret",
		Kind: Toggle, Pref: "NoCursorBlink", Invert: true},
	{ID: "option-alt", Cat: Terminal, Section: "输入", Title: "Option 键当 Alt 用",
		Detail: "把 Option 作为 Meta 发给程序，而不是打出重音字母。", Words: "option alt meta 键盘 macos keyboard",
		Kind: Toggle, Pref: "TerminalOptionAsAlt"},
	{ID: "copy-select", Cat: Terminal, Section: "输入", Title: "选中即复制",
		Detail: "选区结束时直接复制到剪贴板。", Words: "复制 选中 剪贴板 选区 copy select clipboard selection",
		Kind: Toggle, Pref: "TerminalCopySelect"},
	{ID: "history-size", Cat: Terminal, Section: "回滚", Title: "历史容量",
		Detail: "屏幕上方向保留多少兆字节。", Words: "回滚 历史 容量 内存 兆 scrollback history size memory megabytes mb",
		Kind: Slider, Pref: "TerminalScrollback", Min: 1, Max: 100, Format: "%.0f MB"},
	{ID: "notify-bell", Cat: Terminal, Section: "通知", Title: "响铃时通知",
		Detail: "后台终端响铃时发一条通知。", Words: "响铃 通知 提醒 声音 终端 bell notify attention sound terminal",
		Kind: Toggle, Pref: "NotifyBell"},
	{ID: "notify-exit", Cat: Terminal, Section: "通知", Title: "终端退出时通知",
		Detail: "后台终端结束时发一条通知。", Words: "退出 通知 结束 完成 终端 exit notify finish done terminal",
		Kind: Toggle, Pref: "NotifyExit"},
	{ID: "shell-path", Cat: Terminal, Section: "SHELL", Title: "Shell",
		Detail: "新的本地终端运行的程序；留空则用 $SHELL。", Words: "shell 登录 程序 zsh bash fish 环境 login program environment",
		Kind: Text, Pref: "ShellPath", Placeholder: "$SHELL"},
	{ID: "status-bar-cpu", Cat: Terminal, Section: "状态栏", Title: "CPU 占用",
		Detail: "在聚焦的终端窗格上显示 CPU 使用率（本机或远程 Linux 主机）。", Words: "cpu 处理器 占用 负载 状态栏 终端 processor usage load telemetry status bar terminal",
		Kind: Toggle, Pref: "StatusBarCPU"},
	{ID: "status-bar-memory", Cat: Terminal, Section: "状态栏", Title: "内存占用",
		Detail: "在聚焦的终端窗格上显示物理内存使用量（本机或远程 Linux 主机）。", Words: "内存 占用 状态栏 终端 memory ram usage telemetry status bar terminal",
		Kind: Toggle, Pref: "StatusBarMemory"},
	{ID: "status-bar-gpu", Cat: Terminal, Section: "状态栏", Title: "GPU 占用",
		Detail: "支持时在聚焦的终端窗格上显示 GPU 使用率。", Words: "gpu 显卡 显存 占用 状态栏 终端 graphics vram usage metal iokit drm nvidia pdh telemetry",
		Kind: Toggle, Pref: "StatusBarGPU"},
	{ID: "status-bar-interval", Cat: Terminal, Section: "状态栏", Title: "刷新间隔",
		Detail: "终端状态栏指标多久采样一次。", Words: "刷新 间隔 轮询 秒 cpu gpu 内存 interval polling rate seconds",
		Kind: Choice, Pref: "StatusBarInterval", Options: []string{"2 秒", "5 秒", "10 秒"}, Values: []int{2, 5, 10}},

	// Keyboard (custom controls; rows feed search)
	{ID: "show-tab", Cat: Keyboard, Section: "标签页切换", Title: "显示标签页",
		Detail: "按位置跳到某个标签页。", Words: "标签页 编号 位置 快捷键 tab number position shortcut", Kind: Custom},

	// Hosts (custom controls; rows feed search)
	{ID: "setup-server", Cat: Hosts, Section: "服务器", Title: "配置服务器",
		Words: "服务器 配置 安装 上传 启动 停止 重启 常驻 server setup install upload binaries start stop restart persistent", Kind: Custom},

	// Advanced (custom controls; rows feed search)
	{ID: "shell-command", Cat: Advanced, Section: "命令行", Title: "Shell 命令",
		Detail: "让 mojian 能在 zsh 或 bash 里直接运行。", Words: "shell 命令 命令行 终端 别名 zsh bash cli 路径 安装 launcher",
		Kind: Custom, Pref: "ShellCommand"},
	{ID: "settings-file", Cat: Advanced, Section: "设置文件", Title: "设置文件",
		Words: "设置 文件 json 路径 settings file json path", Kind: Custom},
	{ID: "reveal-settings", Cat: Advanced, Section: "设置文件", Title: "在文件管理器中显示",
		Words: "显示 打开 位置 设置 文件 reveal show finder settings file", Kind: Custom},
	{ID: "open-settings", Cat: Advanced, Section: "设置文件", Title: "打开",
		Words: "打开 设置 文件 json 编辑器 open settings file editor", Kind: Custom},
	{ID: "reset-settings", Cat: Advanced, Section: "重置", Title: "重置所有设置",
		Words: "重置 默认 恢复 设置 偏好 reset defaults restore preferences", Kind: Custom},

	// About (custom controls; rows feed search)
	{ID: "notify-update", Cat: About, Section: "软件更新", Title: "有更新时通知我",
		Detail: "启动时检查 GitHub，有更新的版本就通知你。", Words: "更新 通知 启动 后台 检查 发布 updates notify notification launch background check release",
		Kind: Custom, Pref: "NoUpdateNotifications", Invert: true},
	{ID: "software-update", Cat: About, Section: "软件更新", Title: "软件更新",
		Detail: "从 GitHub 检查新的签名版本。", Words: "更新 检查 发布 下载 github updates check release download", Kind: Custom},
	{ID: "install-update", Cat: About, Section: "软件更新", Title: "安装",
		Detail: "下载并安装它找到的版本。", Words: "更新 安装 下载 updates install download", Kind: Custom},
	{ID: "restart-update", Cat: About, Section: "软件更新", Title: "重启",
		Detail: "重启并进入已安装的更新。", Words: "更新 重启 安装 应用 updates restart install apply", Kind: Custom},
	{ID: "about-system", Cat: About, Section: "系统", Title: "系统",
		Words: "关于 系统 操作系统 架构 about system os architecture", Kind: Custom},
	{ID: "about-project", Cat: About, Section: "系统", Title: "项目",
		Words: "关于 项目 文件夹 路径 about project folder path", Kind: Custom},
	{ID: "about-fonts", Cat: About, Section: "系统", Title: "字体",
		Words: "关于 字体 已安装 字族 about fonts installed families", Kind: Custom},
	{ID: "about-github", Cat: About, Section: "链接", Title: "GitHub",
		Detail: "源码、发布和问题反馈。", Words: "关于 github 源码 仓库 问题 反馈 链接 about source code repository issues link", Kind: Custom},
}
