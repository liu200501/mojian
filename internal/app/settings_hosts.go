package app

import (
	"context"
	"log"
	"strings"
	"time"

	"mojian/internal/fs"
	"mojian/internal/icons"
	"mojian/internal/remote/remotehost"

	"github.com/egoist/mygo/ui"
)

// sshConfigPathFn locates ~/.ssh/config; tests replace it.
var sshConfigPathFn = remotehost.DefaultSSHConfigPath

func (a *app) settingsHostsPage(c *ui.Context, k *colors) {
	if remoteSupported() {
		a.settings.Section(c, k, "添加主机", func() {
			ui.Column(c).Padding(14, 16).Gap(8).Children(func() {
				var addr, name ui.Element
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					addrField := ui.Row(c).Grow(1).MinWidth(0).Height(30).Padding(0, 9).
						Gap(7).Radius(radius).Background(k.Hover).AlignItems(ui.Center)
					addrField.Children(func() {
						ui.Icon(c, icons.Icon("server")).Size(13, 13).TextColor(k.TextFaint)
						addr = ui.TextInputBase(c, &a.hostDraftAddr).Grow(1).MinWidth(0).
							FontSize(12).Placeholder("me@devbox").Label("主机地址")
					})
					nameField := ui.Row(c).Width(140).Height(30).Padding(0, 9).
						Radius(radius).Background(k.Hover).AlignItems(ui.Center)
					nameField.Children(func() {
						name = ui.TextInputBase(c, &a.hostDraftName).Grow(1).FontSize(c.Theme().Rem(12.0 / 13)).
							Placeholder("Name").Label("主机名称")
					})
					if addr.Submitted() || name.Submitted() {
						a.addHostChecked()
					}
					if settingsButton(c, "Add", true).Clicked() {
						a.addHostChecked()
					}
				})
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "ssh 能接受的写法都行：buildbox、me@devbox，或 ssh://me@devbox:2222。").FontSize(c.Theme().Rem(11.5 / 13)).TextColor(k.TextFaint).Grow(1).MinWidth(0)
					if settingsButton(c, "从 ~/.ssh/config 导入", false).Clicked() {
						a.openSSHConfigImport()
					}
				})
				if a.sshImportOpen && len(a.sshImportCandidates) > 0 {
					a.sshImportPanel(c, k)
				}
			})
		})
	}
	a.settings.Section(c, k, "服务器", func() {
		ui.Column(c).Padding(6).Children(func() {
			a.hostSettingsRow(c, k, "", "", "Local", thisComputerName(), a.serverAlias == "")
			if remoteSupported() {
				for _, h := range a.hosts() {
					ui.Divider(c).Margin(0, 10)
					label := h.Name
					if label == "" {
						label = h.Address
					}
					a.hostSettingsRow(c, k, h.Address, h.Name, label, h.Address, a.serverAlias == h.Address)
				}
				if len(a.hosts()) == 0 {
					ui.Text(c, "还没有 SSH 服务器，在上面添加一个。").FontSize(c.Theme().Rem(12.0/13)).TextColor(k.TextFaint).Padding(12, 10)
				}
			}
		})
	})
	if remoteSupported() {
		a.settings.Note(c, k, "“配置服务器”会用你的 SSH 密钥把 mojian-server 和 libghostty-vt 传到主机的 ~/.local/share/mojian。不需要 root、不装服务、不开端口：应用通过普通 SSH 命令的标准输入输出与它通信。Mojian 或 SSH 连接断开后服务器仍在运行，也不会自己停：点“停止服务器”会结束它和它的终端，点“启动服务器”可以再拉起来。“本机”这一行用同样的方式管理这台机器的服务器。")
	} else {
		a.settings.Note(c, k, "“本机”这一行管理这台机器的会话服务器。")
	}
}

func (a *app) addHostChecked() {
	if !remoteSupported() {
		return
	}
	addr := strings.TrimSpace(a.hostDraftAddr)
	name := strings.TrimSpace(a.hostDraftName)
	if addr == "" {
		a.settings.Notice = "地址不能为空。"
		a.invalidate()
		return
	}
	for _, h := range a.hosts() {
		if h.Address == addr {
			a.settings.Notice = "这个服务器已经在列表里了。"
			a.invalidate()
			return
		}
	}
	a.addHost(name, addr)
	a.hostDraftAddr, a.hostDraftName = "", ""
	a.settings.Notice = ""
	a.invalidate()
}

func (a *app) openSSHConfigImport() {
	if !remoteSupported() {
		return
	}
	hosts, err := remotehost.ReadSSHConfig(sshConfigPathFn())
	if err != nil {
		a.sshImportOpen = false
		a.sshImportCandidates = nil
		a.settings.Notice = "读不了 ~/.ssh/config。"
		a.invalidate()
		return
	}
	existing := map[string]bool{}
	for _, h := range a.hosts() {
		existing[h.Address] = true
	}
	var candidates []hostConfig
	for _, h := range hosts {
		if existing[h.Address] {
			continue
		}
		candidates = append(candidates, h)
	}
	if len(candidates) == 0 {
		a.sshImportOpen = false
		a.sshImportCandidates = nil
		a.settings.Notice = "~/.ssh/config 里没有新的主机。"
		a.invalidate()
		return
	}
	a.sshImportCandidates = candidates
	a.sshImportOpen = true
	a.settings.Notice = ""
	a.invalidate()
}

func (a *app) importSSHHost(h hostConfig) {
	a.addHost(h.Name, h.Address)
	kept := a.sshImportCandidates[:0]
	for _, c := range a.sshImportCandidates {
		if c.Address != h.Address {
			kept = append(kept, c)
		}
	}
	a.sshImportCandidates = kept
	if len(kept) == 0 {
		a.sshImportOpen = false
	}
	a.invalidate()
}

func (a *app) importAllSSHHosts() {
	for _, h := range a.sshImportCandidates {
		a.addHost(h.Name, h.Address)
	}
	a.sshImportCandidates = nil
	a.sshImportOpen = false
	a.invalidate()
}

func (a *app) sshImportPanel(c *ui.Context, k *colors) {
	ui.Column(c).Padding(10, 12).Gap(6).Radius(radius).Background(k.Hover).
		Border(1, k.PanelBorder).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "来自 ~/.ssh/config 的主机").FontSize(c.Theme().Rem(12.0 / 13)).FontWeight(600).
				TextColor(k.Text).Grow(1).MinWidth(0)
			if settingsButton(c, "全部导入", true).Clicked() {
				a.importAllSSHHosts()
			}
			if settingsButton(c, "Cancel", false).Clicked() {
				a.sshImportOpen = false
				a.sshImportCandidates = nil
				a.invalidate()
			}
		})
		for _, cand := range append([]hostConfig(nil), a.sshImportCandidates...) {
			cand := cand
			ui.Row(c.Key("ssh-import-" + cand.Address)).Height(30).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icons.Icon("server")).Size(13, 13).TextColor(k.TextMuted)
				ui.Text(c, cand.Address).FontSize(c.Theme().Rem(12.0 / 13)).TextColor(k.Text).
					SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
				if settingsButton(c, "Import", false).Label("导入 " + cand.Address).Clicked() {
					a.importSSHHost(cand)
				}
			})
		}
	})
}

func (a *app) hostSettingsRow(c *ui.Context, k *colors, host, rawName, label, detail string, selected bool) {
	if host != "" && a.hostEditAddr == host {
		a.hostEditRow(c, k, host, label)
		return
	}
	outer := ui.Column(c.Key("server-" + host + "-" + label))
	if selected {
		outer.Background(k.PanelSel).Radius(8)
	}
	outer.Children(func() {
		row := ui.Row(c).MinHeight(48).Padding(0, 6).Gap(10).AlignItems(ui.Center)
		row.Children(func() {
			info := ui.ButtonBase(c).Grow(1).MinWidth(0).Gap(10).Justify(ui.Start).
				Cursor(ui.CursorPointer).Label(hostControlLabel("Server", label, detail)).Tooltip(detail)
			info.Children(func() {
				ui.Icon(c, icons.Icon("server")).Size(16, 16).TextColor(k.TextMuted)
				ui.Column(c).Grow(1).MinWidth(0).Children(func() {
					ui.Text(c, label).FontSize(c.Theme().Rem(1)).FontWeight(500).TextColor(k.Text)
					ui.Text(c, detail).FontSize(c.Theme().Rem(11.5 / 13)).TextColor(k.TextFaint).
						SingleLine().Ellipsis("…").Tooltip(detail)
				})
				if selected {
					ui.Icon(c, icons.Icon("check")).Size(14, 14).TextColor(k.TextMuted)
				}
			})
			if info.Clicked() {
				a.selectServer(host)
			}
			if host != "" {
				edit := iconButton(c, k, "pencil", hostControlLabel("编辑服务器", label, detail), iconBtnSm, iconGlyphSm)
				if edit.Clicked() {
					a.hostEditAddr, a.hostEditName, a.hostEditAddress = host, rawName, host
					a.hostRemoveAddr, a.settings.Notice = "", ""
					a.invalidate()
				}
				remove := iconButton(c, k, "x", hostControlLabel("移除服务器", label, detail), iconBtnSm, iconGlyphSm)
				if remove.Clicked() {
					a.hostRemoveAddr = host
					a.settings.Notice = ""
					a.invalidate()
				}
			}
		})
		if host != "" {
			a.hostSetupRow(c, k, host)
		} else {
			a.localServerRow(c, k)
		}
		if host != "" && a.hostRemoveAddr == host {
			ui.Row(c).Padding(0, 6, 10, 6).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "移除这个服务器？").FontSize(c.Theme().Rem(12.0 / 13)).TextColor(k.TextMuted).Grow(1)
				if settingsButton(c, "Cancel", false).Clicked() {
					a.hostRemoveAddr = ""
					a.invalidate()
				}
				if settingsButton(c, "Remove", false).TextColor(k.Danger).Clicked() {
					a.removeHost(host)
				}
			})
		}
	})
}

// hostControlLabel keeps controls distinct when hosts share a display name.
func hostControlLabel(action, label, detail string) string {
	if detail != "" && detail != label {
		label += " (" + detail + ")"
	}
	return action + " " + label
}

// hostState is what the app knows about one host's server: whether this
// session set it up or stopped it, and the last status probe.
type hostState struct {
	ready    bool
	stopped  bool
	running  bool
	checked  bool
	checking bool
	checkSeq int
}

// hostStateFor returns host's state, creating it on first use.
func (a *app) hostStateFor(host string) *hostState {
	if a.hostStates == nil {
		a.hostStates = map[string]*hostState{}
	}
	st := a.hostStates[host]
	if st == nil {
		st = &hostState{}
		a.hostStates[host] = st
	}
	return st
}

// serverRowSpec is one server's status line, its primary action and the
// stop confirmation beneath it.
type serverRowSpec struct {
	busy     bool
	disabled bool
	status   string
	color    ui.Color
	action   string
	stopAsk  bool
	search   bool
	act      func()
	stop     func()
	cancel   func()
}

// serverControlRow draws the status line used by the Local row and every
// remote host row.
func (a *app) serverControlRow(c *ui.Context, k *colors, s serverRowSpec) {
	ui.Column(c).Gap(4).Children(func() {
		row := ui.Row(c).Padding(0, 6, 6, 6).Gap(8).AlignItems(ui.Center)
		if s.search {
			if a.settings.Hits["配置服务器"] {
				row.Background(k.PanelSel)
			}
			if a.settings.Reveal == "配置服务器" {
				row.ScrollIntoView()
			}
		}
		row.Children(func() {
			if s.busy {
				ui.Spinner(c).Size(12, 12).Label("服务器状态")
			}
			ui.Text(c, s.status).FontSize(c.Theme().Rem(11.0 / 13)).TextColor(s.color).Grow(1).MinWidth(0).LineHeight(1.35)
			if s.action != "" {
				if settingsButton(c, s.action, false).Disabled(s.disabled).Clicked() {
					s.act()
				}
			}
		})
		if s.stopAsk {
			ui.Row(c).Padding(0, 6, 10, 6).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "停止这个服务器？它的终端和终端里的进程都会结束。").FontSize(c.Theme().Rem(11.5 / 13)).TextColor(k.TextMuted).Grow(1).LineHeight(1.35)
				if settingsButton(c, "Cancel", false).Clicked() {
					s.cancel()
				}
				if settingsButton(c, "Stop", false).TextColor(k.Danger).Disabled(s.disabled).Clicked() {
					s.stop()
				}
			})
		}
	})
}

func (a *app) hostSetupRow(c *ui.Context, k *colors, host string) {
	st := a.hostStateFor(host)
	busy := a.hostSetupBusy && a.hostSetupAddr == host
	running := a.hostServerRunning(host)
	if !busy && !running && !st.checked {
		a.later(func() { a.checkHostServer(host) })
	}
	msg := "服务器还没配置"
	col := k.TextFaint
	switch {
	case busy:
		msg = a.hostSetupMsg
		col = k.TextMuted
	case a.hostSetupAddr == host && a.hostSetupErr != "":
		msg = a.hostSetupErr
		col = k.Danger
	case a.hostSetupAddr == host && a.hostSetupMsg != "":
		msg = a.hostSetupMsg
		col = k.TextMuted
	case st.checking:
		msg = "正在检查服务器…"
		col = k.TextMuted
	case running:
		msg = "服务器运行中"
		col = k.TextMuted
	}
	action := ""
	switch {
	case running:
		action = "停止服务器"
	case st.stopped:
		action = "启动服务器"
	default:
		action = "配置服务器"
	}
	a.serverControlRow(c, k, serverRowSpec{
		busy:     busy,
		disabled: a.hostSetupBusy,
		status:   msg,
		color:    col,
		action:   action,
		stopAsk:  a.hostStopAddr == host,
		search:   true,
		act: func() {
			if action == "停止服务器" {
				a.hostStopAddr = host
				a.invalidate()
				return
			}
			a.setUpHost(host)
		},
		stop: func() {
			a.hostStopAddr = ""
			a.stopHostServer(host)
		},
		cancel: func() {
			a.hostStopAddr = ""
			a.invalidate()
		},
	})
}

// localServerRow shows this machine's session server and controls it.
func (a *app) localServerRow(c *ui.Context, k *colors) {
	running := a.localServerRunning()
	msg := "服务器未启动"
	col := k.TextFaint
	switch {
	case a.localServerErr != "":
		msg = a.localServerErr
		col = k.Danger
	case running:
		msg = "服务器运行中"
		col = k.TextMuted
	case a.localServerStopped:
		msg = "服务器已停止"
		col = k.TextMuted
	}
	action := "启动服务器"
	if running {
		action = "停止服务器"
	}
	a.serverControlRow(c, k, serverRowSpec{
		disabled: a.hostSetupBusy,
		status:   msg,
		color:    col,
		action:   action,
		stopAsk:  a.localStopAsk,
		act: func() {
			if running {
				a.localStopAsk = true
				a.invalidate()
				return
			}
			a.startLocalServer()
		},
		stop: a.stopLocalServer,
		cancel: func() {
			a.localStopAsk = false
			a.invalidate()
		},
	})
}

// hostServerRunning reports whether the host's server is known to be up:
// set up in this session, found by the status probe, or reached by a live
// pooled connection.
func (a *app) hostServerRunning(host string) bool {
	if st := a.hostStates[host]; st != nil && (st.ready || st.running) {
		return true
	}
	rc := a.remoteConn(host)
	return rc != nil && rc.Healthy()
}

// checkHosts asks every configured host about its server in the
// background, once per launch, so a server left running is known before
// Settings is opened. checkHostServer skips a host already checked.
func (a *app) checkHosts() {
	if !remoteSupported() {
		return
	}
	for _, h := range a.hosts() {
		if h.Address != "" {
			a.checkHostServer(h.Address)
		}
	}
}

// checkHostServer asks the host once whether its server still has a
// socket, so a server left running from the last launch shows Stop
// Server instead of Set Up Server.
func (a *app) checkHostServer(host string) {
	if host == "" {
		return
	}
	st := a.hostStateFor(host)
	if st.checked {
		return
	}
	st.checked, st.checking = true, true
	st.checkSeq++
	seq, windowSeq := st.checkSeq, a.windowSeq
	if a.win == nil && a.settingsWin == nil {
		running, _ := hostServerRunningFn(context.Background(), host)
		a.finishHostCheck(host, seq, windowSeq, running)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		running, _ := hostServerRunningFn(ctx, host)
		a.onCleanupUI(func() { a.finishHostCheck(host, seq, windowSeq, running) })
	}()
}

func (a *app) finishHostCheck(host string, seq, windowSeq int, running bool) {
	st := a.hostStates[host]
	if st == nil || st.checkSeq != seq || windowSeq != a.windowSeq {
		return
	}
	st.running = running
	st.checking = false
	a.invalidate()
}

// setHostRunning records the result of an explicit Start or Stop and
// cancels a status probe that was still in flight.
func (a *app) setHostRunning(host string, running bool) {
	st := a.hostStateFor(host)
	st.checkSeq++
	st.running = running
	if running {
		st.stopped = false
	}
	st.checked = true
	st.checking = false
}

func (a *app) hostEditRow(c *ui.Context, k *colors, host, label string) {
	ui.Column(c).Padding(10).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			addrField := ui.Row(c).Grow(1).MinWidth(0).Height(30).Padding(0, 9).
				Gap(7).Radius(radius).Background(k.Hover).AlignItems(ui.Center)
			addrField.Children(func() {
				ui.Icon(c, icons.Icon("server")).Size(13, 13).TextColor(k.TextFaint)
				addr := ui.TextInputBase(c, &a.hostEditAddress).Grow(1).MinWidth(0).
					FontSize(12).Placeholder("me@devbox").Label("主机地址")
				if addr.Submitted() {
					a.saveHostEdit(host)
				}
			})
			nameField := ui.Row(c).Width(140).Height(30).Padding(0, 9).
				Radius(radius).Background(k.Hover).AlignItems(ui.Center)
			nameField.Children(func() {
				name := ui.TextInputBase(c, &a.hostEditName).Grow(1).FontSize(c.Theme().Rem(12.0 / 13)).
					Placeholder("Name").Label("主机名称")
				if name.Submitted() {
					a.saveHostEdit(host)
				}
			})
			if settingsButton(c, "Cancel", false).Clicked() {
				a.hostEditAddr, a.settings.Notice = "", ""
				a.invalidate()
			}
			if settingsButton(c, "Save", true).Clicked() {
				a.saveHostEdit(host)
			}
		})
		ui.Text(c, "正在编辑 "+label+"。新地址在下次连接时生效。").FontSize(c.Theme().Rem(11.5 / 13)).TextColor(k.TextFaint)
	})
}

func (a *app) saveHostEdit(host string) {
	addr := strings.TrimSpace(a.hostEditAddress)
	name := strings.TrimSpace(a.hostEditName)
	if addr == "" {
		a.settings.Notice = "地址不能为空。"
		a.invalidate()
		return
	}
	for _, h := range a.hosts() {
		if h.Address == addr && h.Address != host {
			a.settings.Notice = "这个地址已经在列表里了。"
			a.invalidate()
			return
		}
	}
	for i := range a.hosts() {
		if a.hosts()[i].Address != host {
			continue
		}
		if name == "" {
			name = addr
		}
		a.hosts()[i].Name, a.hosts()[i].Address = name, addr
		if addr != host {
			a.cancelRemoteTaskForHost(host)
			a.dropPickerRemoteForHost(host)
			delete(a.hostStates, host)
			delete(a.hostStates, addr)
			if a.hostStopAddr == host {
				a.hostStopAddr = ""
			}
			if a.hostSetupAddr == host {
				a.hostSetupSeq++
				a.hostSetupAddr, a.hostSetupBusy = "", false
				a.hostSetupMsg, a.hostSetupErr = "", ""
			}
			delete(a.remoteHomes, host)
			delete(a.remoteHomes, addr)
			delete(a.remoteKeep, host)
			// Move every terminal with the workspace, so reconnect and Kill
			// use the new address instead of the closed connection.
			a.eachTerminalOn(host, func(p *pane) {
				detachTerminalView(p)
				p.Term.Spec.Server = addr
				p.Term.Client = nil
				p.Term.startErr = ""
			})
			var rekey []*workspace
			for key, ws := range a.workspaces {
				if ws.serverAlias == host {
					delete(a.workspaces, key)
					oldLayout := ws.layoutPath
					ws.serverAlias = addr
					ws.key = workspaceKeyRemote(addr, ws.remotePath)
					ws.layoutPath = a.projectLayoutPath("remote:" + addr + ":" + ws.remotePath)
					if oldLayout != "" && ws.layoutPath != "" && oldLayout != ws.layoutPath {
						if err := fs.MoveFileAtomic(oldLayout, ws.layoutPath); err != nil {
							log.Print(err)
						}
					}
					rekey = append(rekey, ws)
				}
			}
			for _, ws := range rekey {
				a.workspaces[ws.key] = ws
			}
			if a.serverAlias == host {
				a.serverAlias = addr
			}
			for j := range a.remoteProjects() {
				if a.remoteProjects()[j].Host == host {
					a.remoteProjects()[j].Host = addr
				}
			}
			a.releaseRemote(host)
		}
		a.hostEditAddr, a.settings.Notice = "", ""
		a.saveSettings()
		a.invalidate()
		return
	}
	a.hostEditAddr, a.settings.Notice = "", ""
	a.invalidate()
}

func (a *app) removeHost(address string) {
	for _, h := range a.hosts() {
		if h.Address != address {
			continue
		}
		a.cancelRemoteTaskForHost(address)
		if a.serverAlias == address {
			a.saveNowAsync(func(err error) {
				if err != nil {
					a.fail(err)
					return
				}
				a.removeHostNow(address)
			})
			return
		}
		a.removeHostNow(address)
		return
	}
}

// removeHostNow revalidates the host after an asynchronous save, then
// drops its workspaces and invalidates every operation that names it.
func (a *app) removeHostNow(address string) {
	found := false
	for _, h := range a.hosts() {
		found = found || h.Address == address
	}
	if !found {
		return
	}
	// A second open may have started while the removal was waiting for
	// its save. Cancel it again immediately before mutating host state.
	a.cancelRemoteTaskForHost(address)
	a.dropPickerRemoteForHost(address)
	current := a.serverAlias == address
	a.hostService().RemoveHost(address)
	a.hostService().RemoveProjects(address)
	a.hostRemoveAddr = ""
	a.hostStopAddr = ""
	a.cancelRemoteReconnect(address)
	delete(a.hostStates, address)
	delete(a.remoteKeep, address)
	delete(a.remoteHomes, address)
	if a.hostSetupAddr == address {
		a.hostSetupSeq++
		a.hostSetupAddr, a.hostSetupBusy = "", false
		a.hostSetupMsg, a.hostSetupErr = "", ""
	}
	for key, ws := range a.workspaces {
		if ws.serverAlias != address {
			continue
		}
		closeWorkspaceTerminals(ws)
		delete(a.workspaces, key)
	}
	if current {
		host := a.serverAlias
		prevProject := a.project
		a.dropPickerRemote()
		a.serverAlias, a.remotePath = "", ""
		a.abandonActiveWorkspace()
		a.project = prevProject
		a.releaseRemote(host)
		a.saveSettings()
		a.later(func() {
			if prevProject != "" {
				a.openProject(prevProject)
			}
		})
	} else {
		a.releaseRemote(address)
		a.saveSettings()
	}
	a.invalidate()
}

func (a *app) selectServer(host string) {
	if host == "" {
		a.later(func() {
			if a.settingsWin != nil {
				a.settingsWin.Close()
			}
			if a.serverAlias == "" {
				return
			}
			if a.project != "" {
				a.openProject(a.project)
				return
			}
			a.openProjectPicker()
		})
		return
	}
	a.later(func() {
		if a.settingsWin != nil {
			a.settingsWin.Close()
		}
		a.switchToServer(host)
	})
}
