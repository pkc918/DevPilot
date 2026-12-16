package main

import s "github.com/egoist/mygo/style"

var (
	appBackground      = s.LightDark(s.Hex("#f3f5f8"), s.Hex("#0f1115"))
	cardBackground     = s.LightDark(s.Hex("#ffffff"), s.Hex("#181b22"))
	cardBorder         = s.LightDark(s.Hex("#e1e6ee"), s.Hex("#2a303b"))
	subtleSurface      = s.LightDark(s.Hex("#f6f8fb"), s.Hex("#20242d"))
	subtleSurfaceHover = s.LightDark(s.Hex("#edf1f7"), s.Hex("#282e39"))
	rowHover           = s.LightDark(s.Hex("#f4f7fb"), s.Hex("#202630"))
	rowDetail          = s.LightDark(s.Hex("#fafbfd"), s.Hex("#1b1f27"))
	rowDivider         = s.LightDark(s.Hex("#edf0f5"), s.Hex("#282e38"))
	selectedRow        = s.LightDark(s.Hex("#eaf2ff"), s.Hex("#1c3354"))
	accentSoft         = s.LightDark(s.Hex("#eaf2ff"), s.Hex("#1b2c47"))
	accentSoftHover    = s.LightDark(s.Hex("#dce9ff"), s.Hex("#24395c"))
	accentSoftPressed  = s.LightDark(s.Hex("#cfe1ff"), s.Hex("#2b456f"))
	colorTCP           = s.LightDark(s.Hex("#15803d"), s.Hex("#4ade80"))
	colorUDP           = s.LightDark(s.Hex("#b45309"), s.Hex("#fbbf24"))
)

var (
	dialogBackground     = s.LightDark(s.Hex("#ffffff"), s.Hex("#202020"))
	dialogBorder         = s.LightDark(s.Hex("#d6d6d6"), s.Hex("#454545"))
	dialogDivider        = s.LightDark(s.Hex("#e4e4e4"), s.Hex("#373737"))
	dialogText           = s.LightDark(s.Hex("#1f1f1f"), s.Hex("#eeeeee"))
	dialogSectionText    = s.LightDark(s.Hex("#191919"), s.Hex("#e9e9e9"))
	dialogMutedText      = s.LightDark(s.Hex("#757575"), s.Hex("#a3a3a3"))
	dialogLabelText      = s.LightDark(s.Hex("#696969"), s.Hex("#adadad"))
	dialogButtonSurface  = s.LightDark(s.Hex("#f5f5f5"), s.Hex("#282828"))
	dialogButtonHover    = s.LightDark(s.Hex("#ebebeb"), s.Hex("#323232"))
	dialogButtonPressed  = s.LightDark(s.Hex("#e1e1e1"), s.Hex("#3a3a3a"))
	dialogPrimarySurface = s.LightDark(s.Hex("#202020"), s.Hex("#dddddd"))
	dialogPrimaryHover   = s.LightDark(s.Hex("#2d2d2d"), s.Hex("#e8e8e8"))
	dialogPrimaryPressed = s.LightDark(s.Hex("#141414"), s.Hex("#c9c9c9"))
	dialogPrimaryText    = s.LightDark(s.Hex("#ffffff"), s.Hex("#202020"))
	dialogSwitchTrackOn  = s.LightDark(s.Hex("#2b2b2b"), s.Hex("#c4c4c4"))
	dialogSwitchTrackOff = s.LightDark(s.Hex("#d0d0d0"), s.Hex("#454545"))
	dialogSwitchKnobOn   = s.LightDark(s.Hex("#ffffff"), s.Hex("#242424"))
	dialogSwitchKnobOff  = s.LightDark(s.Hex("#8a8a8a"), s.Hex("#adadad"))
)

var (
	rootStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(appBackground),
		s.TextColor(s.Palette.Text),
		s.FontSize(13),
	)

	topBarStyle = s.Of(
		s.Width(s.Fill),
		s.Height(58),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(10),
		s.Background(cardBackground),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(cardBorder),
	)
	searchFieldStyle = s.Of(
		s.Width(300),
		s.Height(34),
		s.Background(subtleSurface),
		s.BorderColor(cardBorder),
	)
	topActionButtonStyle = s.Of(
		s.Height(34),
		s.Padding(0, 11),
		s.Radius(8),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(6),
		s.Background(cardBackground),
		s.BorderWidth(1),
		s.BorderColor(cardBorder),
		s.TextColor(s.Palette.Text),
		s.Hover(
			s.Background(subtleSurface),
			s.BorderColor(s.Palette.Border),
		),
		s.Pressed(s.Background(subtleSurfaceHover)),
	)
	topSettingsButtonStyle = s.Of(
		s.Width(34),
		s.Height(34),
		s.Padding(0),
		s.Radius(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(subtleSurface),
		s.BorderWidth(1),
		s.BorderColor(cardBorder),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(
			s.Background(subtleSurfaceHover),
			s.TextColor(s.Palette.Text),
		),
		s.Pressed(s.Background(selectedRow)),
	)

	contentAreaStyle = s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.Height(0),
		s.MinHeight(0),
		s.Padding(16, 20, 20, 20),
	)
	mainCardStyle = s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.Height(0),
		s.MinHeight(0),
		s.Background(cardBackground),
		s.BorderWidth(1),
		s.BorderColor(cardBorder),
		s.Radius(14),
		s.Shadow(
			s.BoxShadow{Y: 2, Blur: 14, Color: s.RGBA(15, 23, 42, 0.06)},
		),
		s.Overflow(s.Clip),
	)

	heroStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.End),
		s.Justify(s.SpaceBetween),
		s.Gap(18),
		s.Padding(18, 20, 15, 20),
	)
	headingColumnStyle = s.Of(
		s.Gap(4),
		s.MinWidth(0),
	)
	headingTitleStyle = s.Of(
		s.FontSize(22),
		s.FontWeight(s.Bold),
		s.LineHeight(1.15),
		s.NoWrap(true),
	)
	headingSubtitleStyle = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
		s.SingleLine(true),
	)
	filterRowStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.End),
		s.Gap(12),
	)
	filterGroupStyle   = s.Of(s.Gap(5))
	filterCaptionStyle = s.Of(
		s.FontSize(10),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.TextMuted),
		s.LetterSpacing(0.3),
		s.NoWrap(true),
	)
	scopeSegmentStyle = s.Of(
		s.Width(196),
		s.Height(32),
	)
	protocolSegmentStyle = s.Of(
		s.Width(208),
		s.Height(32),
	)

	metricsBarStyle = s.Of(
		s.Width(s.Fill),
		s.Height(44),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(0, 20),
		s.Background(subtleSurface),
		s.BorderWidth(1, 0, 1, 0),
		s.BorderColor(cardBorder),
	)
	statusBadgeStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(6),
		s.Padding(4, 10),
		s.Radius(999),
	)
	statusTitleStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.NoWrap(true),
	)
	statusCountStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.NoWrap(true),
	)
	metricRowStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(5),
	)
	metricLabelStyle = s.Of(
		s.TextColor(s.Palette.TextMuted),
		s.FontSize(11),
		s.NoWrap(true),
	)
	metricValueStyle = s.Of(
		s.FontWeight(s.Semibold),
		s.FontSize(12),
		s.NoWrap(true),
	)
	metricSeparatorStyle = s.Of(
		s.Width(1),
		s.Height(16),
		s.Background(cardBorder),
	)
	diagnosticStyle = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.TextAlign(s.End),
		s.SingleLine(true),
		s.FontSize(11),
		s.TextColor(s.Palette.TextMuted),
	)

	tableHeaderStyle = s.Of(
		s.Width(s.Fill),
		s.Height(38),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(0, 12),
		s.Background(cardBackground),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(cardBorder),
	)
	tableHeaderTextStyle = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
		s.SingleLine(true),
	)
	tableHeaderStartStyle  = s.Of(tableHeaderTextStyle, s.TextAlign(s.Start))
	tableHeaderCenterStyle = s.Of(tableHeaderTextStyle, s.TextAlign(s.Center))
	tableHeaderEndStyle    = s.Of(tableHeaderTextStyle, s.TextAlign(s.End))
	tableRowStyle          = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(0, 12),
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

	columnExpand  = s.Of(s.Width(26), s.MinWidth(26))
	columnPort    = s.Of(s.Width(64), s.MinWidth(64))
	columnProto   = s.Of(s.Width(52), s.MinWidth(52))
	columnProcess = s.Of(s.Grow(1.12), s.MinWidth(104))
	columnProject = s.Of(s.Grow(1), s.MinWidth(118))
	columnPID     = s.Of(s.Width(58), s.MinWidth(58))
	columnAddress = s.Of(s.Grow(0.55), s.MinWidth(82))
	columnState   = s.Of(s.Width(76), s.MinWidth(76))
	columnActions = s.Of(s.Width(68), s.MinWidth(68))

	portTextStyle = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Semibold),
		s.SingleLine(true),
	)
	protocolBadgeStyle = s.Of(
		s.Height(20),
		s.Padding(0, 8),
		s.Radius(999),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	protocolBadgeTextStyle = s.Of(
		s.FontSize(10),
		s.FontWeight(s.Semibold),
		s.NoWrap(true),
	)
	processNameStyle = s.Of(
		s.FontSize(13),
		s.FontWeight(s.Medium),
		s.SingleLine(true),
	)
	processDetailNameStyle = s.Of(
		processNameStyle,
		s.FontWeight(s.Regular),
		s.TextColor(s.Palette.TextMuted),
	)
	pidTextStyle = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.Text),
		s.SingleLine(true),
		s.TextAlign(s.End),
	)
	addressStyle = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
		s.SingleLine(true),
	)
	stateTextStyle = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
		s.SingleLine(true),
	)
	stateDotStyle = s.Of(
		s.Width(7),
		s.Height(7),
		s.MinWidth(7),
		s.Radius(4),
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
		s.Pressed(s.Background(selectedRow)),
	)
	rowActionsStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.End),
		s.Gap(2),
		s.Opacity(0.68),
		s.GroupHover(s.Opacity(1)),
		s.GroupFocusWithin(s.Opacity(1)),
	)
	rowActionButtonStyle = s.Of(
		s.Width(28),
		s.Height(28),
		s.Padding(0),
		s.Radius(6),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(
			s.Background(subtleSurfaceHover),
			s.TextColor(s.Palette.Text),
		),
		s.Pressed(s.Background(selectedRow)),
	)
	rowDangerButtonStyle = s.Of(
		rowActionButtonStyle,
		s.Hover(
			s.Background(s.Palette.Danger.Alpha(0.12)),
			s.TextColor(s.Palette.Danger),
		),
		s.Pressed(s.Background(s.Palette.Danger.Alpha(0.18))),
	)
	pathButtonStyle = s.Of(
		s.Padding(4, 6),
		s.Radius(6),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(5),
		s.MinWidth(0),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(s.Palette.Text),
		s.Hover(
			s.Background(accentSoft),
			s.TextColor(s.Palette.Accent),
		),
		s.Pressed(s.Background(accentSoftHover)),
	)
	compactPathButtonStyle = s.Of(
		pathButtonStyle,
		s.Padding(3, 5),
		s.FontSize(11),
		s.Background(accentSoft),
		s.TextColor(s.Palette.Accent),
		s.Hover(
			s.Background(accentSoftHover),
			s.TextColor(s.Palette.Accent),
		),
		s.Pressed(s.Background(accentSoftPressed)),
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
		s.Width(56),
		s.Height(56),
		s.Radius(16),
		s.Background(subtleSurface),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	emptyTitleStyle = s.Of(
		s.FontSize(15),
		s.FontWeight(s.Semibold),
		s.TextAlign(s.Center),
	)
	emptyDescriptionStyle = s.Of(
		s.MaxWidth(420),
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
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
			s.BoxShadow{Y: 12, Blur: 32, Color: s.RGBA(0, 0, 0, 0.32)},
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
		s.Background(cardBackground),
		s.TextColor(s.Palette.Text),
		s.FontSize(13),
	)
	trayHeaderStyle = s.Of(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(10),
		s.Padding(13, 16),
		s.Background(cardBackground),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(cardBorder),
	)
	trayTitleStyle = s.Of(
		s.FontSize(15),
		s.FontWeight(s.Semibold),
	)
	traySubtitleStyle = s.Of(
		s.FontSize(11),
		s.TextColor(s.Palette.TextMuted),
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
		s.Background(subtleSurface),
	)
	trayMoreTextStyle = s.Of(
		s.FontSize(11),
		s.TextColor(s.Palette.TextMuted),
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
		return s.Palette.TextMuted
	}
}
