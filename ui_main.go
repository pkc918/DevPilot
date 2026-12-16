package main

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	scopeSegmentWidth    = 162
	protocolSegmentWidth = 170
)

// mainView builds the main DevPilot window. MyGo views run once; every
// value that changes is bound through a signal outside this function.
func (a *AppState) mainView() {
	current := a.AttachUI()
	current.SetTheme(appTheme())
	titleBar := current.TitleBar()

	ui.Shortcut(ui.Cmd, ui.KeyR, func() {
		a.Refresh(true, 0)
	})

	ui.Column().
		Style(rootStyle).
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Border(r, windowBorder, 1, 16)
		}).
		Children(func() {
			a.titleBarView(titleBar)
			a.filterBarView()
			a.tableAreaView()
			a.statusBarView()
		})

	a.settingsDialog()
}

func (a *AppState) titleBarView(titleBar ui.Reader[ui.TitleBar]) ui.Element {
	return ui.Row().
		DragWindow().
		Style(titleBarStyle, s.Dynamic(func() s.Attr {
			bar := titleBar.Get()
			height := bar.Height
			if height < 45 {
				height = 45
			}
			left := bar.Left + 16
			if left < 16 {
				left = 16
			}
			right := bar.Right + 16
			if right < 16 {
				right = 16
			}
			return s.Of(
				s.Height(height),
				s.Padding(0, right, 0, left),
			)
		})).
		Children(func() {
			ui.Spacer()
			ui.Button("").
				Label("版本、设置与更新").
				Tooltip("设置与更新 (⌘/Ctrl+,)").
				OnClick(func() { a.OpenSettings() }).
				Style(titleSettingsButtonStyle).
				Children(func() {
					ui.Icon(appIcons.settings).Style(
						s.Width(18),
						s.Height(18),
					)
				})
		})
}

func (a *AppState) filterBarView() ui.Element {
	return ui.Row().Style(filterBarStyle).Children(func() {
		ui.Row().Style(filterGroupRowStyle).Children(func() {
			ui.Row().Style(filterGroupStyle).Children(func() {
				ui.Text("范围").Style(filterCaptionStyle)
				a.scopeSegmentedControl()
			})
			ui.Row().Style(filterGroupStyle).Children(func() {
				ui.Text("协议").Style(filterCaptionStyle)
				a.protocolSegmentedControl()
			})
		})

		search := ui.SearchField(a.query).
			Placeholder("搜索端口、进程、PID 或路径").
			Label("搜索端口与进程")
		search.Style(searchFieldStyle)
		search.Tooltip("聚焦搜索 (⌘/Ctrl+F)")
		ui.Shortcut(ui.Cmd, ui.KeyF, func() { search.Focus() })
	})
}

func (a *AppState) scopeSegmentedControl() ui.Element {
	seg := ui.SegmentedBase(a.scope)
	seg.Group.
		Label("范围").
		Style(
			segmentedGroupStyle,
			s.Width(scopeSegmentWidth),
			s.MinWidth(scopeSegmentWidth),
		).
		Children(func() {
			addSegment(seg.Segment(), "项目服务", 76)
			addSegment(seg.Segment(), "全部端口", 76)
		})
	return seg.Group
}

func (a *AppState) protocolSegmentedControl() ui.Element {
	seg := ui.SegmentedBase(a.protocolFilter)
	seg.Group.
		Label("协议").
		Style(
			segmentedGroupStyle,
			s.Width(protocolSegmentWidth),
			s.MinWidth(protocolSegmentWidth),
		).
		Children(func() {
			addSegment(seg.Segment(), "全部", 54)
			addSegment(seg.Segment(), "TCP", 52)
			addSegment(seg.Segment(), "UDP", 52)
		})
	return seg.Group
}

func addSegment(segment ui.Element, label string, width float32) {
	segment.
		Label(label).
		Style(
			segmentItemStyle,
			s.Width(width),
			s.MinWidth(width),
		).
		Children(func() {
			ui.Text(label).Style(s.SingleLine(true), s.NoWrap(true))
		})
}

func (a *AppState) tableAreaView() ui.Element {
	return ui.Column().Style(tableContainerStyle).Children(func() {
		a.portTableHeaderView()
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
}

func (a *AppState) portTableView() ui.Element {
	return ui.Column().
		Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.MinHeight(0)).
		Children(func() {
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
				RowHeight(47).
				RowStyle(tableListRowStyle).
				RowLabel(portRowAccessibilityLabel).
				Label("端口列表").
				Style(tableListStyle)
		})
}

func (a *AppState) portTableHeaderView() ui.Element {
	return ui.Row().Style(tableHeaderStyle).Children(func() {
		ui.Box().Style(columnPID).Children(func() {
			ui.Text("PID").Style(tableHeaderStartStyle)
		})
		ui.Box().Style(columnProcess).Children(func() {
			ui.Text("进程").Style(tableHeaderStartStyle)
		})
		ui.Box().Style(columnProject).Children(func() {
			ui.Text("项目路径").Style(tableHeaderStartStyle)
		})
		ui.Box().Style(columnProtocol).Children(func() {
			ui.Text("协议").Style(tableHeaderStartStyle)
		})
		ui.Box().Style(columnAddress).Children(func() {
			ui.Text("地址").Style(tableHeaderStartStyle)
		})
		ui.Box().Style(columnPort).Children(func() {
			ui.Text("端口").Style(tableHeaderStartStyle)
		})
		ui.Box().Style(columnState).Children(func() {
			ui.Text("状态").Style(tableHeaderStartStyle)
		})
		ui.Box().Style(columnActions).Children(func() {
			ui.Text("操作").Style(tableHeaderCenterStyle)
		})
	})
}

func (a *AppState) portRowView(row PortRow, listRow ui.ListRow) {
	rowStyle := tableRowStyle
	if row.IsDetail {
		rowStyle = s.Of(tableRowStyle, s.Background(rowDetail))
	}

	ui.Row().Group().Style(rowStyle).Children(func() {
		pidStyle := pidTextStyle
		if row.IsDetail {
			pidStyle = pidDetailTextStyle
		}
		ui.Row().Style(
			columnPID,
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(4),
			s.Overflow(s.Clip),
		).Children(func() {
			if row.IsExpandable {
				a.disclosureButton(row)
			}
			ui.Text(row.PIDText).Style(pidStyle).Tooltip(row.PIDText)
		})

		nameStyle := processNameStyle
		processRowStyle := s.Of(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(8),
			s.MinWidth(0),
			s.Overflow(s.Clip),
		)
		if row.IsDetail {
			nameStyle = processDetailNameStyle
			processRowStyle = s.Of(processRowStyle, s.Padding(0, 0, 0, 12))
		}
		ui.Box().Style(
			columnProcess,
			s.Direction(s.Horizontal),
			s.Align(s.Center),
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
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Overflow(s.Clip),
		).Children(func() {
			if row.IsProjectRow && projectDirectory != "" {
				projectPathCell(a, projectDirectory)
			} else if row.IsProjectRow && row.DirectoryText != "" && row.DirectoryText != "-" {
				ui.Text(row.DirectoryText).Style(
					s.FontSize(12),
					s.FixedLineHeight(18),
					s.TextColor(textMuted),
					s.SingleLine(true),
					s.NoWrap(true),
				).Tooltip(row.DirectoryText)
			} else {
				ui.Text("-").Style(
					s.FontSize(12),
					s.FixedLineHeight(18),
					s.TextColor(textMuted),
				)
			}
		})

		a.protocolCell(row)

		ui.Box().Style(
			columnAddress,
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Text(row.AddressText).
				Style(addressStyle).
				Tooltip(row.AddressText)
		})

		portText := ""
		if !row.IsDetail {
			portText = strconv.Itoa(row.Port)
		}
		ui.Box().Style(
			columnPort,
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Text(portText).Style(portTextStyle)
		})

		ui.Row().Style(
			columnState,
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(7),
			s.Overflow(s.Clip),
		).Children(func() {
			if row.StateText != "" && row.StateText != "-" {
				dotColor := iconMuted
				if strings.Contains(strings.ToUpper(row.StateText), "LISTEN") {
					dotColor = successColor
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
	if strings.Contains(row.ProtocolText, "/") {
		return ui.Text(row.ProtocolText).Style(
			protocolMultiTextStyle,
			columnProtocol,
			s.TextAlign(s.Start),
		)
	}
	return ui.Box().Style(
		columnProtocol,
		s.Direction(s.Horizontal),
		s.Align(s.Center),
	).Children(func() {
		ui.Box().
			Style(
				protocolBadgeStyle,
				s.Background(protocolBadgeBackground(row.ProtocolText)),
			).
			Children(func() {
				ui.Text(row.ProtocolText).Style(
					protocolBadgeTextStyle,
					s.TextColor(protocolColor(row.ProtocolText)),
				)
			})
	})
}

func (a *AppState) rowActionCell(row PortRow) ui.Element {
	return ui.Box().Style(
		columnActions,
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		ui.Row().Style(rowActionsStyle).Children(func() {
			closeServiceAction(a, row.Usages)
		})
	})
}

func (a *AppState) disclosureButton(row PortRow) {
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
		Style(disclosureButtonStyle).
		Children(func() {
			ui.Icon(appIcons.chevron).Style(
				s.Width(12),
				s.Height(12),
				s.TextColor(textMuted),
				s.Rotate(rotation),
			)
		})
}

func (a *AppState) statusBarView() ui.Element {
	return ui.Row().Style(statusBarStyle).Children(func() {
		ui.Row().Style(footerStatsStyle).Children(func() {
			a.footerStat("已列出", func() string { return strconv.Itoa(a.VisibleCount()) })
			a.footerStat("TCP", func() string { return strconv.Itoa(a.Stats().TCP) })
			a.footerStat("UDP", func() string { return strconv.Itoa(a.Stats().UDP) })
			a.footerStat("进程", func() string { return strconv.Itoa(a.Stats().Processes) })
		})

		ui.Row().Style(footerMonitorStyle).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("原始 %d 行", a.RawCount())
			}).Style(footerMonitorTextStyle)
			ui.Text(func() string {
				return fmt.Sprintf("解析 %d 个端口", a.ParsedCount())
			}).Style(footerMonitorTextStyle)
			ui.Box().Style(footerDividerStyle)
			ui.Text("上次刷新").Style(footerMonitorTextStyle)
			ui.Text(a.LastUpdatedText).Style(footerTimeStyle)
			ui.Button("").
				Label("刷新").
				Tooltip("刷新端口列表 (⌘/Ctrl+R)").
				Disabled(func() bool { return a.scanning.Get() }).
				OnClick(func() { a.Refresh(true, 0) }).
				Style(footerRefreshButtonStyle).
				Children(func() {
					ui.Icon(appIcons.refresh).Style(
						s.Width(13),
						s.Height(13),
					)
				})
		})
	})
}

func (a *AppState) footerStat(label string, value func() string) ui.Element {
	return ui.Row().Style(footerStatStyle).Children(func() {
		ui.Text(label).Style(footerStatLabelStyle)
		ui.Text(value).Style(footerStatValueStyle)
	})
}

func (a *AppState) scanningStateView() ui.Element {
	return ui.Column().Style(emptyStateStyle).Children(func() {
		ui.Box().Style(emptyIconWrapStyle).Children(func() {
			ui.Spinner().Label("正在扫描本机端口").Style(
				s.Width(22),
				s.Height(22),
				s.TextColor(textMuted),
			)
		})
		ui.Text("正在扫描本机端口").Style(emptyTitleStyle)
		ui.Text("正在收集端口、进程和项目目录信息…").Style(emptyDescriptionStyle)
	})
}

func portRowAccessibilityLabel(row PortRow) string {
	if row.IsDetail {
		return fmt.Sprintf("端口 %d，%s，PID %s，%s", row.Port, row.ProcessText, row.PIDText, row.AddressText)
	}
	return fmt.Sprintf("端口 %d，%s，%s，PID %s，%s", row.Port, row.ProtocolText, row.ProcessText, row.PIDText, row.AddressText)
}
