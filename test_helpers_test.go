package main

import (
	"context"
	"strconv"
	"sync"
)

type fakeScanner struct {
	mu             sync.Mutex
	result         PortScanResult
	scanErr        error
	terminateErr   error
	scanCalls      int
	terminateCalls [][]int
}

func (f *fakeScanner) Scan() (PortScanResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scanCalls++
	return f.result, f.scanErr
}

func (f *fakeScanner) Terminate(pids []int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.terminateCalls = append(f.terminateCalls, append([]int(nil), pids...))
	return f.terminateErr
}

func (f *fakeScanner) setResult(result PortScanResult) {
	f.mu.Lock()
	f.result = result
	f.mu.Unlock()
}

func (f *fakeScanner) setScanErr(err error) {
	f.mu.Lock()
	f.scanErr = err
	f.mu.Unlock()
}

func (f *fakeScanner) scanCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.scanCalls
}

func (f *fakeScanner) terminationCalls() [][]int {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]int, len(f.terminateCalls))
	for i, call := range f.terminateCalls {
		out[i] = append([]int(nil), call...)
	}
	return out
}

type fakePlatform struct {
	mu       sync.Mutex
	revealed []string
	copied   []string
	opened   []string
	openErr  error
}

func (f *fakePlatform) RevealPath(path string) {
	f.mu.Lock()
	f.revealed = append(f.revealed, path)
	f.mu.Unlock()
}

func (f *fakePlatform) CopyText(text string) {
	f.mu.Lock()
	f.copied = append(f.copied, text)
	f.mu.Unlock()
}

func (f *fakePlatform) OpenExternal(url string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opened = append(f.opened, url)
	return f.openErr
}

func (f *fakePlatform) snapshot() (revealed, copied, opened []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.revealed...),
		append([]string(nil), f.copied...),
		append([]string(nil), f.opened...)
}

type fakeUpdateChecker struct {
	mu     sync.Mutex
	status UpdateStatus
	err    error
	calls  int
}

func (f *fakeUpdateChecker) Check(context.Context, string) (UpdateStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.status, f.err
}

func synchronousRunAsync(fn func()) { fn() }

func memoryStore(settings Settings) *MemorySettingsStore {
	return &MemorySettingsStore{Settings: settings, Loaded: true}
}

func projectFixture() []PortUsage {
	return samplePorts()
}

func manyProjectPorts(count int) []PortUsage {
	result := make([]PortUsage, 0, count)
	for i := 0; i < count; i++ {
		result = append(result, PortUsage{
			ID:               "tcp-" + strconv.Itoa(3000+i) + "-" + strconv.Itoa(100+i) + "-127.0.0.1",
			Command:          "node",
			PID:              100 + i,
			User:             "dev",
			Protocol:         ProtocolTCP,
			Address:          "127.0.0.1",
			Port:             3000 + i,
			State:            "LISTEN",
			ExecutablePath:   "/usr/local/bin/node",
			WorkingDirectory: "/work/project-" + strconv.Itoa(i),
			IsProjectService: true,
		})
	}
	return result
}
