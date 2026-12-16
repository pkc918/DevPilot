package main

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const maxTrayServices = 8

func (a *AppState) TrayVisiblePorts() []PortUsage {
	project := a.ProjectServices()
	if len(project) > maxTrayServices {
		return project[:maxTrayServices]
	}
	return project
}

func (a *AppState) trayView() {
	current := a.AttachUI()
	current.SetTheme(appTheme())

	ui.Column().Style(trayRootStyle).Children(func() {
		ui.Row().Style(trayHeaderStyle).Children(func() {
			if appIconBitmap != nil {
				ui.Image(appIconBitmap).Fit(ui.Contain).Style(
					s.Width(26),
					s.Height(26),
					s.Radius(6),
				)
			}
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(a.TrayTitle).Style(trayTitleStyle, s.NoWrap(true))
				ui.Text(a.TraySubtitle).Style(traySubtitleStyle, s.NoWrap(true))
			})
			ui.Button("").
				Label("刷新").
				Tooltip("刷新项目服务").
				Disabled(func() bool { return a.scanning.Get() }).
				OnClick(func() { a.Refresh(true, 0) }).
				Style(smallIconButton).
				Children(func() {
					ui.Icon(appIcons.refresh).Style(
						s.Width(15),
						s.Height(15),
						s.TextColor(textMuted),
					)
				})
			ui.Button("").
				Label("打开主窗口").
				Tooltip("打开主窗口").
				OnClick(func() {
					if a.actions.ShowMain != nil {
						a.actions.ShowMain()
					}
				}).
				Style(smallIconButton).
				Children(func() {
					ui.Icon(appIcons.window).Style(
						s.Width(15),
						s.Height(15),
						s.TextColor(textMuted),
					)
				})
		})

		ui.Show(func() bool { return a.errorMessage.Get() != "" }, func() {
			trayEmptyState(appIcons.warning, func() string {
				return "扫描失败"
			}, func() string {
				return a.errorMessage.Get()
			})
		}, func() {
			ui.Show(func() bool { return len(a.ProjectServices()) == 0 }, func() {
				trayEmptyState(appIcons.network, func() string {
					return "没有项目端口"
				}, func() string {
					return "当前没有本机项目服务监听端口。"
				})
			}, func() {
				a.trayServiceList()
			})
		})
	})
}

func (a *AppState) trayServiceList() {
	ui.List(func() []PortUsage {
		return a.TrayVisiblePorts()
	}, func(port PortUsage) string {
		return port.Identity()
	}, func(port PortUsage, r ui.ListRow) {
		a.trayServiceRow(port, r)
	}).
		Select(a.selectedRow).
		SelectionColor(selectedRow).
		OnActivate(func(port PortUsage) {
			a.RevealPath(port.WorkingDirectory)
		}).
		RowHeight(74).
		RowStyle(tableListRowStyle).
		RowLabel(trayPortAccessibilityLabel).
		Label("项目服务列表").
		Style(trayListStyle)

	ui.Show(func() bool { return len(a.ProjectServices()) > maxTrayServices }, func() {
		ui.Box().Style(trayMoreStyle).Children(func() {
			ui.Text(func() string {
				remaining := len(a.ProjectServices()) - maxTrayServices
				return fmt.Sprintf("还有 %d 个项目端口", remaining)
			}).Style(trayMoreTextStyle)
		})
	})
}

func (a *AppState) trayServiceRow(port PortUsage, listRow ui.ListRow) {
	ui.Column().Style(trayRowStyle).Children(func() {
		ui.Row().Style(trayPrimaryRowStyle).Children(func() {
			ui.Text(strconv.Itoa(port.Port)).Style(trayPortStyle)
			ui.Row().Style(trayProcessStyle).Children(func() {
				processIconElement(port.DisplayCommand(), port.ExecutablePath, false, 18)
				ui.Text(port.DisplayCommand()).Style(
					s.FontSize(12),
					s.FontWeight(s.Medium),
					s.SingleLine(true),
				)
			})
			tagElement(string(port.Protocol), nil, protocolColor(string(port.Protocol)))
			closeServiceAction(a, []PortUsage{port})
		})

		ui.Row().Style(trayPathRowStyle, s.Gap(8), s.Padding(0, 0, 0, 60)).Children(func() {
			ui.Box().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Align(s.Start),
				s.Justify(s.Center),
				s.Overflow(s.Clip),
			).Children(func() {
				if port.WorkingDirectory != "" {
					pathButton(a, port.WorkingDirectory, true)
				} else {
					ui.Text("未知项目").Style(
						s.FontSize(12),
						s.TextColor(textMuted),
						s.Padding(4, 8),
					)
				}
			})
			ui.Text(port.ServerLabel()).Style(
				s.FontSize(10),
				s.TextColor(textMuted),
				s.NoWrap(true),
			)
		})
	})

	listRow.Element().ContextMenu(func(m *ui.Menu) {
		addRowContextMenu(m, a, PortRow{
			Port:             port.Port,
			Primary:          port,
			Usages:           []PortUsage{port},
			IsProjectRow:     port.IsProjectService,
			SingleDirectory:  port.WorkingDirectory,
			WorkingDirectory: port.WorkingDirectory,
		})
	})
}

func trayPortAccessibilityLabel(port PortUsage) string {
	return fmt.Sprintf(
		"端口 %d，%s，%s，%s",
		port.Port,
		port.DisplayCommand(),
		port.ServerLabel(),
		port.Protocol,
	)
}
