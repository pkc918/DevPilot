package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pathButton(state *AppState, fullPath string, compact bool) ui.Element {
	label := "在文件管理器中打开项目目录"
	style := pathButtonStyle
	maxRunes := 24
	if compact {
		style = compactPathButtonStyle
		maxRunes = 28
	}
	if strings.TrimSpace(fullPath) == "" {
		return ui.Text("未知项目").Style(
			s.FontSize(11),
			s.TextColor(s.Palette.TextMuted),
			s.Padding(4, 8),
		)
	}
	display := compactPathLabel(fullPath, maxRunes)
	button := ui.Button("").Label(label).Tooltip(fullPath).OnClick(func() {
		state.RevealPath(fullPath)
	}).Style(style).Children(func() {
		ui.Icon(appIcons.folder).Style(
			s.Width(14),
			s.Height(14),
			s.TextColor(s.Palette.Accent),
		)
		ui.Text(display).Style(
			s.FontSize(12),
			s.FontWeight(s.Medium),
			s.SingleLine(true),
		)
	})
	button.ContextMenu(func(m *ui.Menu) {
		m.Item("拷贝路径").OnClick(func() { state.CopyPath(fullPath) })
		m.Item("在文件管理器中打开").OnClick(func() { state.RevealPath(fullPath) })
	})
	return button
}

func compactPathLabel(fullPath string, maxRunes int) string {
	display := lastPathComponent(fullPath)
	if display == "" || display == "/" || display == `\` {
		return display
	}
	runes := []rune(display)
	if maxRunes > 1 && len(runes) > maxRunes {
		runes = append(runes[:maxRunes-1], '…')
	}
	return ".../" + string(runes)
}

func copyPathAction(state *AppState, fullPath string) ui.Element {
	return ui.Button("").
		Label("拷贝项目路径").
		Tooltip("拷贝路径").
		OnClick(func() { state.CopyPath(fullPath) }).
		Style(rowActionButtonStyle).
		Children(func() {
			ui.Icon(appIcons.copy).Style(
				s.Width(15),
				s.Height(15),
			)
		})
}

func closeServiceAction(state *AppState, usages []PortUsage) ui.Element {
	label := closeServiceLabel(usages)
	return ui.Button("").
		Label(label).
		Tooltip(label).
		Disabled(func() bool { return state.scanning.Get() }).
		OnClick(func() { state.CloseServices(usages) }).
		Style(rowDangerButtonStyle).
		Children(func() {
			ui.Icon(appIcons.power).Style(
				s.Width(15),
				s.Height(15),
			)
		})
}

func closeServiceLabel(usages []PortUsage) string {
	if len(usages) > 1 {
		return "关闭此端口的所有服务"
	}
	return "关闭端口服务"
}

func tagElement(text string, icon *ui.SVG, color s.Color) ui.Element {
	return ui.Row().Style(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(4),
		s.Padding(3, 7),
		s.Radius(999),
		s.Background(color.Alpha(0.12)),
		s.MinWidth(0),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(11), s.Height(11), s.TextColor(color))
		}
		ui.Text(text).Style(
			s.FontSize(10),
			s.FontWeight(s.Medium),
			s.TextColor(color),
			s.SingleLine(true),
			s.NoWrap(true),
		)
	})
}

func addRowContextMenu(menu *ui.Menu, state *AppState, row PortRow) {
	menu.Item(closeServiceLabel(row.Usages)).Danger().OnClick(func() {
		state.CloseServices(row.Usages)
	})
	directories := state.SortedUniqueDirectories(row.Usages)
	if row.IsProjectRow && len(directories) == 1 {
		path := directories[0]
		menu.Separator()
		menu.Item("拷贝路径").OnClick(func() { state.CopyPath(path) })
		menu.Item("在文件管理器中打开").OnClick(func() { state.RevealPath(path) })
	}
}

func emptyState(icon *ui.SVG, titleFn, descriptionFn func() string) ui.Element {
	return ui.Column().Style(emptyStateStyle).Children(func() {
		ui.Box().Style(emptyIconWrapStyle).Children(func() {
			ui.Icon(icon).Style(
				s.Width(27),
				s.Height(27),
				s.TextColor(s.Palette.TextMuted),
			)
		})
		ui.Text(titleFn).Style(emptyTitleStyle)
		ui.Text(descriptionFn).Style(emptyDescriptionStyle)
	})
}

func trayEmptyState(icon *ui.SVG, titleFn, descriptionFn func() string) ui.Element {
	return ui.Column().Style(trayEmptyStateStyle).Children(func() {
		ui.Box().Style(
			s.Width(44),
			s.Height(44),
			s.Radius(12),
			s.Background(subtleSurface),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(func() {
			ui.Icon(icon).Style(
				s.Width(22),
				s.Height(22),
				s.TextColor(s.Palette.TextMuted),
			)
		})
		ui.Text(titleFn).Style(s.FontSize(14), s.FontWeight(s.Semibold))
		ui.Text(descriptionFn).Style(
			s.FontSize(11),
			s.TextColor(s.Palette.TextMuted),
			s.TextAlign(s.Center),
		)
	})
}

func singleDirectoryForRow(row PortRow) string {
	if row.SingleDirectory != "" {
		return row.SingleDirectory
	}
	directories := make([]string, 0)
	for _, usage := range row.Usages {
		if usage.WorkingDirectory != "" {
			directories = append(directories, usage.WorkingDirectory)
		}
	}
	directories = UniqueStrings(directories)
	if len(directories) == 1 {
		return directories[0]
	}
	return ""
}
