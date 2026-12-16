package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type AppDeps struct {
	Scanner       PortScanner
	Platform      Platform
	SettingsStore SettingsStore
	UpdateChecker UpdateChecker
	RunAsync      func(func())
	Now           func() time.Time
}

type UpdateResult struct {
	Checked       bool
	HasUpdate     bool
	LatestVersion string
	ReleaseURL    string
	Message       string
	IsError       bool
}

type AppState struct {
	scanner       PortScanner
	platform      Platform
	settingsStore SettingsStore
	updateChecker UpdateChecker
	runAsync      func(func())
	now           func() time.Time

	ports          *ui.Signal[[]PortUsage]
	scanning       *ui.Signal[bool]
	showActivity   *ui.Signal[bool]
	errorMessage   *ui.Signal[string]
	lastUpdated    *ui.Signal[time.Time]
	diagnostic     *ui.Signal[string]
	rawCount       *ui.Signal[int]
	parsedCount    *ui.Signal[int]
	scope          *ui.Signal[int]
	protocolFilter *ui.Signal[int]
	query          *ui.Signal[string]
	expanded       *ui.Signal[map[int]bool]
	selectedRow    *ui.Signal[string]
	settingsOpen   *ui.Signal[bool]
	autoRefresh    *ui.Signal[bool]
	updateChecking *ui.Signal[bool]
	updateResult   *ui.Signal[UpdateResult]

	uiCtx           *ui.Context
	actions         WindowActions
	timersStarted   bool
	lastScanStarted time.Time
	lastSavedAuto   bool
}

func NewAppState(deps AppDeps) *AppState {
	if deps.Scanner == nil {
		deps.Scanner = newPlatformScanner()
	}
	if deps.Platform == nil {
		deps.Platform = noopPlatform{}
	}
	if deps.UpdateChecker == nil {
		deps.UpdateChecker = NewGitHubUpdateChecker()
	}
	if deps.RunAsync == nil {
		deps.RunAsync = func(fn func()) { go fn() }
	}
	if deps.Now == nil {
		deps.Now = time.Now
	}
	settings := DefaultSettings()
	if deps.SettingsStore != nil {
		if loaded, err := deps.SettingsStore.Load(); err == nil {
			settings = loaded
		}
	}
	state := &AppState{
		scanner:        deps.Scanner,
		platform:       deps.Platform,
		settingsStore:  deps.SettingsStore,
		updateChecker:  deps.UpdateChecker,
		runAsync:       deps.RunAsync,
		now:            deps.Now,
		ports:          ui.NewSignalFunc([]PortUsage(nil), slices.Equal),
		scanning:       ui.NewSignal(false),
		showActivity:   ui.NewSignal(false),
		errorMessage:   ui.NewSignal(""),
		lastUpdated:    ui.NewSignal(time.Time{}),
		diagnostic:     ui.NewSignal("尚未执行扫描"),
		rawCount:       ui.NewSignal(0),
		parsedCount:    ui.NewSignal(0),
		scope:          ui.NewSignal(int(ScopeProject)),
		protocolFilter: ui.NewSignal(0),
		query:          ui.NewSignal(""),
		expanded:       ui.NewSignalFunc(map[int]bool{}, maps.Equal),
		selectedRow:    ui.NewSignal(""),
		settingsOpen:   ui.NewSignal(false),
		autoRefresh:    ui.NewSignal(settings.AutoRefresh),
		updateChecking: ui.NewSignal(false),
		updateResult:   ui.NewSignal(UpdateResult{}),
		lastSavedAuto:  settings.AutoRefresh,
	}
	return state
}

func (a *AppState) SetWindowActions(actions WindowActions) {
	a.actions = actions
}

// AttachUI records the owning window context and starts the shared refresh
// cycle once. Call it from a view while it is being built.
func (a *AppState) AttachUI() *ui.Context {
	current := ui.Current()
	if a.uiCtx == nil {
		a.uiCtx = current
	}
	if !a.timersStarted {
		a.timersStarted = true
		current.After(0, func() {
			a.Refresh(true, 0)
			a.scheduleAutoRefresh()
		})
	}
	return current
}

func (a *AppState) scheduleAutoRefresh() {
	if a.uiCtx == nil {
		return
	}
	a.uiCtx.After(3*time.Second, func() {
		if a.autoRefresh.Peek() {
			a.Refresh(false, 2500*time.Millisecond)
		}
		a.scheduleAutoRefresh()
	})
}

func (a *AppState) Refresh(showActivity bool, minimumInterval time.Duration) {
	if a.scanning.Peek() {
		return
	}
	now := a.now()
	if !showActivity && minimumInterval > 0 && !a.lastScanStarted.IsZero() &&
		now.Sub(a.lastScanStarted) < minimumInterval {
		return
	}
	a.lastScanStarted = now
	a.scanning.Set(true)
	if showActivity {
		a.showActivity.Set(true)
		a.errorMessage.Set("")
	}
	scanner := a.scanner
	a.runAsync(func() {
		result, err := scanner.Scan()
		a.postToUI(func() {
			a.finishScan(result, err, showActivity)
		})
	})
}

func (a *AppState) finishScan(result PortScanResult, err error, showActivity bool) {
	if showActivity {
		a.showActivity.Set(false)
	}
	a.scanning.Set(false)
	if err != nil {
		message := err.Error()
		a.errorMessage.Set(message)
		a.diagnostic.Set(message)
		return
	}
	normalized := NormalizePorts(result.Ports)
	a.ports.Set(normalized)
	a.rawCount.Set(result.RawCount)
	a.parsedCount.Set(len(normalized))
	a.diagnostic.Set(result.Diagnostic)
	a.lastUpdated.Set(a.now())
	a.errorMessage.Set("")
}

func (a *AppState) postToUI(fn func()) {
	if a.uiCtx == nil {
		fn()
		return
	}
	a.uiCtx.Post(fn)
}

func (a *AppState) CloseServices(usages []PortUsage) {
	pids := UniquePIDs(usages)
	if len(pids) == 0 {
		a.showMessage("没有可关闭的进程", true)
		return
	}
	if a.scanning.Peek() {
		return
	}
	a.scanning.Set(true)
	a.showActivity.Set(true)
	a.errorMessage.Set("")
	scanner := a.scanner
	a.runAsync(func() {
		err := scanner.Terminate(pids)
		a.postToUI(func() {
			if err != nil {
				a.scanning.Set(false)
				a.showActivity.Set(false)
				a.errorMessage.Set(err.Error())
				a.diagnostic.Set(err.Error())
				a.showMessage(err.Error(), true)
				return
			}
			pidText := make([]string, len(pids))
			for i, pid := range pids {
				pidText[i] = strconv.Itoa(pid)
			}
			a.showMessage("已关闭 PID "+strings.Join(pidText, ", "), false)
			after := func() {
				a.scanning.Set(false)
				a.showActivity.Set(false)
				a.Refresh(true, 0)
			}
			if a.uiCtx != nil {
				a.uiCtx.After(400*time.Millisecond, after)
			} else {
				after()
			}
		})
	})
}

func (a *AppState) ToggleExpanded(port int) {
	current := a.expanded.Peek()
	next := maps.Clone(current)
	if next == nil {
		next = make(map[int]bool)
	}
	next[port] = !next[port]
	a.expanded.Set(next)
}

func (a *AppState) currentFiltersTracked() PortFilters {
	scope := ScopeProject
	if a.scope.Get() == int(ScopeAll) {
		scope = ScopeAll
	}
	protocol := ""
	switch a.protocolFilter.Get() {
	case 1:
		protocol = string(ProtocolTCP)
	case 2:
		protocol = string(ProtocolUDP)
	}
	return PortFilters{
		Scope:    scope,
		Protocol: protocol,
		Query:    a.query.Get(),
	}
}

func (a *AppState) FilteredPorts() []PortUsage {
	return FilterPorts(a.ports.Get(), a.currentFiltersTracked())
}

func (a *AppState) Rows() []PortRow {
	filtered := a.FilteredPorts()
	return BuildPortRows(filtered, a.expanded.Get())
}

func (a *AppState) Stats() PortStats {
	stats := ComputePortStats(a.ports.Get())
	if a.scope.Get() == int(ScopeProject) {
		stats.Processes = stats.ProjectProcess
	}
	return stats
}

func (a *AppState) ProjectServices() []PortUsage {
	return FilterPorts(a.ports.Get(), PortFilters{Scope: ScopeProject})
}

func (a *AppState) VisibleCount() int {
	return len(a.FilteredPorts())
}

func (a *AppState) StatusTitle() string {
	if a.showActivity.Get() {
		return "正在扫描"
	}
	if a.errorMessage.Get() != "" {
		return "扫描失败"
	}
	return "已列出"
}

func (a *AppState) DiagnosticText() string {
	updated := a.lastUpdated.Get()
	timeText := "尚未刷新"
	if !updated.IsZero() {
		timeText = updated.Format("15:04:05")
	}
	return timeText + " · " + a.diagnostic.Get()
}

func (a *AppState) RawCount() int {
	return a.rawCount.Get()
}

func (a *AppState) ParsedCount() int {
	return a.parsedCount.Get()
}

func (a *AppState) LastUpdatedText() string {
	updated := a.lastUpdated.Get()
	if updated.IsZero() {
		return "尚未刷新"
	}
	return updated.Format("15:04:05")
}

func (a *AppState) TrayTitle() string {
	count := len(a.ProjectServices())
	if count == 0 {
		return "项目服务"
	}
	return fmt.Sprintf("项目服务 %d", count)
}

func (a *AppState) TraySubtitle() string {
	if a.showActivity.Get() {
		return "正在扫描"
	}
	if a.errorMessage.Get() != "" {
		return "扫描失败"
	}
	project := a.ProjectServices()
	if len(project) == 0 {
		return "没有项目端口"
	}
	pids := make(map[int]struct{})
	for _, port := range project {
		if port.PID > 0 {
			pids[port.PID] = struct{}{}
		}
	}
	return fmt.Sprintf("%d 个进程", len(pids))
}

func (a *AppState) EmptyTitle() string {
	if a.errorMessage.Get() != "" {
		return "扫描失败"
	}
	if a.scope.Get() == int(ScopeProject) {
		return "没有找到项目服务端口"
	}
	return "没有找到端口占用"
}

func (a *AppState) EmptyDescription() string {
	if message := a.errorMessage.Get(); message != "" {
		return message
	}
	if query := strings.TrimSpace(a.query.Get()); query != "" {
		return fmt.Sprintf("没有匹配“%s”的端口、进程或项目路径。", query)
	}
	if a.scope.Get() == int(ScopeProject) {
		if a.protocolFilter.Get() == 2 {
			return "项目服务中暂无 UDP 监听端口，可切换到“全部端口”查看。"
		}
		return "当前默认只显示本机开发服务的 TCP 监听端口。"
	}
	return "尝试刷新，或检查应用是否有权限读取本机进程和网络状态。"
}

func (a *AppState) PersistAutoRefresh(value bool) {
	if value == a.lastSavedAuto {
		return
	}
	if a.settingsStore != nil {
		if err := a.settingsStore.Save(Settings{AutoRefresh: value}); err != nil {
			a.showMessage("保存设置失败："+err.Error(), true)
			return
		}
	}
	a.lastSavedAuto = value
}

func (a *AppState) OpenSettings() {
	a.updateResult.Set(UpdateResult{})
	if a.actions.ShowMain != nil {
		a.actions.ShowMain()
	}
	a.settingsOpen.Set(true)
}

func (a *AppState) OpenUpdateCheck() {
	a.OpenSettings()
	a.CheckForUpdates()
}

func (a *AppState) CheckForUpdates() {
	if a.updateChecking.Peek() {
		return
	}
	a.updateChecking.Set(true)
	a.updateResult.Set(UpdateResult{})
	checker := a.updateChecker
	a.runAsync(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		status, err := checker.Check(ctx, AppVersion)
		a.postToUI(func() {
			a.updateChecking.Set(false)
			if err != nil {
				a.updateResult.Set(UpdateResult{
					Checked: true,
					Message: err.Error(),
					IsError: true,
				})
				return
			}
			result := UpdateResult{
				Checked:       true,
				HasUpdate:     status.HasUpdate,
				LatestVersion: status.LatestVersion,
				ReleaseURL:    status.ReleaseURL,
			}
			if status.HasUpdate {
				result.Message = "发现 v" + status.LatestVersion
			} else {
				result.Message = fmt.Sprintf("当前已是最新版本（v%s）", AppVersion)
			}
			a.updateResult.Set(result)
		})
	})
}

func (a *AppState) RevealPath(path string) {
	path = strings.TrimSpace(path)
	if path == "" || path == "-" || strings.Contains(path, " 个目录") {
		return
	}
	a.platform.RevealPath(path)
}

func (a *AppState) CopyPath(path string) {
	path = strings.TrimSpace(path)
	if path == "" || path == "-" || strings.Contains(path, " 个目录") {
		return
	}
	a.platform.CopyText(path)
	a.showMessage("已拷贝项目路径", false)
}

func (a *AppState) OpenReleaseURL(url string) {
	if !IsDevPilotReleaseURL(url) {
		a.showMessage("拒绝打开非 DevPilot GitHub 地址", true)
		return
	}
	if err := a.platform.OpenExternal(url); err != nil {
		a.showMessage("无法打开发布页面："+err.Error(), true)
	}
}

func (a *AppState) showMessage(message string, isError bool) {
	if a.uiCtx == nil {
		return
	}
	if isError {
		a.uiCtx.AddToast(ui.Toast{Title: message, Type: "error"})
		return
	}
	a.uiCtx.Toast(message)
}

func (a *AppState) ExpandedPortsSnapshot() map[int]bool {
	return maps.Clone(a.expanded.Peek())
}

func (a *AppState) SelectedRowSnapshot() string {
	return a.selectedRow.Peek()
}

func (a *AppState) SortedUniqueDirectories(usages []PortUsage) []string {
	dirs := make([]string, 0, len(usages))
	for _, usage := range usages {
		if usage.WorkingDirectory != "" {
			dirs = append(dirs, usage.WorkingDirectory)
		}
	}
	dirs = UniqueStrings(dirs)
	slices.Sort(dirs)
	return dirs
}
