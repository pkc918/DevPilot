package main

import (
	"reflect"
	"testing"
)

func TestPortUsageDisplayAndLabels(t *testing.T) {
	base := PortUsage{
		Command:          "node",
		ParentCommand:    "npm",
		WorkingDirectory: "/Users/dev/projects/site",
		Port:             3000,
		Address:          "0.0.0.0",
		IsProjectService: true,
	}
	if got := base.DisplayCommand(); got != "npm" {
		t.Fatalf("DisplayCommand = %q, want npm", got)
	}
	if got := base.ShortProjectPath(); got != ".../site" {
		t.Fatalf("ShortProjectPath = %q", got)
	}
	if got := base.ServerLabel(); got != "localhost:3000" {
		t.Fatalf("ServerLabel = %q", got)
	}

	base.ParentCommand = "/bin/zsh"
	if got := base.DisplayCommand(); got != "node" {
		t.Fatalf("shell parent was not ignored: %q", got)
	}
	base.ParentCommand = "node"
	if got := base.DisplayCommand(); got != "node" {
		t.Fatalf("same parent changed display: %q", got)
	}
	base.IsProjectService = false
	base.ParentCommand = "npm"
	if got := base.DisplayCommand(); got != "node" {
		t.Fatalf("non-project service used parent: %q", got)
	}
}

func TestServerLabelNormalization(t *testing.T) {
	tests := map[string]string{
		"*":         "localhost:8080",
		"0.0.0.0":   "localhost:8080",
		"::":        "localhost:8080",
		"[::]":      "localhost:8080",
		"::1":       "127.0.0.1:8080",
		"[::1]":     "127.0.0.1:8080",
		"127.0.0.1": "127.0.0.1:8080",
		"10.0.0.5":  "10.0.0.5:8080",
	}
	for address, want := range tests {
		usage := PortUsage{Address: address, Port: 8080}
		if got := usage.ServerLabel(); got != want {
			t.Errorf("ServerLabel(%q) = %q, want %q", address, got, want)
		}
	}
}

func TestShortProjectPathHandlesWindowsPaths(t *testing.T) {
	if got := (PortUsage{WorkingDirectory: `C:\Users\dev\code\shop`}).ShortProjectPath(); got != ".../shop" {
		t.Fatalf("Windows path shortened to %q", got)
	}
	if got := (PortUsage{}).ShortProjectPath(); got != "" {
		t.Fatalf("empty path shortened to %q", got)
	}
}

func TestIsLocalListenAddress(t *testing.T) {
	local := []string{
		"*",
		"localhost",
		"127.0.0.1",
		"127.12.4.5",
		"0.0.0.0",
		"::",
		"[::]",
		"::1",
		"[::1]",
	}
	for _, address := range local {
		if !IsLocalListenAddress(address) {
			t.Errorf("%q should be local", address)
		}
	}
	for _, address := range []string{"", "192.168.1.20", "10.0.0.2", "2001:db8::1"} {
		if IsLocalListenAddress(address) {
			t.Errorf("%q should not be local", address)
		}
	}
}

func samplePorts() []PortUsage {
	return []PortUsage{
		{ID: "tcp-5432-200-127.0.0.1", Command: "postgres", PID: 200, ParentCommand: "brew", User: "dev", Protocol: ProtocolTCP, Address: "127.0.0.1", Port: 5432, State: "LISTEN", WorkingDirectory: "/work/api", IsProjectService: true},
		{ID: "tcp-5432-201-::1", Command: "postgres", PID: 201, ParentCommand: "brew", User: "dev", Protocol: ProtocolTCP, Address: "::1", Port: 5432, State: "LISTEN", WorkingDirectory: "/work/api", IsProjectService: true},
		{ID: "tcp-3000-100-127.0.0.1", Command: "node", PID: 100, ParentCommand: "npm", User: "dev", Protocol: ProtocolTCP, Address: "127.0.0.1", Port: 3000, State: "LISTEN", WorkingDirectory: "/work/site", IsProjectService: true},
		{ID: "udp-53-300-0.0.0.0", Command: "mDNSResponder", PID: 300, User: "root", Protocol: ProtocolUDP, Address: "0.0.0.0", Port: 53, State: "", WorkingDirectory: "/System/Library", IsProjectService: false},
	}
}

func TestFilterPortsAndQuery(t *testing.T) {
	ports := samplePorts()
	project := FilterPorts(ports, PortFilters{Scope: ScopeProject})
	if len(project) != 3 {
		t.Fatalf("project filter returned %d ports", len(project))
	}
	tcpOnly := FilterPorts(ports, PortFilters{Scope: ScopeAll, Protocol: "TCP"})
	if len(tcpOnly) != 3 {
		t.Fatalf("TCP filter returned %d ports", len(tcpOnly))
	}

	for _, query := range []string{"NODE", "npm", "/work/site", "3000", "100"} {
		matched := FilterPorts(ports, PortFilters{Scope: ScopeAll, Query: query})
		if len(matched) != 1 || matched[0].PID != 100 {
			t.Errorf("query %q matched %+v", query, matched)
		}
	}
	if matched := FilterPorts(ports, PortFilters{Scope: ScopeAll, Query: "DEV"}); len(matched) != 3 {
		t.Errorf("query DEV matched %+v", matched)
	}
	if matched := FilterPorts(ports, PortFilters{Scope: ScopeAll, Query: "127.0.0.1"}); len(matched) != 2 {
		t.Errorf("query address matched %+v", matched)
	}
	if matched := FilterPorts(ports, PortFilters{Scope: ScopeAll, Query: "no-such-service"}); len(matched) != 0 {
		t.Fatalf("unexpected matches: %+v", matched)
	}
}

func TestNormalizePortsDeduplicatesAndSorts(t *testing.T) {
	ports := []PortUsage{
		{ID: "", Command: "node", PID: 20, Protocol: ProtocolTCP, Address: "127.0.0.1", Port: 3000},
		{ID: "TCP-3000-20-127.0.0.1", Command: "duplicate", PID: 20, Protocol: ProtocolTCP, Address: "127.0.0.1", Port: 3000},
		{ID: "", Command: "go", PID: 10, Protocol: ProtocolTCP, Address: "127.0.0.1", Port: 3000},
		{ID: "", Command: "dns", PID: 30, Protocol: ProtocolUDP, Address: "0.0.0.0", Port: 53},
	}
	got := NormalizePorts(ports)
	if len(got) != 3 {
		t.Fatalf("normalized %d ports, want 3: %+v", len(got), got)
	}
	if got[0].Port != 53 || got[1].Command != "go" || got[2].Command != "node" {
		t.Fatalf("unexpected order: %+v", got)
	}
	if got[2].ID != "TCP-3000-20-127.0.0.1" {
		t.Errorf("missing generated/kept ID: %q", got[2].ID)
	}
}

func TestGroupSummaryAndBuildRows(t *testing.T) {
	ports := samplePorts()
	filtered := FilterPorts(ports, PortFilters{Scope: ScopeProject})
	groups := GroupPorts(filtered)
	if len(groups) != 2 || groups[0].Port != 3000 || groups[1].Port != 5432 {
		t.Fatalf("unexpected groups: %+v", groups)
	}

	summary := SummarizeGroup(groups[1])
	if summary.ProcessText != "brew" {
		t.Errorf("process summary = %q", summary.ProcessText)
	}
	if summary.PIDText != "2 项" {
		t.Errorf("PID summary = %q", summary.PIDText)
	}
	if summary.AddressText != "2 个地址" {
		t.Errorf("address summary = %q", summary.AddressText)
	}
	if summary.SingleDirectory != "/work/api" {
		t.Errorf("single directory = %q", summary.SingleDirectory)
	}

	mixedDirectories := PortGroup{
		Port: 3000,
		Usages: []PortUsage{
			{Command: "node", Port: 3000, WorkingDirectory: "/work/site"},
			{Command: "node", Port: 3000, WorkingDirectory: "/work/admin"},
		},
	}
	mixedSummary := SummarizeGroup(mixedDirectories)
	if mixedSummary.DirectoryText != "2 个目录" || mixedSummary.SingleDirectory != "" {
		t.Fatalf("mixed directory summary = %+v", mixedSummary)
	}

	collapsed := BuildPortRows(filtered, nil)
	if len(collapsed) != 2 {
		t.Fatalf("collapsed rows = %d", len(collapsed))
	}
	expanded := BuildPortRows(filtered, map[int]bool{5432: true})
	if len(expanded) != 4 {
		t.Fatalf("expanded rows = %d: %+v", len(expanded), expanded)
	}
	if !expanded[1].Expanded || !expanded[2].IsDetail || expanded[2].PIDText != "200" ||
		!expanded[3].IsDetail || expanded[3].PIDText != "201" {
		t.Fatalf("detail rows not expanded correctly: %+v", expanded)
	}
}

func TestComputePortStatsAndUniqueValues(t *testing.T) {
	ports := samplePorts()
	stats := ComputePortStats(ports)
	if stats.TCP != 3 || stats.UDP != 1 || stats.Processes != 4 || stats.ProjectProcess != 3 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if got := UniquePIDs([]PortUsage{{PID: 3}, {PID: 1}, {PID: 3}, {PID: 0}, {PID: -1}}); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Fatalf("UniquePIDs = %v", got)
	}
	if got := UniqueStrings([]string{"", "a", "b", "a"}); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("UniqueStrings = %v", got)
	}
}

func TestClassifyProjectServiceAcrossPlatforms(t *testing.T) {
	base := PortUsage{
		Command:          "node",
		PID:              42,
		User:             "dev",
		Protocol:         ProtocolTCP,
		Address:          "127.0.0.1",
		Port:             3000,
		State:            "LISTEN",
		ExecutablePath:   "/usr/local/bin/node",
		WorkingDirectory: "/Users/dev/code/site",
	}
	darwinEnv := ClassifyEnv{
		GOOS:        "darwin",
		CurrentUser: "dev",
		HomeDir:     "/Users/dev",
	}
	if !ClassifyProjectService(base, darwinEnv) {
		t.Fatal("Darwin development listener should be a project service")
	}
	app := base
	app.ExecutablePath = "/Applications/Visual Studio Code.app/Contents/MacOS/Electron"
	if ClassifyProjectService(app, darwinEnv) {
		t.Fatal("Darwin /Applications executable should be excluded")
	}
	systemDarwin := base
	systemDarwin.ExecutablePath = "/usr/sbin/sshd"
	if ClassifyProjectService(systemDarwin, darwinEnv) {
		t.Fatal("Darwin /usr/sbin executable should be excluded")
	}

	linuxEnv := ClassifyEnv{GOOS: "linux", CurrentUser: "dev", CurrentUID: "1000"}
	linux := base
	linux.User = "1000"
	linux.ExecutablePath = "/usr/bin/node"
	if !ClassifyProjectService(linux, linuxEnv) {
		t.Fatal("Linux /usr/bin/node with matching UID should be a project service")
	}
	linux.ExecutablePath = "/var/lib/docker/process"
	if ClassifyProjectService(linux, linuxEnv) {
		t.Fatal("Linux /var/lib executable should be excluded")
	}
	linux.Protocol = ProtocolUDP
	linux.State = ""
	if ClassifyProjectService(linux, linuxEnv) {
		t.Fatal("UDP must never be a project service")
	}

	windowsEnv := ClassifyEnv{
		GOOS:            "windows",
		CurrentUser:     "dev",
		UserProfile:     `C:\Users\dev`,
		WindowsDir:      `C:\Windows`,
		ProgramData:     `C:\ProgramData`,
		ProgramFiles:    `C:\Program Files`,
		ProgramFilesX86: `C:\Program Files (x86)`,
	}
	windows := PortUsage{
		Command:          "node",
		PID:              42,
		User:             `DESKTOP-ABC\dev`,
		Protocol:         ProtocolTCP,
		Address:          "127.0.0.1",
		Port:             3000,
		State:            "LISTEN",
		ExecutablePath:   `C:\Program Files\nodejs\node.exe`,
		WorkingDirectory: `C:\Users\dev\code\site`,
	}
	if !ClassifyProjectService(windows, windowsEnv) {
		t.Fatal("Windows project listener should be classified as project service")
	}
	windows.User = ""
	if !ClassifyProjectService(windows, windowsEnv) {
		t.Fatal("Windows CWD under USERPROFILE should verify ownership")
	}
	windows.WorkingDirectory = `C:\Users\dev\AppData\Local\Programs\Thing`
	if ClassifyProjectService(windows, windowsEnv) {
		t.Fatal("Windows AppData listener should be excluded")
	}
	windows.User = "dev"
	windows.WorkingDirectory = ""
	windows.ExecutablePath = `C:\Program Files\nodejs\node.exe`
	if ClassifyProjectService(windows, windowsEnv) {
		t.Fatal("Windows Program Files executable without project CWD should be excluded")
	}
	windows.User = "other"
	windows.WorkingDirectory = `C:\Users\dev\code\site`
	if ClassifyProjectService(windows, windowsEnv) {
		t.Fatal("Windows process owned by another user should be excluded")
	}
}

func TestProcessBrandsAndNames(t *testing.T) {
	tests := []struct {
		text string
		path string
		want string
	}{
		{"node", "/usr/local/bin/node", "node"},
		{"npm", "", "node"},
		{"go", "/usr/local/go/bin/go", "go"},
		{"Python", "", "python"},
		{"golang", "", "go"},
		{"Visual Studio Code Helper", "", "vscode"},
		{"Code", `C:\Program Files\Microsoft VS Code\Code.exe`, "vscode"},
		{"Google Chrome Helper", "", "googlechrome"},
		{"chrome", `C:\Program Files\Google\Chrome\Application\chrome.exe`, "googlechrome"},
		{"微信", "", "wechat"},
		{"IntelliJ IDEA", "", "intellijidea"},
		{"unknown-process", "", ""},
	}
	for _, tc := range tests {
		if got := MatchProcessBrand(tc.text, tc.path, false); got != tc.want {
			t.Errorf("MatchProcessBrand(%q, %q) = %q, want %q", tc.text, tc.path, got, tc.want)
		}
	}
	if got := MatchProcessBrand("node", "", true); got != "" {
		t.Fatalf("multiple row picked a single brand: %q", got)
	}
	if got := CleanProcessName("NODE.EXE"); got != "NODE" {
		t.Fatalf("CleanProcessName = %q", got)
	}
}

func TestNormalizeAppVersion(t *testing.T) {
	tests := []struct {
		packaged string
		fallback string
		want     string
	}{
		{packaged: "0.3.0", fallback: "0.2.0", want: "0.3.0"},
		{packaged: "v0.3.0", fallback: "0.2.0", want: "0.3.0"},
		{packaged: "  v1.2.3  ", fallback: "0.2.0", want: "1.2.3"},
		{packaged: "", fallback: "0.2.0", want: "0.2.0"},
	}
	for _, tc := range tests {
		if got := normalizeAppVersion(tc.packaged, tc.fallback); got != tc.want {
			t.Errorf("normalizeAppVersion(%q, %q) = %q, want %q", tc.packaged, tc.fallback, got, tc.want)
		}
	}
}
