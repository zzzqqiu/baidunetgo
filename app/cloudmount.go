package app

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"
	lobechoice "github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/lucide"

	"github.com/pengstem/baidunetgo/internal/cloudmount"
)

type cloudMountState struct {
	loading bool
	local   cloudmount.Local
	err     string
}

// startCloudMount starts the local bridge and asks the operating system to
// show it as a drive or mounted folder.
func (a *App) startCloudMount() {
	if a.cloud != nil || a.mount.loading || a.sess == nil {
		return
	}
	client := a.sess.client
	parallel := a.settings.upload()
	a.mount = cloudMountState{loading: true}
	go func() {
		server, err := cloudmount.Start(client, parallel)
		if err != nil {
			a.update(func() {
				if !a.settings.MountEnabled || a.sess == nil || a.sess.client != client {
					a.mount = cloudMountState{}
					return
				}
				a.mount.loading = false
				a.mount.err = "无法启动云盘服务：" + err.Error()
			})
			return
		}
		var (
			local cloudmount.Local
			note  string
		)
		if a.fake {
			local = cloudmount.Local{Display: "测试盘", URL: server.URL()}
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			local, err = cloudmount.Attach(ctx, server.URL())
			cancel()
			if err != nil {
				note = err.Error()
			}
		}
		a.update(func() {
			if !a.settings.MountEnabled || a.sess == nil || a.sess.client != client {
				server.Close()
				a.mount = cloudMountState{}
				return
			}
			a.cloud = server
			a.mount.loading = false
			a.mount.local = local
			a.mount.err = note
			if note == "" {
				a.toast("云盘已连接到"+cloudmount.TargetName(), "success")
			}
		})
	}()
}

// stopCloudMount removes the local mount and stops the local WebDAV server.
func (a *App) stopCloudMount() {
	server, local := a.cloud, a.mount.local
	a.cloud = nil
	a.mount = cloudMountState{}
	if server == nil {
		return
	}
	if local.URL != "" && !a.fake {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		cloudmount.Detach(ctx, local)
		cancel()
	}
	server.Close()
}

func (a *App) startCloudMountIfNeeded() {
	if a.settings.MountEnabled {
		a.startCloudMount()
	}
}

func (a *App) setCloudMount(enabled bool) {
	if a.settings.MountEnabled == enabled {
		return
	}
	a.settings.MountEnabled = enabled
	a.saveSettings()
	if enabled {
		a.startCloudMount()
	} else {
		a.stopCloudMount()
	}
}

func (a *App) restartCloudMount() {
	a.stopCloudMount()
	if a.settings.MountEnabled {
		a.startCloudMount()
	}
}

func (a *App) openCloudMount() {
	local := a.mount.local
	if a.cloud == nil {
		a.toast("云盘还没有连接", "")
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := cloudmount.Open(ctx, local); err != nil {
			a.update(func() { a.toast("无法打开云盘："+err.Error(), "error") })
		}
	}()
}

func (a *App) mountPage(c *ui.Context, t *ui.Theme, p *palette) {
	ui.Scroll(c).Grow(1).Padding(20, 24, 40).Children(func() {
		ui.Column(c).FillWidth().MaxWidth(760).Margin(0, ui.Auto).Gap(20).Children(func() {
			a.mountHero(c, t, p)
			section(c, t, p, "连接设置", func() {
				a.mountRows(c, t, p)
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).PaddingX(2).Children(func() {
				ui.Icon(c, lucide.ShieldCheck()).FontSize(15).TextColor(t.Accent)
				ui.Text(c, "本地服务只监听 127.0.0.1；访问地址带有随机密钥，只在当前电脑有效。").
					FontSize(12).TextColor(t.TextMuted)
			})
		})
	})
}

func (a *App) mountHero(c *ui.Context, t *ui.Theme, p *palette) {
	ui.Column(c).Padding(24).Radius(14).Background(p.Group).Border(1, p.Hairline).
		Shadow(0, 12, 30, -18, p.Shadow).Transition(rowEnter).Children(func() {
		ui.Row(c).Gap(18).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(64, 64).Radius(17).Background(t.Accent.Alpha(0.14)).Center().Children(func() {
				ui.Icon(c, lucide.HardDrive()).FontSize(29).TextColor(t.Accent)
			})
			ui.Column(c).Grow(1).Shrink(1).Gap(5).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "百度网盘 · 本机云盘").FontSize(19).FontWeight(650).SingleLine()
					title, _, color := a.cloudMountStatus(t)
					chip(c, title, color)
				})
				ui.Text(c, "连接后可从"+cloudmount.TargetName()+"直接浏览、上传、重命名和移动网盘文件。").
					FontSize(12).TextColor(t.TextMuted)
			})
			a.cloudMountActions(c, t, p)
		})
	})
}

func (a *App) cloudMountActions(c *ui.Context, t *ui.Theme, p *palette) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
		switch {
		case a.mount.loading:
			pill(c, t, p, "loader-circle", "正在连接…", false).Disabled(true)
		case a.cloud != nil && a.mount.err == "":
			if pill(c, t, p, "folder-open", "打开云盘", true).Clicked() {
				a.openCloudMount()
			}
		case a.cloud != nil:
			if pill(c, t, p, "refresh-cw", "重新连接", true).Clicked() {
				a.restartCloudMount()
			}
		default:
			label := "连接到本机"
			if a.settings.MountEnabled {
				label = "重试"
			}
			if pill(c, t, p, "hard-drive", label, true).Clicked() {
				if a.settings.MountEnabled {
					a.startCloudMount()
				} else {
					a.setCloudMount(true)
				}
			}
		}
		if a.cloud != nil {
			if pill(c, t, p, "copy", "复制地址", false).Clicked() {
				a.copy(a.mount.local.URL, "已复制云盘地址")
			}
		}
	})
}

func (a *App) mountRows(c *ui.Context, t *ui.Theme, p *palette) {
	settingRow(c, t, p, "登录后自动连接", "", "百度网盘登录成功后自动挂载，退出登录时安全断开", func() {
		enabled := a.settings.MountEnabled
		if lobechoice.Switch(c, &enabled, lobechoice.SwitchProps{}).Label("登录后自动连接").Changed() {
			a.setCloudMount(enabled)
		}
	})
	_, detail, _ := a.cloudMountStatus(t)
	settingRow(c, t, p, "连接状态", "", detail, func() {
		if a.mount.loading {
			pill(c, t, p, "loader-circle", "连接中", false).Disabled(true)
		} else if a.cloud != nil {
			pill(c, t, p, "circle-check", "可用", false)
		} else {
			if pill(c, t, p, "hard-drive", "连接", false).Clicked() {
				if a.settings.MountEnabled {
					a.startCloudMount()
				} else {
					a.setCloudMount(true)
				}
			}
		}
	})
	if a.cloud != nil {
		settingRow(c, t, p, "本机位置", "", a.cloudMountDisplay(), func() {
			if a.mount.local.Path != "" {
				figure(c, a.mount.local.Path).FontSize(12).TextColor(t.TextMuted)
			}
		})
		settingRow(c, t, p, "WebDAV 地址", "", a.mount.local.URL, func() {
			if pill(c, t, p, "copy", "复制", false).Clicked() {
				a.copy(a.mount.local.URL, "已复制云盘地址")
			}
		})
	}
}

func (a *App) cloudMountStatus(t *ui.Theme) (title, detail string, color ui.Color) {
	switch {
	case a.mount.loading:
		return "正在连接", "正在准备本地文件服务并连接" + cloudmount.TargetName(), t.TextMuted
	case a.mount.err != "":
		return "待处理", a.mount.err, t.Danger
	case a.cloud != nil:
		return "已连接", a.cloudMountDisplay() + " 可像本机文件夹一样打开", t.Success
	case a.settings.MountEnabled:
		return "等待登录", "登录百度网盘后将自动连接", t.TextMuted
	default:
		return "未连接", "开启后会在本机出现一个百度网盘位置", t.TextMuted
	}
}

func (a *App) cloudMountDisplay() string {
	if a.cloud == nil {
		return ""
	}
	local := a.mount.local
	if local.Display != "" {
		return local.Display
	}
	if local.Path != "" {
		return local.Path
	}
	return "WebDAV"
}
