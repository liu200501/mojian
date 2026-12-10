package settingsui

import (
	"runtime"

	"mojian/internal/theme"

	"github.com/egoist/mygo/ui"
)

// themeLabels name the three appearances, in the value the setting keeps:
// System, Light, Dark.
var themeLabels = []string{"跟随系统", "浅色", "深色"}

// settingsAppearancePage offers the appearance as a compact control, since
// it is a choice of two worlds rather than a look, and the look itself as a
// grid of themes, each drawn the way the window would be.
func (u *UI) settingsAppearancePage(c *ui.Context, k *colors) {
	modeDetail := "跟随系统的浅色或深色外观。"
	if runtime.GOOS == "darwin" {
		modeDetail = "跟随这台 Mac 的浅色或深色外观。"
	}
	switch u.Appearance {
	case 1:
		modeDetail = "始终使用浅色外观。"
	case 2:
		modeDetail = "始终使用深色外观。"
	}
	u.settingsSection(c, k, "", func() {
		u.settingsChoiceRow(c, k, "appearance-mode", "Mode", modeDetail,
			func() int { return u.Appearance }, func(n int) { u.setAppearance(n) }, themeLabels)
	})
	u.settingsSection(c, k, "THEME", func() {
		dark := u.dark(c)
		ui.RadioGroup(c, func() {
			for _, ch := range theme.Choices {
				u.themeTile(c, k, ch, dark, &u.Theme)
			}
		}).Row().Wrap().Padding(10).Gap(6).Label("Theme")
	})
}

// themeTile is one theme of the grid: a radio button whose face is a
// thumbnail of the window it makes, its name under it, and a ring in its
// own accent while it is the one.
func (u *UI) themeTile(c *ui.Context, k *colors, ch theme.Choice, dark bool, chosen *string) ui.Element {
	sel := theme.Resolve(*chosen) == ch.ID
	tk := theme.Window(ch.ID, dark)
	tile := ui.RadioBase(c.Key("theme-"+ch.ID), chosen, ch.ID).Width(132).Padding(6).
		Radius(10).Label(ch.Name + " 主题")
	tile.OnChange(func() {
		u.setTheme(*chosen)
		u.saveSettings()
		u.invalidate()
	})
	if sel {
		tile.Border(2, tk.Accent)
	} else {
		tile.Border(2, ui.Transparent)
	}
	tile.Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Box(c).Height(80).FillWidth().Radius(7).Clip().
				Draw(func(p *ui.Painter, r ui.Rect) {
					theme.PaintPreview(p, r, ch.ID, dark)
				})
			col, weight := k.TextMuted, 500
			if sel {
				col, weight = k.Text, 650
			}
			ui.Text(c, ch.Name).FontSize(c.Theme().Rem(12.5 / 13)).FontWeight(weight).
				TextColor(col).TextAlign(ui.Center).FillWidth()
		})
	})
	return tile
}
