//go:build darwin || linux

package main

import (
	"bytes"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestHelperListenerProcess is launched as a child process by the scanner
// integration test. It listens on an ephemeral loopback port and reports the
// selected port through a file so the parent can inspect this exact process.
func TestHelperListenerProcess(t *testing.T) {
	if os.Getenv("DEVPILOT_SCANNER_HELPER") != "1" {
		return
	}
	portFile := os.Getenv("DEVPILOT_SCANNER_PORT_FILE")
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := os.WriteFile(portFile, []byte(strconv.Itoa(port)), 0o600); err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	select {}
}

func TestPlatformScannerFindsAndTerminatesListener(t *testing.T) {
	portFile := filepath.Join(t.TempDir(), "port")
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperListenerProcess$")
	cmd.Env = append(
		os.Environ(),
		"DEVPILOT_SCANNER_HELPER=1",
		"DEVPILOT_SCANNER_PORT_FILE="+portFile,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	exited := false
	t.Cleanup(func() {
		if exited {
			return
		}
		_ = cmd.Process.Kill()
		<-done
	})

	deadline := time.Now().Add(5 * time.Second)
	var port int
	for {
		data, err := os.ReadFile(portFile)
		if err == nil {
			port, err = strconv.Atoi(strings.TrimSpace(string(data)))
			if err == nil && port > 0 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("helper did not publish a listening port; stderr: %s", stderr.String())
		}
		select {
		case waitErr := <-done:
			exited = true
			t.Fatalf("helper exited before publishing a port: %v; stderr: %s", waitErr, stderr.String())
		default:
			time.Sleep(25 * time.Millisecond)
		}
	}

	scanner := newPlatformScanner()
	result, err := scanner.Scan()
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	pid := cmd.Process.Pid
	var found *PortUsage
	for index := range result.Ports {
		usage := &result.Ports[index]
		if usage.Port == port && usage.Protocol == ProtocolTCP && usage.PID == pid {
			found = usage
			break
		}
	}
	if found == nil {
		t.Fatalf(
			"listener %d (PID %d) not found in %d scanned ports: %+v",
			port,
			pid,
			len(result.Ports),
			result.Ports,
		)
	}
	if found.State != "LISTEN" || found.Address != "127.0.0.1" {
		t.Fatalf("unexpected listener metadata: %+v", *found)
	}
	if found.Command == "" || found.User == "" || found.ExecutablePath == "" || found.WorkingDirectory == "" || found.ParentCommand == "" {
		t.Fatalf("process metadata incomplete: %+v", *found)
	}
	if !found.IsProjectService {
		t.Fatalf("test listener was not classified as a project service: %+v", *found)
	}

	if err := scanner.Terminate([]int{pid}); err != nil {
		t.Fatalf("terminate PID %d: %v", pid, err)
	}
	select {
	case waitErr := <-done:
		exited = true
		_ = waitErr
	case <-time.After(5 * time.Second):
		t.Fatal("helper process remained alive after Terminate")
	}

	result, err = scanner.Scan()
	if err != nil {
		t.Fatalf("scan after termination: %v", err)
	}
	for _, usage := range result.Ports {
		if usage.Port == port && usage.Protocol == ProtocolTCP && usage.PID == pid {
			t.Fatalf("terminated listener still present: %+v", usage)
		}
	}
}
