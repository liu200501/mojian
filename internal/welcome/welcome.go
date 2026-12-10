// Package welcome holds the notes a new project and the browser start
// with, in the platform's own key spelling.
package welcome

import (
	"os"
	"path/filepath"
	"strings"

	"mojian/internal/platform"
)

const text = `# 欢迎使用 Mojian

Mojian 是一个安静的纯文本编辑器，界面由 [MyGo](https://mygo.egoist.dev) 的原生 UI 绘制。

## 从这里开始

- **⌘O** 打开一个项目文件夹，左上角的名称可以在项目之间切换。
- **⌘B** 显示文件树。
- **⌘N** 新建文件；**⇧⌘N** 新建文件夹。
- **Pane › Split Right** 把编辑器向右拆分，可以同时在两处工作。
- **⌘P** 打开项目里的任意文件。
- **⌃ + 反引号** 在右侧打开终端，目录就是你当前所在的文件夹。
- **⇧⌘P** 打开命令面板。

Mojian 编辑文本和代码，支持 Python、JavaScript、TypeScript、Go、Rust、Swift、
Markdown 等语言的语法高亮。资源管理器能像代码编辑器那样复制、剪切、粘贴和重命名，
文件仍是普通文件，躺在 ` + "`~/Documents/Mojian`" + ` 或项目所在的任何地方。
`

// Note is the welcome note for a new project.
var Note = platformNote()

func platformNote() string {
	note := text
	if !platform.TerminalsSupported() {
		note = strings.Replace(note, "- **⌃ + 反引号** 在右侧打开终端，目录就是你当前所在的文件夹。\n", "", 1)
	}
	return platform.NativeKeys(note)
}

// Sample is the reading note the browser's sample project opens with.
const Sample = `# 阅读笔记

## 今天

- [x] 画出外壳
- [ ] 接上编辑器
- [ ] 拖动分隔条

标签页不在眼前时，窗格仍会记住这条笔记的光标和滚动位置。

## 安静的一角

> 纸上的墨，不要噪音。
`

// Fixture is one file of the sample project the harness and the app's
// tests open.
type Fixture struct {
	Name string
	Body string
}

// Files is the sample project: prose, code and the welcome note last, so
// a fresh project opens on it.
func Files() []Fixture {
	return []Fixture{
		{"Reading notes.md", Sample},
		{"Ideas/Quiet mornings.md", "# 安静的早晨\n\n咖啡、空白页，没有通知。\n"},
		{"scripts/tasks.py", "#!/usr/bin/env python3\n\nTASKS = [\"write\", \"read\"]\n\n\ndef open_tasks():\n    return TASKS\n"},
		{"scripts/app.js", "const tasks = [];\n\nfunction openTasks() {\n  return tasks;\n}\n"},
		{"Welcome.md", Note},
	}
}

// WriteFiles creates the sample project under dir.
func WriteFiles(dir string) error {
	for _, f := range Files() {
		path := filepath.Join(dir, f.Name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(f.Body), 0o644); err != nil {
			return err
		}
	}
	return nil
}
