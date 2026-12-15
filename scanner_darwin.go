//go:build darwin

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"sort"
	"strconv"
	"strings"
)

type darwinScanner struct{}

func newPlatformScanner() PortScanner {
	return darwinScanner{}
}

func (darwinScanner) Scan() (PortScanResult, error) {
	output, err := runLsof("-nP", "-F", "pcunPTnR", "-iTCP", "-sTCP:LISTEN", "-iUDP")
	if err != nil {
		return PortScanResult{}, err
	}
	scan := ParseLsofNetwork(output)
	portPIDs := make(map[int]struct{})
	parentPIDs := make(map[int]struct{})
	for _, port := range scan.Ports {
		if port.PID > 0 {
			portPIDs[port.PID] = struct{}{}
		}
		if info, ok := scan.Processes[port.PID]; ok && info.PPID > 0 && info.PPID != port.PID {
			parentPIDs[info.PPID] = struct{}{}
		}
	}

	details := resolveLsofDetails(sortedIntSet(portPIDs))
	parentCommands := resolveLsofParentCommands(sortedIntSet(parentPIDs))
	env := DefaultClassifyEnv()
	usernameCache := make(map[string]string)

	ports := make([]PortUsage, 0, len(scan.Ports))
	for _, port := range scan.Ports {
		info := scan.Processes[port.PID]
		if info.UID != "" {
			port.User = resolveLsofUser(info.UID, usernameCache)
		}
		if detail, ok := details[port.PID]; ok {
			port.WorkingDirectory = detail.WorkingDirectory
			port.ExecutablePath = detail.ExecutablePath
		}
		if info.PPID > 0 {
			if parent := parentCommands[info.PPID]; parent != "" {
				port.ParentCommand = parent
			} else if parentInfo, ok := scan.Processes[info.PPID]; ok {
				port.ParentCommand = parentInfo.Command
			}
		}
		port.IsProjectService = ClassifyProjectService(port, env)
		ports = append(ports, port)
	}
	ports = NormalizePorts(ports)
	return PortScanResult{
		Ports:      ports,
		RawCount:   countNonEmptyLines(output),
		Diagnostic: fmt.Sprintf("raw %d lines, parsed %d ports", countNonEmptyLines(output), len(ports)),
	}, nil
}

func (darwinScanner) Terminate(pids []int) error {
	return terminateUnixProcesses(pids)
}

func runLsof(arguments ...string) (string, error) {
	path := "/usr/sbin/lsof"
	if _, err := os.Stat(path); err != nil {
		path = "lsof"
	}
	cmd := exec.Command(path, arguments...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return stdout.String(), nil
		}
		if stdout.Len() > 0 {
			return stdout.String(), nil
		}
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return "", fmt.Errorf("端口扫描命令执行失败：%s", message)
	}
	return stdout.String(), nil
}

func resolveLsofDetails(pids []int) map[int]LsofFileDetails {
	result := make(map[int]LsofFileDetails)
	for start := 0; start < len(pids); start += 100 {
		end := min(start+100, len(pids))
		batch := joinInts(pids[start:end])
		output, err := runLsof("-nP", "-a", "-d", "cwd,txt", "-p", batch, "-F", "pfn")
		if err != nil {
			continue
		}
		for pid, details := range ParseLsofFileDetails(output) {
			result[pid] = details
		}
	}
	return result
}

func resolveLsofParentCommands(pids []int) map[int]string {
	result := make(map[int]string)
	for start := 0; start < len(pids); start += 100 {
		end := min(start+100, len(pids))
		batch := joinInts(pids[start:end])
		output, err := runLsof("-nP", "-a", "-d", "cwd,txt", "-p", batch, "-F", "pc")
		if err != nil {
			continue
		}
		for pid, command := range ParseLsofCommands(output) {
			result[pid] = command
		}
	}
	return result
}

func resolveLsofUser(raw string, cache map[string]string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if value, ok := cache[raw]; ok {
		return value
	}
	if _, err := strconv.Atoi(raw); err == nil {
		if resolved, err := user.LookupId(raw); err == nil && resolved.Username != "" {
			cache[raw] = resolved.Username
			return resolved.Username
		}
	}
	cache[raw] = raw
	return raw
}

func sortedIntSet(set map[int]struct{}) []int {
	result := make([]int, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Ints(result)
	return result
}

func joinInts(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}
