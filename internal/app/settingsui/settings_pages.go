package settingsui

import (
	"fmt"
	"runtime"

	"mojian/internal/icons"
	"mojian/internal/prefs"
	"mojian/internal/session"
	"mojian/internal/update"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (u *UI) settingsAdvancedPage(c *ui.Context, k *colors) {
	if shellCommandAvailable(runtime.GOOS) {
		u.settingsSection(c, k, "命令行", func() {
			u.shellCommandRow(c, k)
		})
	}
	u.settingsSection(c, k, "设置文件", func() {
		path, detail := u.settingsPath(), u.settingsPath()
		if detail == "" {
			detail = "还没保存"
		}
		u.settingRowMono(c, k, "设置文件", detail, func() {
			reveal := settingsButton(c, "Reveal", false).Disabled(path == "")
			if reveal.Clicked() {
				u.saveSettings()
				mygo.Shell.ShowItemInFolder(path)
			}
			if settingsButton(c, "Open", false).Disabled(path == "").Clicked() {
				u.openSettingsFile()
			}
		})
	})
	if u.hasAdvancedData() {
		u.settingsSection(c, k, "数据", func() {
			if terminalsSupported() {
				u.settingsInfoRow(c, k, "本地会话", session.SocketPath())
			}
			if u.remotePath() != "" {
				u.settingsInfoRow(c, k, "远程项目", u.serverAlias()+":"+u.remotePath())
			}
			if rc := u.activeRemote(); rc != nil {
				u.settingsInfoRow(c, k, "远程服务器", rc.Host)
			}
		})
	}
	u.settingsSection(c, k, "重置", func() {
		if !u.ResetAsk {
			u.settingRow(c, k, "重置所有设置", "恢复成刚安装时的偏好，项目和服务器都不动。", func() {
				if settingsButton(c, "重置…", false).Clicked() {
					u.ResetAsk = true
					u.invalidate()
				}
			})
			return
		}
		u.settingRow(c, k, "重置所有设置", "这里只恢复偏好，不动项目和服务器。", func() {
			if settingsButton(c, "Cancel", false).Clicked() {
				u.ResetAsk = false
				u.invalidate()
			}
			if settingsButton(c, "Reset", true).Clicked() {
				u.resetPreferences()
			}
		})
	})
}

// hasAdvancedData reports whether any path on the DATA card is worth
// showing: a session socket, a remote project, or a live remote server.
func (u *UI) hasAdvancedData() bool {
	return u.remotePath() != "" || u.activeRemote() != nil || terminalsSupported()
}

func (u *UI) openSettingsFile() {
	if u.settingsPath() == "" {
		return
	}
	u.saveSettings()
	if err := mygo.Shell.OpenPath(u.settingsPath()); err != nil {
		u.fail(err)
	}
}

func (u *UI) resetPreferences() {
	*u.Prefs = prefs.Default()
	u.setAppearance(u.Appearance)
	u.setTheme(u.Theme)
	u.resetShortcuts()
	u.ResetAsk = false
	u.Notice = "偏好已重置。"
	u.saveSettings()
	u.refreshMenu()
	u.invalidate()
}

// ResetPreferences restores the defaults, for the app's reset command.
func (u *UI) ResetPreferences() { u.resetPreferences() }

// installUpdateAction describes the always-present Install row and whether
// its pending release can be installed now.
func installUpdateAction(state UpdateState) (detail string, disabled bool) {
	version := state.PendingVersion
	switch {
	case state.Ready:
		if version == "" {
			return "更新已安装，重启即可生效。", true
		}
		return "Mojian " + version + " 已安装，重启即可生效。", true
	case state.Installing:
		if version == "" {
			return "正在安装待处理的更新…", true
		}
		return "正在安装 Mojian " + version + "…", true
	case state.Checking:
		return "正在检查新版本…", true
	case version == "":
		return "安装前请先检查更新。", true
	default:
		return "下载并安装 Mojian " + version + ".", false
	}
}

// settingsAboutPage is the app's identity, its updates and the machine it
// runs on.
func (u *UI) settingsAboutPage(c *ui.Context, k *colors) {
	u.settingsSection(c, k, "", func() {
		ui.Column(c).Padding(18).Gap(6).Children(func() {
			wordmark := "wordmark"
			if c.Theme().Dark {
				wordmark = "wordmark-reversed"
			}
			ui.Icon(c, icons.Brand(wordmark)).Size(150, 36).AlignSelf(ui.Start)
			ui.Text(c, "一个安静的纯文本编辑器。").FontSize(c.Theme().Rem(12.0 / 13)).
				TextColor(k.TextMuted)
			ui.Text(c, "版本 "+appVersion()).FontSize(c.Theme().Rem(11.5 / 13)).TextColor(k.TextFaint)
		})
	})
	u.settingsSection(c, k, "软件更新", func() {
		u.settingsSwitchRow(c, k, "有更新时通知我",
			"启动时检查 GitHub，有更新的版本就通知你。",
			func() bool { return !u.NoUpdateNotifications },
			func(on bool) {
				u.NoUpdateNotifications = !on
				if on {
					u.checkForUpdates()
				}
			})
		u.settingRow(c, k, "软件更新", "从 GitHub 检查新的签名版本。", func() {
			busy := u.updateChecking() || u.updateInstalling()
			check := ui.Button(c, "检查更新").Disabled(busy || u.updateReady())
			if check.Clicked() {
				u.checkForUpdates()
			}
		})
		detail, disabled := installUpdateAction(u.UpdateState())
		u.settingRow(c, k, "Install", detail, func() {
			install := ui.PrimaryButton(c, "安装更新").Disabled(disabled)
			if install.Clicked() {
				u.installAvailableUpdate()
			}
		})
		u.settingRow(c, k, "Restart", "重启并进入已安装的更新。", func() {
			restart := ui.PrimaryButton(c, "重启以完成更新").Disabled(!u.updateReady())
			if restart.Clicked() {
				u.restartForUpdate()
			}
		})
	})
	if msg := u.updateSummary(); msg != "" {
		u.settingsNote(c, k, msg)
	}
	if msg := u.updateError(); msg != "" {
		ui.Text(c, msg).FontSize(c.Theme().Rem(12.0/13)).TextColor(k.Danger).Padding(0, 4)
	}
	u.settingsSection(c, k, "系统", func() {
		u.settingsInfoRow(c, k, "跟随系统", runtime.GOOS+" · "+runtime.GOARCH)
		project := "没有项目"
		if u.projectPath() != "" {
			project = u.projectPath()
		}
		u.settingsInfoRow(c, k, "Project", project)
		u.settingsInfoRow(c, k, "Fonts",
			fmt.Sprintf("已安装 %d 个字族", len(u.installedFonts())))
	})
	u.settingsSection(c, k, "链接", func() {
		u.settingRow(c, k, "GitHub", "源码、发布和问题反馈。", func() {
			ui.Link(c, "github.com/"+update.Repo, update.RepoURL).FontSize(c.Theme().Rem(12.0 / 13))
		})
	})
}

func appVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "dev"
}
