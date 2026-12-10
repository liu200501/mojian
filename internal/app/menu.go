package app

import (
	"github.com/egoist/mygo"
	"mojian/internal/app/commands"
)

func (a *app) updateTitle() {
	if a.win == nil {
		return
	}
	title := "Mojian"
	switch {
	case a.git.Open:
		title = a.git.Title()
	case a.tab() != nil:
		name, _ := a.tab().label()
		title = name
	}
	if title != a.title {
		a.title = title
		a.win.SetTitle(title)
	}
}

// revealVault shows the vault in the file manager.
func (a *app) revealVault() {
	if a.harness || a.store == nil || a.store.IsMemory() || a.store.IsRemote() {
		return
	}
	if err := mygo.Shell.OpenPath(a.store.Dir); err != nil {
		a.fail(err)
	}
}

// menu builds the application menu. Its accelerators are the app's
// shortcuts on every platform.
func (a *app) menu() *mygo.Menu {
	item := func(c *commands.Command) *mygo.MenuItem {
		return &mygo.MenuItem{
			Label:       c.Title,
			Accelerator: a.menuAccel(a.commandAccel(c)),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.run(c)
			},
		}
	}
	appearance := func(label string, v int) *mygo.MenuItem {
		it := &mygo.MenuItem{
			Label:   label,
			Type:    mygo.MenuItemRadio,
			Checked: a.Appearance == v,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.setAppearance(v)
			},
		}
		a.appearanceItems[v] = it
		return it
	}
	tabItems := []*mygo.MenuItem{item(cmdNextTab), item(cmdPrevTab), mygo.Separator()}
	for i := 1; i <= 9; i++ {
		i := i
		tabItems = append(tabItems, &mygo.MenuItem{
			Label:       "显示标签页 " + string(rune('0'+i)),
			Accelerator: a.menuAccel(showTabAccel(i)),
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.showTab(i)
			},
		})
	}
	fileItems := []*mygo.MenuItem{
		item(cmdOpenProject),
		item(cmdNotes),
		mygo.Separator(),
		item(cmdNewNote),
		item(cmdNewFolder),
		item(cmdNewTab),
		item(cmdReopenClosed),
		item(cmdSave),
		mygo.Separator(),
		item(cmdRenameNode),
		item(cmdTrashNode),
		mygo.Separator(),
		item(cmdCloseTab),
	}
	if remoteSupported() {
		fileItems = append(fileItems, mygo.Separator(), item(cmdSSH))
	}
	fileItems = append(fileItems, mygo.Separator(), &mygo.MenuItem{Label: "在文件管理器中显示项目", Click: func(*mygo.MenuItem, *mygo.Window) {
		a.revealVault()
	}})
	viewItems := []*mygo.MenuItem{item(cmdTree)}
	if terminalsSupported() {
		viewItems = append(viewItems, item(cmdTerminal), item(cmdSendToTerminal), item(cmdFindInTerminal), item(cmdAttachSession))
	}
	viewItems = append(viewItems, item(cmdShowProblems), item(cmdLSPStatus), item(cmdJumpAttention), item(cmdGit), item(cmdBranch), item(cmdPalette), mygo.Separator(), item(cmdSettings),
		&mygo.MenuItem{Label: "外观", Submenu: []*mygo.MenuItem{
			appearance("跟随系统", 0),
			appearance("浅色", 1),
			appearance("深色", 2),
		}},
		mygo.Separator(),
		&mygo.MenuItem{Role: mygo.RoleToggleFullScreen},
	)
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "文件", Submenu: fileItems},
		{Label: "编辑", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo},
			{Role: mygo.RoleRedo},
			mygo.Separator(),
			{Role: mygo.RoleCut},
			{Role: mygo.RoleCopy},
			{Role: mygo.RolePaste},
			{Role: mygo.RoleSelectAll},
			mygo.Separator(),
			item(cmdSearch),
			item(cmdSymbols),
			item(cmdWorkspaceSymbols),
			item(cmdFindReferences),
			item(cmdGotoImplementation),
			item(cmdGotoTypeDefinition),
			item(cmdRenameSymbol),
			item(cmdCodeActions),
			item(cmdSignatureHelp),
			item(cmdToggleInlayHints),
			item(cmdFormatDocument),
			{Label: "选区", Submenu: []*mygo.MenuItem{
				item(cmdSelectNextMatch),
				item(cmdSelectAllMatches),
				mygo.Separator(),
				item(cmdAddCursorAbove),
				item(cmdAddCursorBelow),
				item(cmdSplitSelectionLines),
				mygo.Separator(),
				item(cmdExpandSelection),
				item(cmdShrinkSelection),
			}},
			{Label: "折叠", Submenu: []*mygo.MenuItem{
				item(cmdFold),
				item(cmdUnfold),
				item(cmdToggleFold),
				mygo.Separator(),
				item(cmdFoldAll),
				item(cmdUnfoldAll),
				item(cmdFoldImports),
			}},
			item(cmdMarkdownPreviewSide),
			mygo.Separator(),
			item(cmdNavBack),
			item(cmdNavForward),
			item(cmdNextDiagnostic),
			item(cmdPrevDiagnostic),
			mygo.Separator(),
			item(cmdNextHunk),
			item(cmdPrevHunk),
			item(cmdRevertHunk),
		}},
		{Label: "视图", Submenu: viewItems},
		{Label: "标签页", Submenu: append(tabItems,
			mygo.Separator(),
			item(cmdRenameTab),
		)},
		{Label: "窗格", Submenu: []*mygo.MenuItem{
			item(cmdFocusLeft),
			item(cmdFocusRight),
			item(cmdFocusUp),
			item(cmdFocusDown),
			mygo.Separator(),
			item(cmdSplitLeft),
			item(cmdSplitRight),
			item(cmdSplitUp),
			item(cmdSplitDown),
			mygo.Separator(),
			{Label: "移动窗格", Submenu: []*mygo.MenuItem{
				item(cmdMoveLeft),
				item(cmdMoveRight),
				item(cmdMoveUp),
				item(cmdMoveDown),
			}},
			mygo.Separator(),
			item(cmdZoom),
			mygo.Separator(),
			item(cmdClosePane),
		}},
		{Role: mygo.RoleWindowMenu},
	})
}

// run runs a command from a menu or the palette.
func (a *app) run(c *commands.Command) {
	if c == nil {
		return
	}
	if c == cmdClosePane && a.settingsWin != nil && a.settingsWin.IsFocused() {
		a.settingsWin.Close()
		return
	}
	a.commandRegistry().Run(c.ID)
	a.updateTitle()
	a.invalidate()
}
