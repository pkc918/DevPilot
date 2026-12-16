package main

import (
	"bytes"
	"errors"
	"image/png"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func assertUIClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("signals read outside a binding: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("signal writes inside an owned scope: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
}

func findMenuLabel(menu []string, label string) bool {
	for _, item := range menu {
		if item == label {
			return true
		}
	}
	return false
}

func TestMainViewTableInteractions(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{
		Ports:      projectFixture(),
		RawCount:   8,
		Diagnostic: "raw 8 sockets, parsed 4 ports",
	}}
	platform := &fakePlatform{}
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      platform,
		SettingsStore: memoryStore(DefaultSettings()),
		UpdateChecker: &fakeUpdateChecker{},
		RunAsync:      synchronousRunAsync,
		Now:           func() time.Time { return time.Date(2026, 7, 10, 15, 4, 5, 0, time.UTC) },
	})

	tt := ui.NewTester(state.mainView, 1080, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	for _, text := range []string{
		"PID", "进程", "项目路径", "协议", "地址", "端口", "状态", "操作",
		"3000", "5432", "npm", "brew",
		"已列出", "原始 8 行", "解析 4 个端口", "上次刷新", "15:04:05",
	} {
		if !tt.HasText(text) {
			t.Errorf("missing %q in main window: %q", text, tt.Texts())
		}
	}
	if tt.HasExactText("端口与进程") {
		t.Fatalf("legacy hero title should not be shown: %q", tt.Texts())
	}
	if tt.HasText(AppName) {
		t.Fatalf("main window should not show the app name in the top-left: %q", tt.Texts())
	}
	for _, action := range []string{"拷贝项目路径", "关闭端口服务", "关闭此端口的所有服务"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, action); !ok {
			t.Errorf("missing direct row action %q", action)
		}
	}
	if tt.HasText("mDNSResponder") {
		t.Fatal("project scope showed a non-project service")
	}

	// Expand and collapse a port that has multiple listeners/processes.
	if err := tt.Click("展开该端口的进程"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("200") || !tt.HasText("201") {
		t.Fatalf("detail rows did not appear: %q", tt.Texts())
	}
	if err := tt.Click("折叠该端口的进程"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("200") || tt.HasText("201") {
		t.Fatalf("detail rows remained after collapse: %q", tt.Texts())
	}

	// The path button opens a file manager, and its menu copies the path.
	if err := tt.Click("/work/site"); err != nil {
		t.Fatal(err)
	}
	revealed, copied, _ := platform.snapshot()
	if !reflect.DeepEqual(revealed, []string{"/work/site"}) {
		t.Fatalf("revealed paths = %v", revealed)
	}
	if err := tt.RightClick("/work/site"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	if !findMenuLabel(menu, "拷贝路径") || !findMenuLabel(menu, "在文件管理器中打开") {
		t.Fatalf("path menu = %v", menu)
	}
	if err := tt.ChooseMenuItem("拷贝路径"); err != nil {
		t.Fatal(err)
	}
	_, copied, _ = platform.snapshot()
	if !reflect.DeepEqual(copied, []string{"/work/site"}) {
		t.Fatalf("copied paths = %v", copied)
	}

	// Closing a multi-process port terminates each unique PID and refreshes.
	scanner.setResult(PortScanResult{Ports: []PortUsage{samplePorts()[2], samplePorts()[3]}, Diagnostic: "after close"})
	if err := tt.RightClick("brew"); err != nil {
		t.Fatal(err)
	}
	if !findMenuLabel(tt.Menu(), "关闭此端口的所有服务") {
		t.Fatalf("group row menu = %v", tt.Menu())
	}
	if err := tt.ChooseMenuItem("关闭此端口的所有服务"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	calls := scanner.terminationCalls()
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], []int{200, 201}) {
		t.Fatalf("group termination = %+v", calls)
	}
	if tt.HasText("brew") || tt.HasText("5432") {
		t.Fatalf("closed service still visible: %q", tt.Texts())
	}

	// Closing a single row terminates just that PID.
	scanner.setResult(PortScanResult{Ports: []PortUsage{samplePorts()[3]}, Diagnostic: "node closed"})
	if err := tt.RightClick("npm"); err != nil {
		t.Fatal(err)
	}
	if !findMenuLabel(tt.Menu(), "关闭端口服务") {
		t.Fatalf("single row menu = %v", tt.Menu())
	}
	if err := tt.ChooseMenuItem("关闭端口服务"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	calls = scanner.terminationCalls()
	if len(calls) != 2 || !reflect.DeepEqual(calls[1], []int{100}) {
		t.Fatalf("single termination = %+v", calls)
	}

	// Manual refresh picks up a fresh scan.
	scanner.setResult(PortScanResult{
		Ports: []PortUsage{{
			ID: "tcp-7777-999-127.0.0.1", Command: "go", PID: 999, User: "dev",
			Protocol: ProtocolTCP, Address: "127.0.0.1", Port: 7777, State: "LISTEN",
			ExecutablePath: "/usr/local/go/bin/go", WorkingDirectory: "/work/new-api",
			IsProjectService: true,
		}},
		Diagnostic: "refreshed",
	})
	if err := tt.Click("刷新"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("7777") || !tt.HasText("go") || !tt.HasText("/work/new-api") {
		t.Fatalf("refresh did not update the table: %q", tt.Texts())
	}

	// Cmd/Ctrl+R triggers the same manual refresh as the toolbar button.
	scansBeforeShortcut := scanner.scanCount()
	scanner.setResult(PortScanResult{
		Ports: []PortUsage{{
			ID: "tcp-8080-1000-127.0.0.1", Command: "python", PID: 1000, User: "dev",
			Protocol: ProtocolTCP, Address: "127.0.0.1", Port: 8080, State: "LISTEN",
			ExecutablePath: "/usr/bin/python3", WorkingDirectory: "/work/api-v2",
			IsProjectService: true,
		}},
		Diagnostic: "shortcut refresh",
	})
	tt.Key(ui.Cmd, ui.KeyR)
	tt.Frame()
	if scanner.scanCount() != scansBeforeShortcut+1 || !tt.HasText("8080") || !tt.HasText("python") {
		t.Fatalf("keyboard refresh failed: scans=%d texts=%q", scanner.scanCount(), tt.Texts())
	}

	assertUIClean(t, tt)
}

func TestMainViewFiltersSearchAndEmptyStates(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}}
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	tt := ui.NewTester(state.mainView, 1080, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("全部端口"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("mDNSResponder") || !tt.HasText("53") {
		t.Fatalf("all-scope view missing UDP row: %q", tt.Texts())
	}

	if err := tt.Click("UDP"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("mDNSResponder") || tt.HasText("3000") || tt.HasText("brew") {
		t.Fatalf("UDP filter did not narrow rows: %q", tt.Texts())
	}

	if err := tt.Click("TCP"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("mDNSResponder") || !tt.HasText("3000") || !tt.HasText("brew") {
		t.Fatalf("TCP filter did not narrow rows: %q", tt.Texts())
	}

	if err := tt.Click("全部"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("搜索端口与进程"); err != nil {
		t.Fatal(err)
	}
	tt.Type("5432")
	if tt.HasText("npm") || tt.HasText("3000") || !tt.HasText("brew") {
		t.Fatalf("search query did not filter rows: %q", tt.Texts())
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.HasText("npm") || !tt.HasText("3000") {
		t.Fatalf("Escape did not clear search: %q", tt.Texts())
	}

	tt.Type("does-not-exist")
	if !tt.HasText("没有找到端口占用") {
		t.Fatalf("missing empty state for unmatched search: %q", tt.Texts())
	}
	assertUIClean(t, tt)

	t.Run("scan error", func(t *testing.T) {
		errScanner := &fakeScanner{scanErr: errors.New("权限不足")}
		errState := NewAppState(AppDeps{
			Scanner:       errScanner,
			Platform:      &fakePlatform{},
			SettingsStore: memoryStore(DefaultSettings()),
			RunAsync:      synchronousRunAsync,
			Now:           time.Now,
		})
		tt := ui.NewTester(errState.mainView, 1080, 700)
		t.Cleanup(tt.Close)
		tt.Frame()
		if !tt.HasText("扫描失败") || !tt.HasText("权限不足") {
			t.Fatalf("error state missing: %q", tt.Texts())
		}
		assertUIClean(t, tt)
	})

	t.Run("empty project scope", func(t *testing.T) {
		emptyState := NewAppState(AppDeps{
			Scanner:       &fakeScanner{result: PortScanResult{Ports: []PortUsage{samplePorts()[3]}, Diagnostic: "none"}},
			Platform:      &fakePlatform{},
			SettingsStore: memoryStore(DefaultSettings()),
			RunAsync:      synchronousRunAsync,
			Now:           time.Now,
		})
		tt := ui.NewTester(emptyState.mainView, 1080, 700)
		t.Cleanup(tt.Close)
		tt.Frame()
		if !tt.HasText("没有找到项目服务端口") {
			t.Fatalf("empty project state missing: %q", tt.Texts())
		}
		assertUIClean(t, tt)
	})
}

func TestMainViewSegmentControlsStayInsideTheirGroups(t *testing.T) {
	state := NewAppState(AppDeps{
		Scanner:       &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}},
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	tt := ui.NewTester(state.mainView, 820, 640)
	t.Cleanup(tt.Close)
	tt.Frame()

	groups := []struct {
		name     string
		children []string
	}{
		{name: "范围", children: []string{"项目服务", "全部端口"}},
		{name: "协议", children: []string{"全部", "TCP", "UDP"}},
	}
	for _, group := range groups {
		box, ok := tt.AccessByRole(ui.RoleRadioGroup, group.name)
		if !ok {
			t.Fatalf("radio group %q not found", group.name)
		}
		for _, child := range group.children {
			info, ok := tt.AccessByRole(ui.RoleRadio, child)
			if !ok {
				t.Fatalf("radio button %q not found", child)
			}
			const tolerance = 0.5
			if info.Bounds.X < box.Bounds.X-tolerance ||
				info.Bounds.X+info.Bounds.W > box.Bounds.X+box.Bounds.W+tolerance ||
				info.Bounds.Y < box.Bounds.Y-tolerance ||
				info.Bounds.Y+info.Bounds.H > box.Bounds.Y+box.Bounds.H+tolerance {
				t.Errorf("%s segment %q overflows group: segment=%+v group=%+v", group.name, child, info.Bounds, box.Bounds)
			}
		}
	}
	assertUIClean(t, tt)
}

func TestMainViewUDPProjectEmptyStateExplainsTheActiveFilter(t *testing.T) {
	state := NewAppState(AppDeps{
		Scanner:       &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}},
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	tt := ui.NewTester(state.mainView, 1080, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("UDP"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("项目服务中暂无 UDP 监听端口") {
		t.Fatalf("UDP project empty state did not explain the filter: %q", tt.Texts())
	}
	if err := tt.Click("全部端口"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("mDNSResponder") || !tt.HasText("53") {
		t.Fatalf("all-scope UDP view did not show the UDP listener: %q", tt.Texts())
	}
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton && info.Name == "拷贝项目路径" {
			t.Fatalf("non-project UDP row exposed a project path action: %+v", info.Bounds)
		}
	}
	assertUIClean(t, tt)
}

func TestMainViewKeyboardSearchAndDirectRowActions(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}}
	platform := &fakePlatform{}
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      platform,
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	tt := ui.NewTester(state.mainView, 1080, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyF)
	if !tt.Focused("搜索端口与进程") {
		t.Fatal("Cmd/Ctrl+F did not focus the search field")
	}
	tt.Type("5432")
	if !tt.HasText("brew") || tt.HasText("npm") || tt.HasText("3000") {
		t.Fatalf("keyboard search did not filter rows: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.HasText("npm") || !tt.HasText("brew") {
		t.Fatalf("Escape did not clear keyboard search: %q", tt.Texts())
	}

	if err := tt.Click("拷贝项目路径"); err != nil {
		t.Fatal(err)
	}
	_, copied, _ := platform.snapshot()
	if !reflect.DeepEqual(copied, []string{"/work/site"}) {
		t.Fatalf("direct copy action copied = %v", copied)
	}

	scanner.setResult(PortScanResult{Ports: []PortUsage{samplePorts()[2]}, Diagnostic: "after direct close"})
	if err := tt.Click("关闭此端口的所有服务"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	calls := scanner.terminationCalls()
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], []int{200, 201}) {
		t.Fatalf("direct group close terminated = %+v", calls)
	}

	scanner.setResult(PortScanResult{Ports: []PortUsage{}, Diagnostic: "closed"})
	if err := tt.Click("关闭端口服务"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	calls = scanner.terminationCalls()
	if len(calls) != 2 || !reflect.DeepEqual(calls[1], []int{100}) {
		t.Fatalf("direct single close terminated = %+v", calls)
	}
	assertUIClean(t, tt)
}

func TestMainViewSettingsUpdateAndPersistence(t *testing.T) {
	store := memoryStore(DefaultSettings())
	platform := &fakePlatform{}
	checker := &fakeUpdateChecker{status: UpdateStatus{
		CurrentVersion: AppVersion,
		LatestVersion:  "0.3.0",
		HasUpdate:      true,
		ReleaseURL:     "https://github.com/pkc918/DevPilot/releases/tag/v0.3.0",
	}}
	state := NewAppState(AppDeps{
		Scanner:       &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}},
		Platform:      platform,
		SettingsStore: store,
		UpdateChecker: checker,
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	tt := ui.NewTester(state.mainView, 1080, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("版本、设置与更新"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasExactText("设置") {
		t.Errorf("settings dialog missing title: %q", tt.Texts())
	}
	for _, text := range []string{"自动刷新端口状态", "v0.2.4", "Build 39", "检查新版本"} {
		if !tt.HasText(text) {
			t.Errorf("settings dialog missing %q: %q", text, tt.Texts())
		}
	}

	if err := tt.Click("自动刷新端口状态"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.autoRefresh.Peek() {
		t.Fatal("switch did not turn off auto refresh")
	}
	if len(store.Saves) != 1 || store.Saves[0].AutoRefresh {
		t.Fatalf("auto refresh was not persisted: %+v", store.Saves)
	}

	if err := tt.Click("检查新版本"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if checker.calls != 1 {
		t.Fatalf("update checker calls = %d", checker.calls)
	}
	if !tt.HasText("发现 v0.3.0") || !tt.HasText("打开下载页") {
		t.Fatalf("update result missing: %q", tt.Texts())
	}
	if err := tt.Click("打开下载页"); err != nil {
		t.Fatal(err)
	}
	_, _, opened := platform.snapshot()
	if !reflect.DeepEqual(opened, []string{"https://github.com/pkc918/DevPilot/releases/tag/v0.3.0"}) {
		t.Fatalf("opened URLs = %v", opened)
	}

	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.settingsOpen.Peek() {
		t.Fatal("dialog did not close")
	}
	if tt.HasText("自动刷新端口状态") {
		t.Fatalf("dialog remained visible: %q", tt.Texts())
	}
	assertUIClean(t, tt)
}

func TestSettingsDialogLatestVersionAndErrorStates(t *testing.T) {
	tests := []struct {
		name       string
		checker    *fakeUpdateChecker
		wantText   string
		wantButton bool
	}{
		{
			name: "latest",
			checker: &fakeUpdateChecker{status: UpdateStatus{
				CurrentVersion: AppVersion,
				LatestVersion:  AppVersion,
			}},
			wantText: "当前已是最新版本（v0.2.4）",
		},
		{
			name:     "error",
			checker:  &fakeUpdateChecker{err: errors.New("网络不可用")},
			wantText: "网络不可用",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := NewAppState(AppDeps{
				Scanner:       &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}},
				Platform:      &fakePlatform{},
				SettingsStore: memoryStore(DefaultSettings()),
				UpdateChecker: tc.checker,
				RunAsync:      synchronousRunAsync,
				Now:           time.Now,
			})
			tt := ui.NewTester(state.mainView, 1080, 700)
			t.Cleanup(tt.Close)
			tt.Frame()
			if err := tt.Click("版本、设置与更新"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("检查新版本"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText(tc.wantText) {
				t.Fatalf("missing update result %q: %q", tc.wantText, tt.Texts())
			}
			if tt.HasText("打开下载页") != tc.wantButton {
				t.Fatalf("download button visibility = %v", tt.HasText("打开下载页"))
			}
			assertUIClean(t, tt)
		})
	}
}

func TestTrayViewServicesAndActions(t *testing.T) {
	scanner := &fakeScanner{result: PortScanResult{Ports: manyProjectPorts(10), Diagnostic: "ok"}}
	platform := &fakePlatform{}
	state := NewAppState(AppDeps{
		Scanner:       scanner,
		Platform:      platform,
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	showMainCalls := 0
	state.SetWindowActions(WindowActions{ShowMain: func() { showMainCalls++ }})

	tt := ui.NewTester(state.trayView, 420, 700)
	t.Cleanup(tt.Close)
	tt.Frame()

	for _, text := range []string{"项目服务 10", "10 个进程", "3000", "还有 2 个项目端口"} {
		if !tt.HasText(text) {
			t.Errorf("tray missing %q: %q", text, tt.Texts())
		}
	}
	if rect, ok := tt.Find("还有 2 个项目端口"); !ok || rect.Y+rect.H > 700 {
		t.Fatalf("tray footer outside fitted content bounds: %+v, found=%v", rect, ok)
	}
	if err := tt.Click("打开主窗口"); err != nil {
		t.Fatal(err)
	}
	if showMainCalls != 1 {
		t.Fatalf("ShowMain calls = %d", showMainCalls)
	}

	if err := tt.Click("刷新"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if scanner.scanCount() != 2 {
		t.Fatalf("tray refresh scan count = %d", scanner.scanCount())
	}

	if err := tt.Click(".../project-0"); err != nil {
		t.Fatal(err)
	}
	revealed, _, _ := platform.snapshot()
	if !reflect.DeepEqual(revealed, []string{"/work/project-0"}) {
		t.Fatalf("revealed tray path = %v", revealed)
	}
	if err := tt.RightClick(".../project-0"); err != nil {
		t.Fatal(err)
	}
	if !findMenuLabel(tt.Menu(), "拷贝路径") {
		t.Fatalf("tray path menu = %v", tt.Menu())
	}
	if err := tt.ChooseMenuItem("拷贝路径"); err != nil {
		t.Fatal(err)
	}
	_, copied, _ := platform.snapshot()
	if !reflect.DeepEqual(copied, []string{"/work/project-0"}) {
		t.Fatalf("copied tray path = %v", copied)
	}

	if err := tt.RightClick("3000"); err != nil {
		t.Fatal(err)
	}
	if !findMenuLabel(tt.Menu(), "关闭端口服务") {
		t.Fatalf("tray row menu = %v", tt.Menu())
	}
	if err := tt.ChooseMenuItem("关闭端口服务"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	calls := scanner.terminationCalls()
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], []int{100}) {
		t.Fatalf("tray termination = %+v", calls)
	}
	assertUIClean(t, tt)
}

func TestTrayEmptyAndErrorStates(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		state := NewAppState(AppDeps{
			Scanner:       &fakeScanner{result: PortScanResult{Diagnostic: "none"}},
			Platform:      &fakePlatform{},
			SettingsStore: memoryStore(DefaultSettings()),
			RunAsync:      synchronousRunAsync,
			Now:           time.Now,
		})
		tt := ui.NewTester(state.trayView, 420, 420)
		t.Cleanup(tt.Close)
		tt.Frame()
		if !tt.HasText("没有项目端口") || !tt.HasText("当前没有本机项目服务监听端口") {
			t.Fatalf("empty tray state missing: %q", tt.Texts())
		}
		assertUIClean(t, tt)
	})

	t.Run("error", func(t *testing.T) {
		state := NewAppState(AppDeps{
			Scanner:       &fakeScanner{scanErr: errors.New("扫描权限不足")},
			Platform:      &fakePlatform{},
			SettingsStore: memoryStore(DefaultSettings()),
			RunAsync:      synchronousRunAsync,
			Now:           time.Now,
		})
		tt := ui.NewTester(state.trayView, 420, 420)
		t.Cleanup(tt.Close)
		tt.Frame()
		if !tt.HasText("扫描失败") || !tt.HasText("扫描权限不足") {
			t.Fatalf("error tray state missing: %q", tt.Texts())
		}
		assertUIClean(t, tt)
	})
}

func TestMainViewFitsMinimumWindowWidth(t *testing.T) {
	state := NewAppState(AppDeps{
		Scanner:       &fakeScanner{result: PortScanResult{Ports: projectFixture(), Diagnostic: "ok"}},
		Platform:      &fakePlatform{},
		SettingsStore: memoryStore(DefaultSettings()),
		RunAsync:      synchronousRunAsync,
		Now:           time.Now,
	})
	tt := ui.NewTester(state.mainView, 820, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	for _, label := range []string{"PID", "进程", "项目路径", "协议", "地址", "端口", "状态", "操作"} {
		rect, ok := tt.Find(label)
		if !ok {
			t.Fatalf("header %q not found", label)
		}
		if rect.X < 0 || rect.X+rect.W > 820 || rect.Y < 0 || rect.Y+rect.H > 640 {
			t.Errorf("header %q outside workspace: %+v", label, rect)
		}
	}
	tt.Resize(820, 640)
	if len(tt.Texts()) == 0 {
		t.Fatal("minimum-size view rendered no text")
	}
	if err := tt.Click("版本、设置与更新"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	rect, ok := tt.Find("设置")
	if !ok || rect.X < 0 || rect.X+rect.W > 820 || rect.Y < 0 || rect.Y+rect.H > 640 {
		t.Fatalf("settings dialog outside minimum window: %+v, found=%v", rect, ok)
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	assertUIClean(t, tt)
}

func TestTrayIconAsset(t *testing.T) {
	data := trayIconPNG()
	if len(data) == 0 {
		t.Fatal("tray icon was not built")
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("invalid tray icon PNG: %v", err)
	}
	bounds := decoded.Bounds()
	if bounds.Dx() != 32 || bounds.Dy() != 32 {
		t.Fatalf("tray icon size = %dx%d", bounds.Dx(), bounds.Dy())
	}
}
