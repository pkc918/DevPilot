package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	settingsContentStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(16, 24),
		s.Gap(16),
	)
	settingsSectionStyle = s.Of(
		s.Width(s.Fill),
		s.Gap(12),
	)
	settingsSectionTitleStyle = s.Of(
		s.FontSize(15),
		s.FontWeight(s.Semibold),
		s.FixedLineHeight(20),
		s.TextColor(dialogSectionText),
		s.NoWrap(true),
	)
	settingsGeneralRowStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(16),
	)
	settingsGeneralTextStyle = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Gap(4),
	)
	settingsItemTitleStyle = s.Of(
		s.FontSize(14),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(20),
		s.TextColor(dialogText),
		s.NoWrap(true),
	)
	settingsItemDescriptionStyle = s.Of(
		s.FontSize(12),
		s.FixedLineHeight(18),
		s.TextColor(dialogMutedText),
		s.NoWrap(true),
	)
	settingsSwitchStyle = s.Of(
		s.Width(36),
		s.Height(20),
		s.Radius(10),
		s.NoShrink(true),
	)
	settingsVersionListStyle = s.Of(
		s.Width(s.Fill),
	)
	settingsVersionRowStyle = s.Of(
		s.Width(s.Fill),
		s.Height(28),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(16),
	)
	settingsVersionLabelStyle = s.Of(
		s.FontSize(13),
		s.FixedLineHeight(20),
		s.TextColor(dialogLabelText),
		s.NoWrap(true),
	)
	settingsVersionValueStyle = s.Of(
		s.FontSize(13),
		s.FixedLineHeight(20),
		s.TextColor(dialogText),
		s.NoWrap(true),
	)
	settingsUpdateActionStyle = s.Of(
		s.Width(s.Fill),
		s.Height(32),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(16),
	)
	settingsUpdateHintStyle = s.Of(
		s.FontSize(12),
		s.FixedLineHeight(18),
		s.TextColor(dialogMutedText),
		s.NoWrap(true),
	)
	settingsUpdateButtonStyle = s.Of(
		s.Height(32),
		s.Padding(0, 10),
		s.Radius(8),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(6),
		s.Background(dialogButtonSurface),
		s.BorderWidth(1),
		s.BorderColor(dialogBorder),
		s.TextColor(dialogText),
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(18),
		s.Hover(s.Background(dialogButtonHover)),
		s.Pressed(s.Background(dialogButtonPressed)),
	)
	settingsStatusRowStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
	)
	settingsStatusCardStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(10),
		s.Padding(8, 10),
		s.Radius(8),
		s.Background(dialogButtonSurface),
		s.BorderWidth(1),
		s.BorderColor(dialogBorder),
	)
	settingsUpdateStatusStyle = s.Of(
		s.FontSize(12),
		s.FixedLineHeight(18),
		s.TextColor(dialogMutedText),
	)
	settingsUpdateErrorStyle = s.Of(
		settingsUpdateStatusStyle,
		s.TextColor(s.Palette.Danger),
	)
	settingsUpdateMessageStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(18),
		s.TextColor(dialogText),
		s.NoWrap(true),
	)
)

func settingsSwitch(on *ui.Signal[bool]) ui.Element {
	var rtl bool
	sw := ui.SwitchBase(on).Label("自动刷新端口状态").Style(settingsSwitchStyle)
	sw.Draw(func(p *ui.Painter, r ui.Rect) {
		checked := on.Peek()
		pos := float32(0)
		track := dialogSwitchTrackOff
		knob := dialogSwitchKnobOff
		if checked {
			pos = 1
			track = dialogSwitchTrackOn
			knob = dialogSwitchKnobOn
		}
		if rtl {
			pos = 1 - pos
		}
		const inset = 2
		diameter := r.H - 2*inset
		knobRect := ui.Rect{
			X: r.X + inset + pos*(r.W-r.H),
			Y: r.Y + inset,
			W: diameter,
			H: diameter,
		}
		p.Fill(r, track, r.H/2)
		p.Fill(knobRect, knob, diameter/2)
	})
	ui.Effect(func() {
		rtl = ui.Current().Direction() == ui.RightToLeft
		on.Get()
		sw.Repaint()
	})
	return sw
}

func (a *AppState) settingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		panel.Label("设置")
		panel.Style(dialogPanelStyle)
		panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Border(r, dialogBorder, 1, 14)
		})

		ui.Watch(a.autoRefresh.Get, func(value bool, _ bool) {
			a.PersistAutoRefresh(value)
		})

		ui.Row().Style(dialogHeaderStyle).Children(func() {
			ui.Text("设置").Style(dialogTitleStyle)
			ui.Button("").
				Label("关闭设置").
				Tooltip("关闭").
				OnClick(func() { a.settingsOpen.Set(false) }).
				Style(dialogCloseButtonStyle).
				Children(func() {
					ui.Icon(appIcons.close).Style(
						s.Width(18),
						s.Height(18),
						s.TextColor(dialogLabelText),
					)
				})
		})

		ui.Box().Style(dialogDividerStyle)

		ui.Column().Style(settingsContentStyle).Children(func() {
			ui.Column().Style(settingsSectionStyle).Children(func() {
				ui.Text("通用").Style(settingsSectionTitleStyle)
				ui.Row().Style(settingsGeneralRowStyle).Children(func() {
					ui.Column().Style(settingsGeneralTextStyle).Children(func() {
						ui.Text("自动刷新端口状态").Style(settingsItemTitleStyle)
						ui.Text("关闭后仍可在主窗口工具栏手动刷新。").
							Style(settingsItemDescriptionStyle)
					})
					settingsSwitch(a.autoRefresh)
				})
			})

			ui.Box().Style(dialogDividerStyle)

			ui.Column().Style(settingsSectionStyle).Children(func() {
				ui.Text("更新").Style(settingsSectionTitleStyle)
				ui.Column().Style(settingsVersionListStyle).Children(func() {
					ui.Row().Style(settingsVersionRowStyle).Children(func() {
						ui.Text("当前版本").Style(settingsVersionLabelStyle)
						ui.Text("v" + AppVersion).Style(settingsVersionValueStyle)
					})
					ui.Row().Style(settingsVersionRowStyle).Children(func() {
						ui.Text("构建版本").Style(settingsVersionLabelStyle)
						ui.Text("Build " + AppBuild).Style(settingsVersionValueStyle)
					})
				})

				ui.Row().Style(settingsUpdateActionStyle).Children(func() {
					ui.Text("通过 GitHub Releases 获取更新").Style(settingsUpdateHintStyle)
					ui.Button("").
						Label("检查新版本").
						Disabled(func() bool { return a.updateChecking.Get() }).
						OnClick(func() { a.CheckForUpdates() }).
						Style(settingsUpdateButtonStyle).
						Children(func() {
							ui.Icon(appIcons.refresh).Style(
								s.Width(15),
								s.Height(15),
								s.TextColor(dialogLabelText),
							)
							ui.Text("检查新版本").
								Style(
									s.FontSize(13),
									s.FontWeight(s.Medium),
									s.FixedLineHeight(18),
									s.TextColor(dialogText),
									s.NoWrap(true),
								)
						})
				})

				ui.Show(func() bool { return a.updateChecking.Get() }, func() {
					ui.Row().Style(settingsStatusRowStyle).Children(func() {
						ui.Spinner().Label("正在检查更新").Style(
							s.Width(14),
							s.Height(14),
							s.TextColor(dialogLabelText),
						)
						ui.Text("正在连接 GitHub 检查最新版本…").Style(settingsUpdateStatusStyle)
					})
				}, func() {
					ui.Show(func() bool { return a.updateResult.Get().Checked }, func() {
						ui.Show(func() bool { return a.updateResult.Get().IsError }, func() {
							ui.Row().
								Style(
									settingsStatusCardStyle,
									s.Background(s.Palette.Danger.Alpha(0.10)),
									s.BorderColor(s.Palette.Danger.Alpha(0.28)),
								).
								Children(func() {
									ui.Icon(appIcons.warning).Style(
										s.Width(15),
										s.Height(15),
										s.TextColor(s.Palette.Danger),
									)
									ui.Text(func() string { return a.updateResult.Get().Message }).
										Style(settingsUpdateErrorStyle, s.Grow(1), s.MinWidth(0))
								})
						}, func() {
							ui.Show(func() bool { return a.updateResult.Get().HasUpdate }, func() {
								ui.Row().
									Style(settingsStatusCardStyle).
									Children(func() {
										ui.Text(func() string { return a.updateResult.Get().Message }).
											Style(settingsUpdateMessageStyle, s.Grow(1), s.MinWidth(0))
										ui.Button("打开下载页").
											Style(
												dialogPrimaryButtonStyle,
												s.Height(30),
												s.MinWidth(0),
												s.Padding(0, 12),
												s.Radius(7),
												s.FontSize(12),
												s.FixedLineHeight(18),
											).
											OnClick(func() {
												a.OpenReleaseURL(a.updateResult.Peek().ReleaseURL)
											})
									})
							}, func() {
								ui.Row().Style(settingsStatusRowStyle).Children(func() {
									ui.Icon(appIcons.check).Style(
										s.Width(15),
										s.Height(15),
										s.TextColor(dialogLabelText),
									)
									ui.Text(func() string { return a.updateResult.Get().Message }).
										Style(settingsUpdateStatusStyle, s.Grow(1), s.MinWidth(0))
								})
							})
						})
					})
				})
			})
		})

		ui.Box().Style(dialogDividerStyle)

		ui.Row().Style(dialogFooterStyle).Children(func() {
			ui.Button("确定").
				Style(dialogPrimaryButtonStyle).
				OnClick(func() { a.settingsOpen.Set(false) })
		})
	})
}
