//go:build linux

package main

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type linuxScanner struct{}

func newPlatformScanner() PortScanner {
	return linuxScanner{}
}

type linuxProcessInfo struct {
	Command       string
	User          string
	Executable    string
	WorkingDir    string
	ParentCommand string
}

func (linuxScanner) Scan() (PortScanResult, error) {
	candidates, rawCount, err := readLinuxNetSockets()
	if err != nil {
		return PortScanResult{}, err
	}
	candidateInodes := make(map[string]struct{})
	for _, entry := range candidates {
		if entry.Inode != "" && entry.Inode != "0" {
			candidateInodes[entry.Inode] = struct{}{}
		}
	}
	inodePIDs := mapLinuxSocketInodes(candidateInodes)
	env := DefaultClassifyEnv()
	userCache := make(map[string]string)
	procCache := make(map[int]linuxProcessInfo)
	ports := make([]PortUsage, 0, len(candidates))

	for _, entry := range candidates {
		pids := inodePIDs[entry.Inode]
		if len(pids) == 0 {
			usage := PortUsage{
				Command:  "未知进程",
				Protocol: entry.Protocol,
				Address:  entry.Address,
				Port:     entry.Port,
				State:    entry.State,
			}
			usage.ID = usage.Identity()
			ports = append(ports, usage)
			continue
		}
		for _, pid := range pids {
			info, ok := procCache[pid]
			if !ok {
				info = readLinuxProcess(pid, userCache)
				procCache[pid] = info
			}
			usage := PortUsage{
				Command:          info.Command,
				PID:              pid,
				User:             info.User,
				Protocol:         entry.Protocol,
				Address:          entry.Address,
				Port:             entry.Port,
				State:            entry.State,
				ExecutablePath:   info.Executable,
				WorkingDirectory: info.WorkingDir,
				ParentCommand:    info.ParentCommand,
			}
			if usage.Command == "" {
				usage.Command = "未知进程"
			}
			usage.ID = usage.Identity()
			usage.IsProjectService = ClassifyProjectService(usage, env)
			ports = append(ports, usage)
		}
	}
	ports = NormalizePorts(ports)
	return PortScanResult{
		Ports:      ports,
		RawCount:   rawCount,
		Diagnostic: fmt.Sprintf("raw %d sockets, parsed %d ports", rawCount, len(ports)),
	}, nil
}

func (linuxScanner) Terminate(pids []int) error {
	return terminateUnixProcesses(pids)
}

func readLinuxNetSockets() ([]ProcNetEntry, int, error) {
	type source struct {
		protocol PortProtocol
		path     string
		required bool
	}
	sources := []source{
		{ProtocolTCP, "/proc/net/tcp", true},
		{ProtocolTCP, "/proc/net/tcp6", false},
		{ProtocolUDP, "/proc/net/udp", false},
		{ProtocolUDP, "/proc/net/udp6", false},
	}
	result := make([]ProcNetEntry, 0)
	rawCount := 0
	for _, item := range sources {
		data, err := os.ReadFile(item.path)
		if err != nil {
			if item.required {
				return nil, 0, fmt.Errorf("无法读取 Linux 网络端口信息：%w", err)
			}
			continue
		}
		entries := ParseProcNet(item.protocol, string(data))
		for _, entry := range entries {
			rawCount++
			if entry.Protocol == ProtocolTCP && entry.State != "LISTEN" {
				continue
			}
			result = append(result, entry)
		}
	}
	return result, rawCount, nil
}

func mapLinuxSocketInodes(inodes map[string]struct{}) map[string][]int {
	result := make(map[string][]int)
	if len(inodes) == 0 {
		return result
	}
	procEntries, err := os.ReadDir("/proc")
	if err != nil {
		return result
	}
	for _, procEntry := range procEntries {
		if !procEntry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(procEntry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		fdDir := filepath.Join("/proc", procEntry.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}
		for _, fd := range fds {
			target, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}
			if !strings.HasPrefix(target, "socket:[") || !strings.HasSuffix(target, "]") {
				continue
			}
			inode := target[len("socket:[") : len(target)-1]
			if _, wanted := inodes[inode]; !wanted {
				continue
			}
			result[inode] = append(result[inode], pid)
		}
	}
	for inode, pids := range result {
		sort.Ints(pids)
		deduped := pids[:0]
		for _, pid := range pids {
			if len(deduped) == 0 || deduped[len(deduped)-1] != pid {
				deduped = append(deduped, pid)
			}
		}
		result[inode] = deduped
	}
	return result
}

func readLinuxProcess(pid int, userCache map[string]string) linuxProcessInfo {
	base := filepath.Join("/proc", strconv.Itoa(pid))
	info := linuxProcessInfo{}
	if data, err := os.ReadFile(filepath.Join(base, "comm")); err == nil {
		info.Command = strings.TrimSpace(string(data))
	}
	if target, err := os.Readlink(filepath.Join(base, "exe")); err == nil {
		info.Executable = strings.TrimSuffix(target, " (deleted)")
	}
	if target, err := os.Readlink(filepath.Join(base, "cwd")); err == nil {
		info.WorkingDir = target
	}
	ppid := 0
	if data, err := os.ReadFile(filepath.Join(base, "stat")); err == nil {
		if closeParen := strings.LastIndex(string(data), ")"); closeParen >= 0 {
			fields := strings.Fields(strings.TrimSpace(string(data)[closeParen+1:]))
			if len(fields) > 1 {
				ppid, _ = strconv.Atoi(fields[1])
			}
		}
	}
	if ppid > 0 {
		if data, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(ppid), "comm")); err == nil {
			info.ParentCommand = strings.TrimSpace(string(data))
		}
	}
	if data, err := os.ReadFile(filepath.Join(base, "status")); err == nil {
		for _, line := range splitLines(string(data)) {
			if !strings.HasPrefix(line, "Uid:") {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				info.User = resolveLinuxUser(fields[1], userCache)
			}
			break
		}
	}
	return info
}

func resolveLinuxUser(raw string, cache map[string]string) string {
	if value, ok := cache[raw]; ok {
		return value
	}
	if resolved, err := user.LookupId(raw); err == nil && resolved.Username != "" {
		cache[raw] = resolved.Username
		return resolved.Username
	}
	cache[raw] = raw
	return raw
}
