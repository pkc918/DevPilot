package main

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAppStateRefreshFiltersAndExpansion(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{
		Ports:      projectFixture(),
		RawCount:   12,
		Diagnostic: "raw 12 sockets, parsed 4 ports",
	}}
	now := time.Date(2026, 7, 10, 15, 4, 5, 0, time.UTC)
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           func() time.Time { return now },
	})

	state.Refresh(true, 0)
	if state.scanning.Peek() || state.showActivity.Peek() {
		t.Fatalf("scan flags remained active")
	}
	if got := state.ports.Peek(); len(got) != 4 {
		t.Fatalf("ports = %+v", got)
	}
	if got := state.DiagnosticText(); got != "15:04:05 · raw 12 sockets, parsed 4 ports" {
		t.Fatalf("diagnostic = %q", got)
	}
	if got := state.VisibleCount(); got != 3 {
		t.Fatalf("project visible count = %d", got)
	}
	if stats := state.Stats(); stats.TCP != 3 || stats.UDP != 1 || stats.Processes != 3 {
		t.Fatalf("project stats = %+v", stats)
	}

	state.query.Set("5432")
	if got := state.VisibleCount(); got != 2 {
		t.Fatalf("query count = %d", got)
	}
	state.query.Set("")
	state.scope.Set(int(ScopeAll))
	if got := state.VisibleCount(); got != 4 {
		t.Fatalf("all scope count = %d", got)
	}
	if stats := state.Stats(); stats.Processes != 4 {
		t.Fatalf("all scope stats = %+v", stats)
	}

	state.protocolFilter.Set(2)
	if got := state.VisibleCount(); got != 1 {
		t.Fatalf("UDP filter count = %d", got)
	}
	state.protocolFilter.Set(0)
	state.scope.Set(int(ScopeProject))
	if got := len(state.Rows()); got != 2 {
		t.Fatalf("collapsed row count = %d", got)
	}
	state.ToggleExpanded(5432)
	if rows := state.Rows(); len(rows) != 4 || !rows[2].IsDetail || rows[2].PIDText != "200" || !rows[3].IsDetail || rows[3].PIDText != "201" {
		t.Fatalf("expanded rows = %+v", rows)
	}
	state.ToggleExpanded(5432)
	if rows := state.Rows(); len(rows) != 2 {
		t.Fatalf("rows did not collapse: %+v", rows)
	}
}

func TestAppStateRefreshMinimumInterval(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{Diagnostic: "ok"}}
	now := time.Date(2026, 7, 10, 15, 0, 0, 0, time.UTC)
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           func() time.Time { return now },
	})

	state.Refresh(false, 0)
	state.Refresh(false, 2500*time.Millisecond)
	if got := scanner.scanCount(); got != 1 {
		t.Fatalf("minimum interval did not suppress refresh, scans = %d", got)
	}
	now = now.Add(3 * time.Second)
	state.Refresh(false, 2500*time.Millisecond)
	if got := scanner.scanCount(); got != 2 {
		t.Fatalf("refresh after interval did not run, scans = %d", got)
	}
}

func TestAppStateScanErrorPreservesExistingPorts(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "initial"}}
	now := time.Date(2026, 7, 10, 15, 0, 0, 0, time.UTC)
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           func() time.Time { return now },
	})
	state.Refresh(true, 0)
	beforePorts := append([]PortUsage(nil), state.ports.Peek()...)
	beforeUpdated := state.lastUpdated.Peek()

	scanner.setScanErr(errors.New("lsof unavailable"))
	now = now.Add(time.Second)
	state.Refresh(true, 0)

	if state.errorMessage.Peek() != "lsof unavailable" {
		t.Fatalf("error = %q", state.errorMessage.Peek())
	}
	if state.diagnostic.Peek() != "lsof unavailable" {
		t.Fatalf("diagnostic = %q", state.diagnostic.Peek())
	}
	if got := state.ports.Peek(); !reflect.DeepEqual(got, beforePorts) {
		t.Fatalf("ports changed after scan error: %+v", got)
	}
	if !state.lastUpdated.Peek().Equal(beforeUpdated) {
		t.Fatal("lastUpdated changed after scan error")
	}
	if state.StatusTitle() != "扫描失败" {
		t.Fatalf("status title = %q", state.StatusTitle())
	}
}

func TestAppStateCloseServicesDeduplicatesAndRefreshes(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}}
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           func() time.Time { return time.Date(2026, 7, 10, 15, 0, 0, 0, time.UTC) },
	})
	state.Refresh(true, 0)

	state.CloseServices([]PortUsage{{PID: 100}, {PID: 100}, {PID: 0}, {PID: -1}})
	calls := scanner.terminationCalls()
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], []int{100}) {
		t.Fatalf("termination calls = %+v", calls)
	}
	if scanner.scanCount() != 2 {
		t.Fatalf("close did not refresh, scans = %d", scanner.scanCount())
	}
	if state.scanning.Peek() || state.showActivity.Peek() {
		t.Fatal("close flow left scanning active")
	}

	state.CloseServices([]PortUsage{{PID: 200}, {PID: 201}, {PID: 200}})
	calls = scanner.terminationCalls()
	if len(calls) != 2 || !reflect.DeepEqual(calls[1], []int{200, 201}) {
		t.Fatalf("group termination call = %+v", calls)
	}
}

func TestAppStateCloseServicesError(t *testing.T) {
	scanner := &fakeScanner{
		result:       PortScanResult{Ports: projectFixture()},
		terminateErr: errors.New("permission denied"),
	}
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	state.CloseServices([]PortUsage{{PID: 100}})
	if state.errorMessage.Peek() != "permission denied" || state.diagnostic.Peek() != "permission denied" {
		t.Fatalf("error state = %q / %q", state.errorMessage.Peek(), state.diagnostic.Peek())
	}
	if state.scanning.Peek() || state.showActivity.Peek() {
		t.Fatal("failed close left scan flags active")
	}
}

func TestAppStateSettingsAndUpdates(t *testing.T) {
	store := memoryStore(DefaultSettings())
	checker := &fakeUpdateChecker{status: UpdateStatus{
		CurrentVersion: "0.2.0",
		LatestVersion:  "0.3.0",
		HasUpdate:      true,
		ReleaseURL:     "https://github.com/pkc918/DevPilot/releases/tag/v0.3.0",
	}}
	state := NewAppState(AppDeps{
		Scanner:       &fakeScanner{},
		Platform:      &fakePlatform{},
		SettingsStore: store,
		UpdateChecker: checker,
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	showMainCalls := 0
	state.SetWindowActions(WindowActions{ShowMain: func() { showMainCalls++ }})

	state.PersistAutoRefresh(true)
	if len(store.Saves) != 0 {
		t.Fatalf("unchanged setting was saved: %+v", store.Saves)
	}
	state.PersistAutoRefresh(false)
	state.PersistAutoRefresh(false)
	if len(store.Saves) != 1 || store.Saves[0].AutoRefresh {
		t.Fatalf("saved settings = %+v", store.Saves)
	}

	state.OpenSettings()
	if !state.settingsOpen.Peek() || showMainCalls != 1 {
		t.Fatalf("settings did not open: open=%v showMain=%d", state.settingsOpen.Peek(), showMainCalls)
	}
	state.settingsOpen.Set(false)

	state.OpenUpdateCheck()
	result := state.updateResult.Peek()
	if checker.calls != 1 || !result.Checked || !result.HasUpdate || result.LatestVersion != "0.3.0" {
		t.Fatalf("update result = %+v, calls = %d", result, checker.calls)
	}
	if !state.settingsOpen.Peek() || showMainCalls != 2 {
		t.Fatalf("update check did not open settings: %v / %d", state.settingsOpen.Peek(), showMainCalls)
	}

	errorState := NewAppState(AppDeps{
		Scanner:       &fakeScanner{},
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		UpdateChecker: &fakeUpdateChecker{err: errors.New("offline")},
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	errorState.CheckForUpdates()
	result = errorState.updateResult.Peek()
	if !result.Checked || !result.IsError || result.Message != "offline" {
		t.Fatalf("error update result = %+v", result)
	}
}

func TestAppStatePathOperationsAndReleaseURLValidation(t *testing.T) {
	platform := &fakePlatform{}
	state := NewAppState(AppDeps{
		Scanner:       &fakeScanner{},
		Platform:      platform,
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})

	state.CopyPath("/work/site")
	state.CopyPath("-")
	state.RevealPath("/work/site")
	state.RevealPath("")
	state.OpenReleaseURL("https://example.com/download")
	state.OpenReleaseURL("https://github.com/pkc918/DevPilot/releases/tag/v0.2.0")

	revealed, copied, opened := platform.snapshot()
	if !reflect.DeepEqual(revealed, []string{"/work/site"}) {
		t.Fatalf("revealed = %v", revealed)
	}
	if !reflect.DeepEqual(copied, []string{"/work/site"}) {
		t.Fatalf("copied = %v", copied)
	}
	if !reflect.DeepEqual(opened, []string{"https://github.com/pkc918/DevPilot/releases/tag/v0.2.0"}) {
		t.Fatalf("opened = %v", opened)
	}
}

func TestAppStateTraySummariesAndVisibleLimit(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{Ports: manyProjectPorts(10)}}
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	state.Refresh(true, 0)
	if got := state.TrayTitle(); got != "项目服务 10" {
		t.Fatalf("TrayTitle = %q", got)
	}
	if got := state.TraySubtitle(); got != "10 个进程" {
		t.Fatalf("TraySubtitle = %q", got)
	}
	if got := len(state.TrayVisiblePorts()); got != maxTrayServices {
		t.Fatalf("TrayVisiblePorts = %d", got)
	}
}

func TestAutoRefreshCycleUsesUITimers(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}}
	current := time.Date(2026, 7, 10, 15, 0, 0, 0, time.UTC)
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now: func() time.Time {
			current = current.Add(3 * time.Second)
			return current
		},
	})

	tt := ui.NewTester(state.trayView, 420, 420)
	t.Cleanup(tt.Close)
	tt.Frame()
	if got := scanner.scanCount(); got != 1 {
		t.Fatalf("initial scan count = %d", got)
	}

	tt.Advance(3 * time.Second)
	tt.Frame()
	if got := scanner.scanCount(); got != 2 {
		t.Fatalf("auto refresh count = %d", got)
	}

	state.autoRefresh.Set(false)
	tt.Frame()
	tt.Advance(3 * time.Second)
	tt.Frame()
	if got := scanner.scanCount(); got != 2 {
		t.Fatalf("disabled auto refresh scanned, count = %d", got)
	}

	state.autoRefresh.Set(true)
	tt.Frame()
	tt.Advance(3 * time.Second)
	tt.Frame()
	if got := scanner.scanCount(); got != 3 {
		t.Fatalf("re-enabled auto refresh count = %d", got)
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatalf("untracked signal reads: %v", untracked)
	}
}
