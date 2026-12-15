package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	settingsCardStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(11),
		s.Radius(10),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
	settingsKeyValueRowStyle = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
	)
	settingsVersionValueStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.Text),
	)
	settingsUpdateStatusStyle = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
		s.LineHeight(1.4),
	)
	settingsUpdateSuccessStyle = s.Of(
		settingsUpdateStatusStyle,
		s.TextColor(s.Palette.Success),
	)
	settingsUpdateErrorStyle = s.Of(
		settingsUpdateStatusStyle,
		s.TextColor(s.Palette.Danger),
	)
)

func (a *AppState) settingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		panel.Style(dialogPanelStyle)

		ui.Watch(a.autoRefresh.Get, func(value bool, _ bool) {
			a.PersistAutoRefresh(value)
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Box().Style(dialogIconWrapStyle).Children(func() {
				ui.Icon(appIcons.settings).Style(
					s.Width(18),
					s.Height(18),
					s.TextColor(s.Palette.Accent),
				)
			})
			ui.Column().Style(s.Grow(1), s.Gap(3), s.MinWidth(0)).Children(func() {
				ui.Text("设置与更新").Style(dialogTitleStyle)
				ui.Text("自动刷新、版本信息与更新检查").Style(settingDescriptionStyle)
			})
			ui.Button("").
				Label("关闭设置").
				Tooltip("关闭").
				OnClick(func() { a.settingsOpen.Set(false) }).
				Style(smallIconButton).
				Children(func() {
					ui.Icon(appIcons.close).Style(
						s.Width(15),
						s.Height(15),
						s.TextColor(s.Palette.TextMuted),
					)
				})
		})

		ui.Divider()

		ui.Text("通用").Style(dialogSectionTitleStyle)
		ui.Column().Style(settingsCardStyle).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(3), s.MinWidth(0)).Children(func() {
					ui.Text("自动刷新端口状态").Style(settingTitleStyle)
					ui.Text("关闭后仍可通过主窗口工具栏手动刷新。").Style(settingDescriptionStyle)
				})
				ui.Switch(a.autoRefresh, "").Label("自动刷新端口状态")
			})
		})

		ui.Text("更新").Style(dialogSectionTitleStyle)
		ui.Column().Style(settingsCardStyle).Children(func() {
			ui.Row().Style(settingsKeyValueRowStyle).Children(func() {
				ui.Text("当前版本").Style(settingTitleStyle)
				ui.Spacer()
				ui.Text("v" + AppVersion).Style(settingsVersionValueStyle)
			})
			ui.Divider()
			ui.Row().Style(settingsKeyValueRowStyle).Children(func() {
				ui.Text("构建版本").Style(settingTitleStyle)
				ui.Spacer()
				ui.Text("Build " + AppBuild).Style(settingsVersionValueStyle)
			})
			ui.Divider()

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Button("").
					Label("检查新版本").
					Disabled(func() bool { return a.updateChecking.Get() }).
					OnClick(func() { a.CheckForUpdates() }).
					Style(secondaryButtonStyle).
					Children(func() {
						ui.Icon(appIcons.refresh).Style(
							s.Width(14),
							s.Height(14),
							s.TextColor(s.Palette.Text),
						)
						ui.Text(func() string {
							if a.updateChecking.Get() {
								return "正在检查…"
							}
							return "检查新版本"
						})
					})
				ui.Spacer()
				ui.Text("通过 GitHub Releases 获取更新").Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
				)
			})

			ui.Show(func() bool { return a.updateChecking.Get() }, func() {
				ui.Text("正在连接 GitHub 检查最新版本…").Style(settingsUpdateStatusStyle)
			}, func() {
				ui.Show(func() bool { return a.updateResult.Get().Checked }, func() {
					ui.Show(func() bool { return a.updateResult.Get().IsError }, func() {
						ui.Text(func() string { return a.updateResult.Get().Message }).
							Style(settingsUpdateErrorStyle)
					}, func() {
						ui.Show(func() bool { return a.updateResult.Get().HasUpdate }, func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
								ui.Text(func() string { return a.updateResult.Get().Message }).
									Style(settingsUpdateSuccessStyle, s.Grow(1))
								ui.PrimaryButton("打开下载页").
									Style(s.Height(32), s.Padding(0, 14), s.Radius(7)).
									OnClick(func() {
										a.OpenReleaseURL(a.updateResult.Peek().ReleaseURL)
									})
							})
						}, func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(7)).Children(func() {
								ui.Icon(appIcons.check).Style(
									s.Width(14),
									s.Height(14),
									s.TextColor(s.Palette.Success),
								)
								ui.Text(func() string { return a.updateResult.Get().Message }).
									Style(settingsUpdateSuccessStyle)
							})
						})
					})
				})
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Spacer()
			ui.PrimaryButton("完成").
				Style(s.Height(32), s.Padding(0, 16), s.Radius(7)).
				OnClick(func() { a.settingsOpen.Set(false) })
		})
	})
}
