// Package commands is the window's command registry: the static metadata
// menus, shortcuts, the palette and Settings share, plus the per-window
// bindings that run each command.
package commands

import "runtime"

// Command is one action of the menus, shortcuts and palette.
type Command struct {
	ID      string
	Title   string
	Accel   string // the menu accelerator, e.g. CmdOrCtrl+O
	Other   string // the accelerator elsewhere than macOS, when it differs
	Display string // an optional key hint, e.g. the tree's ⌘⌫
	Glyph   string // the palette row's icon
}

// AccelFor is the default accelerator on goos: Accel on macOS, Other
// elsewhere when the platform keys differ, as Ghostty's do.
func (c *Command) AccelFor(goos string) string {
	if goos != "darwin" && c.Other != "" {
		return c.Other
	}
	return c.Accel
}

// Default is the default accelerator on this platform.
func (c *Command) Default() string { return c.AccelFor(runtime.GOOS) }

// Palette is every command the app can run.
//
// The defaults follow Ghostty where Mojian has the same idea: Command
// alone is a window or tab, Command and Option move through panes, and
// Shift adds a split, zooms it, or steps to the next tab. Linux keeps
// Control for the shell, so its tab and split defaults use Control with
// Shift, as Ghostty's do; a pane move has no default on either platform
// because dragging is the gesture. The editor owns several of these keys
// too, so its bindings hand the pane keys back to the window.
//
// The titles are Chinese: the app ships one language and the menu, the
// palette and Settings all read them from here.
var Palette = []*Command{
	// Files and tabs.
	{ID: "open-project", Title: "打开项目…", Accel: "CmdOrCtrl+O", Glyph: "folder-open"},
	{ID: "open-file", Title: "打开文件…", Accel: "CmdOrCtrl+P", Glyph: "file-text"},
	{ID: "new-file", Title: "新建文件…", Accel: "CmdOrCtrl+N", Glyph: "file-plus"},
	{ID: "new-folder", Title: "新建文件夹…", Accel: "CmdOrCtrl+Shift+N", Glyph: "folder-plus"},
	{ID: "save", Title: "全部保存", Accel: "CmdOrCtrl+S", Glyph: "save"},
	{ID: "rename", Title: "重命名…", Accel: "F2", Glyph: "pencil"},
	{ID: "trash", Title: "移到回收站", Display: "⌘⌫", Glyph: "trash-2"},
	{ID: "new-tab", Title: "新建标签页", Accel: "CmdOrCtrl+T", Other: "Ctrl+Shift+T", Glyph: "plus"},
	{ID: "reopen-closed", Title: "恢复关闭的标签页", Accel: "CmdOrCtrl+Shift+T", Other: "Ctrl+Alt+Shift+T", Glyph: "refresh-cw"},
	{ID: "close-tab", Title: "关闭标签页", Accel: "CmdOrCtrl+Alt+W", Other: "Ctrl+Alt+W", Glyph: "x"},
	{ID: "rename-tab", Title: "重命名标签页…", Accel: "CmdOrCtrl+Shift+R", Glyph: "pencil"},
	{ID: "next-tab", Title: "下一个标签页", Accel: "CmdOrCtrl+Shift+]", Other: "Ctrl+Tab", Glyph: "chevron-right"},
	{ID: "prev-tab", Title: "上一个标签页", Accel: "CmdOrCtrl+Shift+[", Other: "Ctrl+Shift+Tab", Glyph: "chevron-left"},

	// Panes. Ghostty binds a split to the right and down; left and up
	// have no defaults, as in Ghostty. Focus is Command+Option and an
	// arrow, and a zoom is Shift added to the platform's Enter.
	{ID: "focus-left", Title: "聚焦左侧窗格", Accel: "CmdOrCtrl+Alt+Left", Glyph: "columns-2"},
	{ID: "focus-right", Title: "聚焦右侧窗格", Accel: "CmdOrCtrl+Alt+Right", Glyph: "columns-2"},
	{ID: "focus-up", Title: "聚焦上方窗格", Accel: "CmdOrCtrl+Alt+Up", Glyph: "rows-2"},
	{ID: "focus-down", Title: "聚焦下方窗格", Accel: "CmdOrCtrl+Alt+Down", Glyph: "rows-2"},
	{ID: "move-pane-left", Title: "窗格左移", Glyph: "columns-2"},
	{ID: "move-pane-right", Title: "窗格右移", Glyph: "columns-2"},
	{ID: "move-pane-up", Title: "窗格上移", Glyph: "rows-2"},
	{ID: "move-pane-down", Title: "窗格下移", Glyph: "rows-2"},
	{ID: "split-left", Title: "向左拆分", Glyph: "columns-2"},
	{ID: "split-right", Title: "向右拆分", Accel: "CmdOrCtrl+D", Other: "Ctrl+Shift+O", Glyph: "columns-2"},
	{ID: "split-up", Title: "向上拆分", Glyph: "rows-2"},
	{ID: "split-down", Title: "向下拆分", Accel: "CmdOrCtrl+Shift+D", Other: "Ctrl+Shift+E", Glyph: "rows-2"},
	{ID: "zoom", Title: "放大窗格", Accel: "CmdOrCtrl+Shift+Enter", Glyph: "maximize-2"},
	{ID: "close-pane", Title: "关闭窗格", Accel: "CmdOrCtrl+W", Other: "Ctrl+Shift+W", Glyph: "x"},

	// Views and tools.
	{ID: "palette", Title: "命令面板…", Accel: "CmdOrCtrl+Shift+P", Glyph: "command"},
	{ID: "find-in-files", Title: "在项目中搜索…", Accel: "CmdOrCtrl+Shift+F", Glyph: "search"},
	{ID: "search-in-pane", Title: "在窗格中搜索", Glyph: "search"},
	{ID: "goto-symbol", Title: "转到符号…", Accel: "CmdOrCtrl+Shift+O", Other: "Ctrl+Alt+O", Glyph: "file-text"},
	{ID: "workspace-symbols", Title: "转到工作区符号…", Accel: "CmdOrCtrl+Alt+O", Other: "Alt+Shift+O", Glyph: "search"},
	{ID: "find-references", Title: "查找引用", Accel: "Shift+F12", Glyph: "search"},
	{ID: "goto-implementation", Title: "转到实现", Accel: "CmdOrCtrl+F12", Glyph: "search"},
	{ID: "goto-type-definition", Title: "转到类型定义", Glyph: "search"},
	{ID: "show-problems", Title: "显示问题…", Accel: "CmdOrCtrl+Shift+M", Glyph: "info"},
	{ID: "next-diagnostic", Title: "下一个问题", Accel: "F8", Glyph: "chevron-down"},
	{ID: "prev-diagnostic", Title: "上一个问题", Accel: "Shift+F8", Glyph: "arrow-up"},
	{ID: "rename-symbol", Title: "重命名符号…", Accel: "Shift+F2", Glyph: "pencil"},
	{ID: "code-actions", Title: "快速修复 / 代码操作…", Accel: "CmdOrCtrl+.", Glyph: "sliders-horizontal"},
	{ID: "signature-help", Title: "参数提示", Accel: "CmdOrCtrl+Shift+Space", Glyph: "info"},
	{ID: "toggle-inlay-hints", Title: "切换内联提示", Glyph: "sliders-horizontal"},
	{ID: "format-document", Title: "格式化文档", Accel: "Alt+Shift+F", Glyph: "file-text"},
	{ID: "fold", Title: "折叠", Accel: "CmdOrCtrl+Alt+[", Glyph: "chevron-down"},
	{ID: "unfold", Title: "展开", Accel: "CmdOrCtrl+Alt+]", Glyph: "chevron-right"},
	{ID: "toggle-fold", Title: "切换折叠", Glyph: "sliders-horizontal"},
	{ID: "fold-all", Title: "全部折叠", Glyph: "chevron-down"},
	{ID: "unfold-all", Title: "全部展开", Glyph: "chevron-right"},
	{ID: "fold-imports", Title: "折叠导入块", Glyph: "file-text"},
	{ID: "select-next-match", Title: "添加下一个匹配", Glyph: "plus"},
	{ID: "select-all-matches", Title: "选中所有匹配", Glyph: "search"},
	{ID: "add-cursor-above", Title: "在上方添加光标", Glyph: "arrow-up"},
	{ID: "add-cursor-below", Title: "在下方添加光标", Glyph: "chevron-down"},
	{ID: "split-selection-lines", Title: "把选区拆成多行", Glyph: "rows-2"},
	{ID: "expand-selection", Title: "扩大选区", Glyph: "maximize-2"},
	{ID: "shrink-selection", Title: "缩小选区", Glyph: "sliders-horizontal"},
	{ID: "markdown-preview-side", Title: "在侧边打开 Markdown 预览", Accel: "CmdOrCtrl+Shift+V", Glyph: "columns-2"},
	{ID: "lsp-status", Title: "语言服务状态与日志…", Glyph: "info"},
	{ID: "restart-lsp", Title: "重启语言服务", Glyph: "refresh-cw"},
	{ID: "nav-back", Title: "后退", Accel: "Ctrl+-", Other: "Alt+Left", Glyph: "chevron-left"},
	{ID: "nav-forward", Title: "前进", Accel: "Ctrl+Shift+-", Other: "Alt+Right", Glyph: "chevron-right"},
	{ID: "next-hunk", Title: "下一个 Git 改动", Accel: "Alt+F5", Glyph: "chevron-down"},
	{ID: "prev-hunk", Title: "上一个 Git 改动", Accel: "Alt+Shift+F5", Glyph: "arrow-up"},
	{ID: "revert-hunk", Title: "还原 Git 改动", Glyph: "refresh-cw"},
	{ID: "toggle-tree", Title: "切换文件树", Accel: "CmdOrCtrl+B", Glyph: "panel-left"},
	{ID: "toggle-terminal", Title: "切换终端", Accel: "Ctrl+`", Glyph: "square-terminal"},
	{ID: "send-to-terminal", Title: "发送引用到终端", Accel: "CmdOrCtrl+Alt+L", Glyph: "square-terminal"},
	{ID: "find-in-terminal", Title: "在终端中查找…", Glyph: "search"},
	{ID: "attach-terminal", Title: "附加终端会话…", Glyph: "square-terminal"},
	{ID: "jump-attention", Title: "跳到需要注意的窗格", Accel: "CmdOrCtrl+J", Glyph: "bell"},
	{ID: "git", Title: "Git 差异", Accel: "Ctrl+Shift+G", Glyph: "git-branch"},
	{ID: "switch-branch", Title: "切换分支…", Accel: "CmdOrCtrl+Shift+B", Glyph: "git-branch"},
	{ID: "settings", Title: "设置…", Accel: "CmdOrCtrl+,", Glyph: "settings"},
	{ID: "ssh", Title: "新建 SSH 终端…", Accel: "CmdOrCtrl+Shift+S", Glyph: "server"},
}

var byID = func() map[string]*Command {
	m := make(map[string]*Command, len(Palette))
	for _, c := range Palette {
		m[c.ID] = c
	}
	return m
}()

// ByID returns the command with id, or nil.
func ByID(id string) *Command { return byID[id] }

// Registry holds the window's run functions for the static palette.
type Registry struct {
	runs map[string]func()
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry { return &Registry{runs: map[string]func(){}} }

// Bind gives id its action.
func (r *Registry) Bind(id string, run func()) {
	if id != "" && run != nil {
		r.runs[id] = run
	}
}

// Run runs the command bound to id.
func (r *Registry) Run(id string) bool {
	run := r.runs[id]
	if run == nil {
		return false
	}
	run()
	return true
}
