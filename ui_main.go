package main

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mainView builds the main DevPilot window. MyGo views run once; every
// value that changes is bound through a signal outside this function.
func (a *AppState) mainView() {
	current := a.AttachUI()
	titleBar := current.TitleBar()

	ui.Shortcut(ui.Cmd, ui.KeyR, func() {
		a.Refresh(true, 0)
	})

	ui.Column().Style(rootStyle).Children(func() {
		a.topBarView(titleBar)
		ui.Column().Style(contentAreaStyle).Children(func() {
			ui.Column().Style(mainCardStyle).Children(func() {
				a.workspaceHeaderView()
				a.metricsBarView()
				ui.Show(func() bool {
					return a.VisibleCount() == 0
				}, func() {
					ui.Show(func() bool {
						return a.scanning.Get()
					}, func() {
						a.scanningStateView()
					}, func() {
						emptyState(appIcons.network, a.EmptyTitle, a.EmptyDescription)
					})
				}, func() {
					a.portTableView()
				})
			})
		})
	})

	a.settingsDialog()
}

func (a *AppState) topBarView(titleBar ui.Reader[ui.TitleBar]) ui.Element {
	return ui.Row().DragWindow().Style(topBarStyle, s.Dynamic(func() s.Attr {
		bar := titleBar.Get()
		height := bar.Height
		if height < 58 {
			height = 58
		}
		return s.Of(
			s.Height(height),
			s.Padding(0, bar.Right+12, 0, bar.Left+12),
		)
	})).Children(func() {
		if appIconBitmap != nil {
			ui.Image(appIconBitmap).Fit(ui.Contain).Style(
				s.Width(30),
				s.Height(30),
				s.Radius(7),
			)
		}
		ui.Text(AppName).Style(brandTitleStyle)
		ui.Spacer()

		search := ui.SearchField(a.query).
			Placeholder("搜索端口、进程、PID 或路径").
			Label("搜索端口与进程")
		search.Style(searchFieldStyle)
		search.Tooltip("聚焦搜索 (⌘/Ctrl+F)")
		ui.Shortcut(ui.Cmd, ui.KeyF, func() { search.Focus() })

		ui.Button("").
			Label("刷新").
			Tooltip("刷新端口列表 (⌘/Ctrl+R)").
			Disabled(func() bool { return a.scanning.Get() }).
			OnClick(func() { a.Refresh(true, 0) }).
			Style(topActionButtonStyle).
			Children(func() {
				ui.Icon(appIcons.refresh).Style(
					s.Width(15),
					s.Height(15),
					s.TextColor(s.Palette.Text),
				)
				ui.Text("刷新").Style(s.FontWeight(s.Medium), s.NoWrap(true))
			})

		ui.Button("").
			Label("版本、设置与更新").
			Tooltip("设置与更新 (⌘/Ctrl+,)").
			OnClick(func() { a.OpenSettings() }).
			Style(topSettingsButtonStyle).
			Children(func() {
				ui.Icon(appIcons.settings).Style(
					s.Width(17),
					s.Height(17),
				)
			})
	})
}

func (a *AppState) workspaceHeaderView() ui.Element {
	return ui.Row().Style(heroStyle).Children(func() {
		ui.Column().Style(headingColumnStyle).Children(func() {
			ui.Text("端口与进程").Style(headingTitleStyle)
			ui.Text("本机开发服务端口、进程和监听状态").Style(headingSubtitleStyle)
		})
		ui.Spacer()
		ui.Row().Style(filterRowStyle).Children(func() {
			ui.Column().Style(filterGroupStyle).Children(func() {
				ui.Text("范围").Style(filterCaptionStyle)
				ui.Segmented(a.scope, "项目服务", "全部端口").
					FillEqually().
					Label("范围").
					Style(scopeSegmentStyle)
			})
			ui.Column().Style(filterGroupStyle).Children(func() {
				ui.Text("协议").Style(filterCaptionStyle)
				ui.Segmented(a.protocolFilter, "全部", "TCP", "UDP").
					FillEqually().
					Label("协议").
					Style(protocolSegmentStyle)
			})
		})
	})
}

func (a *AppState) metricsBarView() ui.Element {
	return ui.Row().Style(metricsBarStyle).Children(func() {
		a.statusBadgeView()
		metricView("TCP", func() int { return a.Stats().TCP })
		ui.Box().Style(metricSeparatorStyle)
		metricView("UDP", func() int { return a.Stats().UDP })
		ui.Box().Style(metricSeparatorStyle)
		metricView("进程", func() int { return a.Stats().Processes })
		ui.Spacer()
		ui.Text(a.DiagnosticText).Style(diagnosticStyle)
	})
}

func (a *AppState) statusBadgeView() ui.Element {
	return ui.Row().Style(statusBadgeStyle, s.Dynamic(func() s.Attr {
		if a.errorMessage.Get() != "" {
			return s.Background(s.Palette.Warning.Alpha(0.12))
		}
		if a.showActivity.Get() {
			return s.Background(accentSoft)
		}
		return s.Background(s.Palette.Success.Alpha(0.12))
	})).Children(func() {
		ui.Show(func() bool { return a.errorMessage.Get() != "" }, func() {
			ui.Icon(appIcons.warning).Style(
				s.Width(13),
				s.Height(13),
				s.TextColor(s.Palette.Warning),
			)
		}, func() {
			ui.Show(func() bool { return a.showActivity.Get() }, func() {
				ui.Spinner().
					Label("正在扫描端口").
					Style(
						s.Width(13),
						s.Height(13),
						s.TextColor(s.Palette.Accent),
					)
			}, func() {
				ui.Icon(appIcons.check).Style(
					s.Width(13),
					s.Height(13),
					s.TextColor(s.Palette.Success),
				)
			})
		})
		ui.Text(func() string { return a.StatusTitle() }).Style(statusTitleStyle)
		ui.Show(func() bool {
			return !a.showActivity.Get() && a.errorMessage.Get() == ""
		}, func() {
			ui.Text(func() string { return strconv.Itoa(a.VisibleCount()) }).
				Style(statusCountStyle)
		})
	})
}

func metricView(title string, value func() int) ui.Element {
	return ui.Row().Style(metricRowStyle).Children(func() {
		ui.Text(title).Style(metricLabelStyle)
		ui.Text(func() string { return strconv.Itoa(value()) }).Style(metricValueStyle)
	})
}

func (a *AppState) scanningStateView() ui.Element {
	return ui.Column().Style(emptyStateStyle).Children(func() {
		ui.Box().Style(emptyIconWrapStyle).Children(func() {
			ui.Spinner().Label("正在扫描本机端口").Style(
				s.Width(24),
				s.Height(24),
				s.TextColor(s.Palette.Accent),
			)
		})
		ui.Text("正在扫描本机端口").Style(emptyTitleStyle)
		ui.Text("正在收集端口、进程和项目目录信息…").Style(emptyDescriptionStyle)
	})
}

func (a *AppState) portTableView() ui.Element {
	return ui.Column().
		Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.MinHeight(0)).
		Children(func() {
			a.portTableHeaderView()
			ui.List(func() []PortRow {
				return a.Rows()
			}, func(row PortRow) string {
				return row.Key
			}, func(row PortRow, r ui.ListRow) {
				a.portRowView(row, r)
			}).
				Select(a.selectedRow).
				SelectionColor(selectedRow).
				OnActivate(func(row PortRow) {
					if directory := singleDirectoryForRow(row); directory != "" {
						a.RevealPath(directory)
					}
				}).
				RowHeight(50).
				RowStyle(tableListRowStyle).
				RowLabel(portRowAccessibilityLabel).
				Label("端口列表").
				Style(tableListStyle)
		})
}

func (a *AppState) portTableHeaderView() ui.Element {
	return ui.Row().Style(tableHeaderStyle).Children(func() {
		ui.Box().Style(columnExpand)
		ui.Text("端口").Style(tableHeaderStartStyle, columnPort)
		ui.Text("协议").Style(tableHeaderCenterStyle, columnProto)
		ui.Text("进程").Style(tableHeaderStartStyle, columnProcess)
		ui.Text("项目").Style(tableHeaderStartStyle, columnProject)
		ui.Text("PID").Style(tableHeaderEndStyle, columnPID)
		ui.Text("地址").Style(tableHeaderStartStyle, columnAddress)
		ui.Text("状态").Style(tableHeaderStartStyle, columnState)
		ui.Text("操作").Style(tableHeaderEndStyle, columnActions)
	})
}

func (a *AppState) portRowView(row PortRow, listRow ui.ListRow) {
	rowStyle := tableRowStyle
	if row.IsDetail {
		rowStyle = s.Of(tableRowStyle, s.Background(rowDetail))
	}

	ui.Row().Group().Style(rowStyle).Children(func() {
		a.disclosureCell(row)

		portText := ""
		if !row.IsDetail {
			portText = strconv.Itoa(row.Port)
		}
		ui.Text(portText).Style(
			portTextStyle,
			columnPort,
			s.TextAlign(s.Start),
		)

		a.protocolCell(row)

		nameStyle := processNameStyle
		processRowStyle := s.Of(
			s.Grow(1),
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(7),
			s.MinWidth(0),
			s.Overflow(s.Clip),
		)
		if row.IsDetail {
			nameStyle = processDetailNameStyle
			processRowStyle = s.Of(processRowStyle, s.Padding(0, 0, 0, 14))
		}
		ui.Box().Style(
			columnProcess,
			s.Align(s.Start),
			s.Justify(s.Center),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Row().Style(processRowStyle).Children(func() {
				processIconElement(row.ProcessText, row.ExecutablePath, row.IsExpandable, 18)
				ui.Text(row.ProcessText).Style(nameStyle).Tooltip(row.ProcessText)
			})
		})

		projectDirectory := singleDirectoryForRow(row)
		ui.Box().Style(
			columnProject,
			s.Align(s.Start),
			s.Justify(s.Center),
			s.Overflow(s.Clip),
		).Children(func() {
			if row.IsProjectRow && projectDirectory != "" {
				pathButton(a, projectDirectory, false)
			} else if row.IsProjectRow && row.DirectoryText != "" && row.DirectoryText != "-" {
				ui.Text(row.DirectoryText).Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				)
			} else {
				ui.Text("-").Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				)
			}
		})

		pidStyle := pidTextStyle
		if row.IsExpandable && !row.IsDetail {
			pidStyle = s.Of(pidStyle, s.TextColor(s.Palette.TextMuted))
		}
		ui.Text(row.PIDText).Style(pidStyle, columnPID)

		ui.Text(row.AddressText).
			Style(addressStyle, columnAddress, s.TextAlign(s.Start)).
			Tooltip(row.AddressText)

		ui.Row().Style(
			columnState,
			s.Align(s.Center),
			s.Gap(6),
			s.Overflow(s.Clip),
		).Children(func() {
			if row.StateText != "" && row.StateText != "-" {
				dotColor := s.Palette.TextMuted
				if strings.Contains(strings.ToUpper(row.StateText), "LISTEN") {
					dotColor = s.Palette.Success
				}
				ui.Box().Style(stateDotStyle, s.Background(dotColor))
			}
			ui.Text(row.StateText).Style(stateTextStyle)
		})

		a.rowActionCell(row)
	})

	listRow.Element().ContextMenu(func(m *ui.Menu) {
		addRowContextMenu(m, a, row)
	})
}

func (a *AppState) protocolCell(row PortRow) ui.Element {
	color := protocolColor(row.ProtocolText)
	if strings.Contains(row.ProtocolText, "/") {
		return ui.Text(row.ProtocolText).Style(
			protocolBadgeTextStyle,
			s.TextColor(color),
			columnProto,
			s.TextAlign(s.Center),
			s.SingleLine(true),
		)
	}
	return ui.Box().Style(
		columnProto,
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		ui.Box().Style(protocolBadgeStyle, s.Background(color.Alpha(0.12))).Children(func() {
			ui.Text(row.ProtocolText).Style(
				protocolBadgeTextStyle,
				s.TextColor(color),
			)
		})
	})
}

func (a *AppState) rowActionCell(row PortRow) ui.Element {
	return ui.Box().Style(
		columnActions,
		s.Align(s.End),
		s.Justify(s.Center),
	).Children(func() {
		ui.Row().Style(rowActionsStyle).Children(func() {
			if row.IsProjectRow {
				if directory := singleDirectoryForRow(row); directory != "" {
					copyPathAction(a, directory)
				}
			}
			closeServiceAction(a, row.Usages)
		})
	})
}

func (a *AppState) disclosureCell(row PortRow) {
	ui.Box().Style(columnExpand, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		if !row.IsExpandable {
			return
		}
		rotation := float32(0)
		label := "展开该端口的进程"
		if row.Expanded {
			rotation = 90
			label = "折叠该端口的进程"
		}
		port := row.Port
		ui.Button("").
			Label(label).
			Tooltip(label).
			OnClick(func() { a.ToggleExpanded(port) }).
			Style(smallIconButton).
			Children(func() {
				ui.Icon(appIcons.chevron).Style(
					s.Width(13),
					s.Height(13),
					s.TextColor(s.Palette.TextMuted),
					s.Rotate(rotation),
				)
			})
	})
}

func portRowAccessibilityLabel(row PortRow) string {
	if row.IsDetail {
		return fmt.Sprintf("端口 %d，%s，PID %s，%s", row.Port, row.ProcessText, row.PIDText, row.AddressText)
	}
	return fmt.Sprintf("端口 %d，%s，%s，PID %s，%s", row.Port, row.ProtocolText, row.ProcessText, row.PIDText, row.AddressText)
}
