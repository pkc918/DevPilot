package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	appBackground         = s.Hex("#151515")
	cardBackground        = s.Hex("#1A1A1A")
	chromeBackground      = s.Hex("#1A1A1A")
	tableHeaderBackground = s.Hex("#202020")
	cardBorder            = s.Hex("#303030")
	windowBorder          = s.Hex("#414141")
	subtleSurface         = s.Hex("#232323")
	subtleSurfaceHover    = s.Hex("#2C2C2C")
	controlBackground     = s.Hex("#232323")
	controlBorder         = s.Hex("#303030")
	controlHover          = s.Hex("#2C2C2C")
	controlBorderHover    = s.Hex("#454545")
	selectedSegment       = s.Hex("#373737")
	rowHover              = s.Hex("#1C1C1C")
	rowDetail             = s.Hex("#191919")
	rowDivider            = s.Hex("#303030")
	selectedRow           = s.Hex("#232323")
	textPrimary           = s.Hex("#F6F6F6")
	textSecondary         = s.Hex("#EDEDED")
	textMuted             = s.Hex("#ABABAB")
	textFooter            = s.Hex("#969696")
	stateTextColor        = s.Hex("#D0DAD4")
	successColor          = s.Hex("#37D776")
	dangerColor           = s.Hex("#FF6B6B")
	warningColor          = s.Hex("#E4B85B")
	colorTCP              = s.Hex("#34D97A")
	colorUDP              = s.Hex("#E5B95E")
	tcpBadgeBackground    = s.Hex("#1F3A38")
	udpBadgeBackground    = s.Hex("#352F20")
	iconMuted             = s.Hex("#888888")
	accentSoft            = s.Hex("#232323")
	accentSoftHover       = s.Hex("#2C2C2C")
	accentSoftPressed     = s.Hex("#373737")
)

var (
	dialogBackground     = s.Hex("#202020")
	dialogBorder         = s.Hex("#454545")
	dialogDivider        = s.Hex("#373737")
	dialogText           = s.Hex("#EEEEEE")
	dialogSectionText    = s.Hex("#E9E9E9")
	dialogMutedText      = s.Hex("#A3A3A3")
	dialogLabelText      = s.Hex("#ADADAD")
	dialogButtonSurface  = s.Hex("#282828")
	dialogButtonHover    = s.Hex("#323232")
	dialogButtonPressed  = s.Hex("#3A3A3A")
	dialogPrimarySurface = s.Hex("#DDDDDD")
	dialogPrimaryHover   = s.Hex("#E8E8E8")
	dialogPrimaryPressed = s.Hex("#C9C9C9")
	dialogPrimaryText    = s.Hex("#202020")
	dialogSwitchTrackOn  = s.Hex("#C4C4C4")
	dialogSwitchTrackOff = s.Hex("#454545")
	dialogSwitchKnobOn   = s.Hex("#242424")
	dialogSwitchKnobOff  = s.Hex("#ADADAD")
)

func appTheme() *ui.Theme {
	theme := ui.DarkTheme()
	theme.Background = appBackground
	theme.Surface = controlBackground
	theme.SurfaceHover = controlHover
	theme.SurfacePressed = selectedSegment
	theme.Border = controlBorder
	theme.BorderStrong = windowBorder
	theme.Text = textPrimary
	theme.TextMuted = textMuted
	theme.Accent = s.Hex("#4A4A4A")
	theme.AccentHover = s.Hex("#5A5A5A")
	theme.AccentPressed = s.Hex("#666666")
	theme.AccentText = textPrimary
	theme.InactiveAccent = selectedSegment
	theme.Danger = dangerColor
	theme.Warning = warningColor
	theme.Success = successColor
	theme.Selection = s.RGBA(120, 120, 120, 0.34)
	theme.Focus = s.RGBA(130, 130, 130, 0.65)
	theme.Scrollbar = s.Hex("#4A4A4A")
	theme.Radius = 7
	return theme
}

var (
	rootStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Direction(s.Vertical),
		s.Background(appBackground),
		s.TextColor(textPrimary),
		s.FontSize(13),
		s.Radius(16),
		s.Overflow(s.Clip),
	)

	titleBarStyle = s.Of(
		s.Width(s.Fill),
		s.Height(45),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Padding(0, 16),
		s.Background(chromeBackground),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(rowDivider),
	)
	titleSettingsButtonStyle = s.Of(
		s.Width(28),
		s.Height(28),
		s.Padding(0),
		s.Radius(6),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(textMuted),
		s.Hover(s.Background(subtleSurface), s.TextColor(textPrimary)),
		s.Pressed(s.Background(selectedSegment)),
	)

	filterBarStyle = s.Of(
		s.Width(s.Fill),
		s.Height(63),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(20),
		s.Padding(0, 24),
		s.Background(appBackground),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(rowDivider),
	)
	filterGroupRowStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(20),
		s.NoShrink(true),
	)
	filterGroupStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(9),
		s.NoShrink(true),
	)
	filterCaptionStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(18),
		s.TextColor(textMuted),
		s.NoWrap(true),
	)
	segmentedGroupStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Height(32),
		s.Padding(3),
		s.Gap(2),
		s.Radius(7),
		s.Background(controlBackground),
		s.BorderWidth(1),
		s.BorderColor(controlBorder),
		s.NoShrink(true),
	)
	segmentItemStyle = s.Of(
		s.Height(26),
		s.Padding(0),
		s.Radius(5),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.TextColor(textMuted),
		s.FontSize(12),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(18),
		s.NoShrink(true),
		s.Hover(s.Background(controlHover), s.TextColor(textSecondary)),
		s.Pressed(s.Background(selectedSegment)),
		s.Checked(
			s.Background(selectedSegment),
			s.TextColor(textPrimary),
			s.FontWeight(s.Medium),
		),
	)
	searchFieldStyle = s.Of(
		s.Width(320),
		s.MinWidth(320),
		s.Height(32),
		s.MinHeight(32),
		s.Padding(0, 10, 0, 34),
		s.Radius(7),
		s.Background(controlBackground),
		s.BorderWidth(1),
		s.BorderColor(controlBorder),
		s.TextColor(textPrimary),
		s.PlaceholderColor(textMuted),
		s.FontSize(12),
		s.FixedLineHeight(18),
		s.Hover(s.BorderColor(controlBorderHover)),
		s.Focused(s.BorderColor(s.Hex("#555555"))),
		s.NoShrink(true),
	)

	tableContainerStyle = s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.Height(0),
		s.MinHeight(0),
		s.Background(appBackground),
		s.Overflow(s.Clip),
	)
	tableHeaderStyle = s.Of(
		s.Width(s.Fill),
		s.Height(35),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Padding(0, 24),
		s.Background(tableHeaderBackground),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(rowDivider),
	)
	tableHeaderTextStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(18),
		s.TextColor(textMuted),
		s.SingleLine(true),
		s.NoWrap(true),
	)
	tableHeaderStartStyle  = s.Of(tableHeaderTextStyle, s.TextAlign(s.Start))
	tableHeaderCenterStyle = s.Of(tableHeaderTextStyle, s.TextAlign(s.Center))
	tableHeaderEndStyle    = s.Of(tableHeaderTextStyle, s.TextAlign(s.End))
	tableRowStyle          = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Padding(0, 24),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(rowDivider),
	)
	tableListRowStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Hover(s.Background(rowHover)),
	)
	tableListStyle = s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.Height(0),
	)

	columnPID      = s.Of(s.Width(88), s.MinWidth(88), s.NoShrink(true))
	columnProcess  = s.Of(s.Width(160), s.MinWidth(160), s.NoShrink(true))
	columnProject  = s.Of(s.Grow(1), s.MinWidth(0))
	columnProtocol = s.Of(s.Width(96), s.MinWidth(96), s.NoShrink(true))
	columnAddress  = s.Of(s.Width(144), s.MinWidth(144), s.NoShrink(true))
	columnPort     = s.Of(s.Width(92), s.MinWidth(92), s.NoShrink(true))
	columnState    = s.Of(s.Width(80), s.MinWidth(80), s.NoShrink(true))
	columnActions  = s.Of(s.Width(52), s.MinWidth(52), s.NoShrink(true))

	pidTextStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(13),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(20),
		s.TextColor(textSecondary),
		s.SingleLine(true),
		s.NoWrap(true),
	)
	pidDetailTextStyle = s.Of(
		pidTextStyle,
		s.TextColor(textMuted),
	)
	processNameStyle = s.Of(
		s.FontSize(14),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(20),
		s.TextColor(textPrimary),
		s.SingleLine(true),
		s.NoWrap(true),
	)
	processDetailNameStyle = s.Of(
		processNameStyle,
		s.TextColor(textSecondary),
	)
	portTextStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(20),
		s.TextColor(textPrimary),
		s.SingleLine(true),
		s.NoWrap(true),
	)
	addressStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(12),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(18),
		s.TextColor(textMuted),
		s.SingleLine(true),
		s.NoWrap(true),
	)
	protocolBadgeStyle = s.Of(
		s.Width(40),
		s.Height(22),
		s.Radius(5),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	)
	protocolBadgeTextStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(16),
		s.NoWrap(true),
	)
	protocolMultiTextStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(11),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(16),
		s.TextColor(textMuted),
		s.SingleLine(true),
		s.NoWrap(true),
	)
	stateTextStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(16),
		s.TextColor(stateTextColor),
		s.SingleLine(true),
		s.NoWrap(true),
	)
	stateDotStyle = s.Of(
		s.Width(6),
		s.Height(6),
		s.MinWidth(6),
		s.Radius(3),
		s.NoShrink(true),
	)

	disclosureButtonStyle = s.Of(
		s.Width(16),
		s.Height(16),
		s.Padding(0),
		s.Radius(4),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Hover(s.Background(subtleSurfaceHover)),
		s.Pressed(s.Background(selectedSegment)),
	)
	rowActionsStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(6),
	)
	rowActionButtonStyle = s.Of(
		s.Width(27),
		s.Height(27),
		s.Padding(0),
		s.Radius(5),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(iconMuted),
		s.Hover(
			s.Background(subtleSurfaceHover),
			s.TextColor(textPrimary),
		),
		s.Pressed(s.Background(selectedSegment)),
	)
	rowDangerButtonStyle = s.Of(
		rowActionButtonStyle,
		s.Hover(
			s.Background(dangerColor.Alpha(0.12)),
			s.TextColor(dangerColor),
		),
		s.Pressed(s.Background(dangerColor.Alpha(0.18))),
	)
	pathHoverActionsStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(4),
		s.NoShrink(true),
		s.Opacity(0),
		s.GroupHover(s.Opacity(1)),
		s.GroupFocusWithin(s.Opacity(1)),
	)
	pathHoverButtonStyle = s.Of(
		s.Width(24),
		s.Height(24),
		s.Padding(0),
		s.Radius(4),
		s.Background(selectedSegment),
		s.BorderWidth(1),
		s.BorderColor(windowBorder),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(textSecondary),
		s.Hover(
			s.Background(s.Hex("#414141")),
			s.TextColor(textPrimary),
		),
		s.Pressed(s.Background(s.Hex("#4A4A4A"))),
	)
	pathTextButtonStyle = s.Of(
		s.Shrink(1),
		s.MinWidth(0),
		s.Height(24),
		s.Padding(0),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.TextColor(textMuted),
		s.Overflow(s.Clip),
		s.Hover(
			s.Background(s.Transparent),
			s.BorderColor(s.Transparent),
			s.TextColor(textMuted),
		),
		s.Pressed(
			s.Background(s.Transparent),
			s.BorderColor(s.Transparent),
			s.TextColor(textMuted),
		),
	)
	projectPathTextStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(12),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(18),
		s.SingleLine(true),
		s.NoWrap(true),
	)

	statusBarStyle = s.Of(
		s.Width(s.Fill),
		s.Height(43),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Padding(0, 24),
		s.Background(chromeBackground),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(rowDivider),
	)
	footerStatsStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(14),
		s.NoShrink(true),
	)
	footerStatStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(5),
		s.NoShrink(true),
	)
	footerStatLabelStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(18),
		s.TextColor(textFooter),
		s.NoWrap(true),
	)
	footerStatValueStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(18),
		s.TextColor(textSecondary),
		s.NoWrap(true),
	)
	footerMonitorStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(12),
		s.NoShrink(true),
	)
	footerMonitorTextStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(18),
		s.TextColor(textFooter),
		s.NoWrap(true),
	)
	footerTimeStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(12),
		s.FontWeight(s.Regular),
		s.FixedLineHeight(18),
		s.TextColor(textMuted),
		s.NoWrap(true),
	)
	footerDividerStyle = s.Of(
		s.Width(1),
		s.Height(12),
		s.Background(rowDivider),
		s.NoShrink(true),
	)
	footerRefreshButtonStyle = s.Of(
		s.Width(26),
		s.Height(26),
		s.Padding(0),
		s.Radius(5),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(iconMuted),
		s.Hover(s.Background(subtleSurfaceHover), s.TextColor(textPrimary)),
		s.Pressed(s.Background(selectedSegment)),
		s.NoShrink(true),
	)

	smallIconButton = s.Of(
		s.Width(28),
		s.Height(28),
		s.Padding(0),
		s.Radius(6),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Hover(s.Background(subtleSurfaceHover)),
		s.Pressed(s.Background(selectedSegment)),
	)
	pathButtonStyle = s.Of(
		s.Padding(3, 5),
		s.Radius(6),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(5),
		s.MinWidth(0),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(textSecondary),
		s.Hover(
			s.Background(subtleSurface),
			s.TextColor(textPrimary),
		),
		s.Pressed(s.Background(selectedSegment)),
	)
	compactPathButtonStyle = s.Of(
		pathButtonStyle,
		s.Background(controlBackground),
		s.TextColor(textSecondary),
		s.Hover(
			s.Background(controlHover),
			s.TextColor(textPrimary),
		),
		s.Pressed(s.Background(selectedSegment)),
	)

	emptyStateStyle = s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(9),
		s.Padding(28),
	)
	emptyIconWrapStyle = s.Of(
		s.Width(52),
		s.Height(52),
		s.Radius(14),
		s.Background(controlBackground),
		s.BorderWidth(1),
		s.BorderColor(controlBorder),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	emptyTitleStyle = s.Of(
		s.FontSize(14),
		s.FontWeight(s.Medium),
		s.TextColor(textPrimary),
		s.TextAlign(s.Center),
	)
	emptyDescriptionStyle = s.Of(
		s.MaxWidth(420),
		s.FontSize(12),
		s.TextColor(textMuted),
		s.TextAlign(s.Center),
		s.LineHeight(1.45),
	)

	dialogPanelStyle = s.Of(
		s.Width(448),
		s.MinWidth(448),
		s.MaxWidth(448),
		s.Padding(0),
		s.Gap(0),
		s.Radius(14),
		s.Background(dialogBackground),
		s.BorderWidth(0),
		s.Shadow(
			s.BoxShadow{Y: 12, Blur: 32, Color: s.RGBA(0, 0, 0, 0.42)},
		),
	)
	dialogHeaderStyle = s.Of(
		s.Width(s.Fill),
		s.Height(56),
		s.Padding(0, 24),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
	)
	dialogTitleStyle = s.Of(
		s.FontSize(16),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(22),
		s.TextColor(dialogText),
		s.NoWrap(true),
	)
	dialogCloseButtonStyle = s.Of(
		s.Width(28),
		s.Height(28),
		s.Padding(0),
		s.Radius(6),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Hover(s.Background(dialogButtonHover)),
		s.Pressed(s.Background(dialogButtonPressed)),
	)
	dialogDividerStyle = s.Of(
		s.Width(s.Fill),
		s.Height(1),
		s.Background(dialogDivider),
	)
	dialogFooterStyle = s.Of(
		s.Width(s.Fill),
		s.Height(56),
		s.Padding(0, 24),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.End),
	)
	dialogPrimaryButtonStyle = s.Of(
		s.Height(32),
		s.MinWidth(58),
		s.Padding(0, 16),
		s.Radius(8),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(6),
		s.Background(dialogPrimarySurface),
		s.BorderWidth(0),
		s.TextColor(dialogPrimaryText),
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.FixedLineHeight(20),
		s.Hover(s.Background(dialogPrimaryHover)),
		s.Pressed(s.Background(dialogPrimaryPressed)),
	)

	trayRootStyle = s.Of(
		s.Width(s.Fill),
		s.Background(chromeBackground),
		s.TextColor(textPrimary),
		s.FontSize(13),
	)
	trayHeaderStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(10),
		s.Padding(13, 16),
		s.Background(chromeBackground),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(rowDivider),
	)
	trayTitleStyle = s.Of(
		s.FontSize(15),
		s.FontWeight(s.Semibold),
	)
	traySubtitleStyle = s.Of(
		s.FontSize(11),
		s.TextColor(textMuted),
	)
	trayRowStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 16),
		s.Gap(6),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(rowDivider),
	)
	trayPrimaryRowStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
	)
	trayProcessStyle = s.Of(
		s.Grow(1),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(7),
		s.MinWidth(0),
		s.Overflow(s.Clip),
	)
	trayPortStyle = s.Of(
		s.Width(52),
		s.FontSize(17),
		s.FontWeight(s.Semibold),
		s.NoWrap(true),
	)
	trayPathRowStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
	)
	trayListStyle = s.Of(s.Width(s.Fill))
	trayMoreStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(10, 16),
		s.Background(controlBackground),
	)
	trayMoreTextStyle = s.Of(
		s.FontSize(11),
		s.TextColor(textMuted),
	)
	trayEmptyStateStyle = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(8),
		s.Padding(30, 20),
	)
)

func protocolColor(protocol string) s.Color {
	switch protocol {
	case string(ProtocolTCP):
		return colorTCP
	case string(ProtocolUDP):
		return colorUDP
	default:
		return textMuted
	}
}

func protocolBadgeBackground(protocol string) s.Color {
	switch protocol {
	case string(ProtocolTCP):
		return tcpBadgeBackground
	case string(ProtocolUDP):
		return udpBadgeBackground
	default:
		return controlBackground
	}
}
