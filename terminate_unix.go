//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func terminateUnixProcesses(pids []int) error {
	unique := uniqueSafePIDs(pids)
	if len(unique) == 0 {
		return nil
	}
	failures := make([]string, 0)
	for _, pid := range unique {
		cmd := exec.Command("kill", "-TERM", strconv.Itoa(pid))
		if output, err := cmd.CombinedOutput(); err != nil {
			message := strings.TrimSpace(string(output))
			if message == "" {
				message = err.Error()
			}
			failures = append(failures, fmt.Sprintf("PID %d：%s", pid, message))
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("关闭端口服务失败：%s", strings.Join(failures, "；"))
	}
	return nil
}

func uniqueSafePIDs(pids []int) []int {
	current := os.Getpid()
	seen := make(map[int]struct{}, len(pids))
	result := make([]int, 0, len(pids))
	for _, pid := range pids {
		if pid <= 0 || pid == current {
			continue
		}
		if _, ok := seen[pid]; ok {
			continue
		}
		seen[pid] = struct{}{}
		result = append(result, pid)
	}
	return result
}
