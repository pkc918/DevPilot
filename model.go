package main

import (
	"fmt"
	"net"
	"slices"
	"sort"
	"strings"
)

const (
	AppName        = "DevPilot"
	ReleaseRepo    = "pkc918/DevPilot"
	ReleaseAPIURL  = "https://api.github.com/repos/" + ReleaseRepo + "/releases/latest"
	ReleasePageURL = "https://github.com/" + ReleaseRepo + "/releases/latest"
)

var (
	AppVersion = "0.2.4"
	AppBuild   = "39"
)

func normalizeAppVersion(packagedVersion, fallback string) string {
	version := strings.TrimPrefix(strings.TrimSpace(packagedVersion), "v")
	if version == "" {
		return fallback
	}
	return version
}

type PortProtocol string

const (
	ProtocolTCP PortProtocol = "TCP"
	ProtocolUDP PortProtocol = "UDP"
)

type PortScope int

const (
	ScopeProject PortScope = iota
	ScopeAll
)

// PortUsage mirrors the original Swift model field for field.
type PortUsage struct {
	ID               string       `json:"id"`
	Command          string       `json:"command"`
	PID              int          `json:"pid"`
	User             string       `json:"user"`
	Protocol         PortProtocol `json:"protocolName"`
	Address          string       `json:"address"`
	Port             int          `json:"port"`
	State            string       `json:"state"`
	ExecutablePath   string       `json:"executablePath"`
	WorkingDirectory string       `json:"workingDirectory"`
	ParentCommand    string       `json:"parentCommand"`
	IsProjectService bool         `json:"isProjectService"`
}

func (p PortUsage) Identity() string {
	if p.ID != "" {
		return p.ID
	}
	return fmt.Sprintf("%s-%d-%d-%s", p.Protocol, p.Port, p.PID, p.Address)
}

func (p PortUsage) DisplayCommand() string {
	parent := strings.TrimSpace(p.ParentCommand)
	command := strings.TrimSpace(p.Command)
	if p.IsProjectService && parent != "" && !strings.EqualFold(parent, command) && !isShellCommand(parent) {
		return parent
	}
	if command == "" {
		return "-"
	}
	return command
}

func (p PortUsage) ShortProjectPath() string {
	last := lastPathComponent(p.WorkingDirectory)
	if last == "" {
		return ""
	}
	return ".../" + last
}

func (p PortUsage) ServerLabel() string {
	host := normalizeServerHost(p.Address)
	return fmt.Sprintf("%s:%d", host, p.Port)
}

func normalizeServerHost(address string) string {
	switch strings.ToLower(strings.TrimSpace(address)) {
	case "*", "0.0.0.0", "::", "[::]":
		return "localhost"
	case "::1", "[::1]":
		return "127.0.0.1"
	default:
		return address
	}
}

func lastPathComponent(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	replaced := strings.NewReplacer("\\", "/").Replace(path)
	trimmed := strings.TrimRight(replaced, "/")
	if trimmed == "" {
		return path
	}
	parts := strings.Split(trimmed, "/")
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" {
			return parts[i]
		}
	}
	return path
}

func isShellCommand(command string) bool {
	lower := strings.ToLower(strings.TrimSpace(command))
	lower = strings.ReplaceAll(lower, "\\", "/")
	if index := strings.LastIndex(lower, "/"); index >= 0 {
		lower = lower[index+1:]
	}
	lower = strings.TrimSuffix(lower, ".exe")
	switch lower {
	case "bash", "zsh", "fish", "sh", "dash", "tcsh", "ksh", "csh", "cmd", "powershell", "pwsh":
		return true
	default:
		return false
	}
}

type PortFilters struct {
	Scope    PortScope
	Protocol string // "", "TCP", or "UDP"
	Query    string
}

func FilterPorts(ports []PortUsage, filters PortFilters) []PortUsage {
	query := strings.ToLower(strings.TrimSpace(filters.Query))
	result := make([]PortUsage, 0, len(ports))
	for _, port := range ports {
		if filters.Scope == ScopeProject && !port.IsProjectService {
			continue
		}
		if filters.Protocol != "" && string(port.Protocol) != filters.Protocol {
			continue
		}
		if query != "" && !portMatchesQuery(port, query) {
			continue
		}
		result = append(result, port)
	}
	return result
}

func portMatchesQuery(port PortUsage, query string) bool {
	values := []string{
		port.Command,
		port.ParentCommand,
		port.User,
		port.Address,
		port.WorkingDirectory,
		fmt.Sprintf("%d", port.Port),
		fmt.Sprintf("%d", port.PID),
	}
	for _, value := range values {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}
	return false
}

func NormalizePorts(ports []PortUsage) []PortUsage {
	seen := make(map[string]struct{}, len(ports))
	result := make([]PortUsage, 0, len(ports))
	for _, port := range ports {
		if port.ID == "" {
			port.ID = port.Identity()
		}
		if _, ok := seen[port.ID]; ok {
			continue
		}
		seen[port.ID] = struct{}{}
		result = append(result, port)
	}
	sort.SliceStable(result, func(i, j int) bool {
		left, right := result[i], result[j]
		if left.Port != right.Port {
			return left.Port < right.Port
		}
		leftCommand := strings.ToLower(left.Command)
		rightCommand := strings.ToLower(right.Command)
		if leftCommand != rightCommand {
			return leftCommand < rightCommand
		}
		if left.PID != right.PID {
			return left.PID < right.PID
		}
		if left.Protocol != right.Protocol {
			return left.Protocol < right.Protocol
		}
		return left.Address < right.Address
	})
	return result
}

func UniqueStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func UniquePIDs(usages []PortUsage) []int {
	seen := make(map[int]struct{}, len(usages))
	result := make([]int, 0, len(usages))
	for _, usage := range usages {
		if usage.PID <= 0 {
			continue
		}
		if _, ok := seen[usage.PID]; ok {
			continue
		}
		seen[usage.PID] = struct{}{}
		result = append(result, usage.PID)
	}
	slices.Sort(result)
	return result
}

type PortStats struct {
	TCP            int
	UDP            int
	Processes      int
	ProjectProcess int
}

func ComputePortStats(ports []PortUsage) PortStats {
	allPIDs := make(map[int]struct{})
	projectPIDs := make(map[int]struct{})
	stats := PortStats{}
	for _, port := range ports {
		switch port.Protocol {
		case ProtocolTCP:
			stats.TCP++
		case ProtocolUDP:
			stats.UDP++
		}
		if port.PID > 0 {
			allPIDs[port.PID] = struct{}{}
			if port.IsProjectService {
				projectPIDs[port.PID] = struct{}{}
			}
		}
	}
	stats.Processes = len(allPIDs)
	stats.ProjectProcess = len(projectPIDs)
	return stats
}

type PortGroup struct {
	Port   int
	Usages []PortUsage
}

func GroupPorts(ports []PortUsage) []PortGroup {
	byPort := make(map[int][]PortUsage)
	for _, port := range ports {
		byPort[port.Port] = append(byPort[port.Port], port)
	}
	grouped := make([]PortGroup, 0, len(byPort))
	for port, usages := range byPort {
		grouped = append(grouped, PortGroup{Port: port, Usages: usages})
	}
	sort.SliceStable(grouped, func(i, j int) bool { return grouped[i].Port < grouped[j].Port })
	return grouped
}

type GroupSummary struct {
	ProtocolText    string
	ProcessText     string
	PIDText         string
	AddressText     string
	StateText       string
	DirectoryText   string
	SingleDirectory string
}

func SummarizeGroup(group PortGroup) GroupSummary {
	protocols := make([]string, 0, len(group.Usages))
	processes := make([]string, 0, len(group.Usages))
	pids := make([]string, 0, len(group.Usages))
	addresses := make([]string, 0, len(group.Usages))
	states := make([]string, 0, len(group.Usages))
	directories := make([]string, 0, len(group.Usages))

	for _, usage := range group.Usages {
		protocols = append(protocols, string(usage.Protocol))
		processes = append(processes, usage.DisplayCommand())
		pids = append(pids, fmt.Sprintf("%d", usage.PID))
		addresses = append(addresses, usage.Address)
		state := usage.State
		if state == "" {
			state = "-"
		}
		states = append(states, state)
		if usage.WorkingDirectory != "" {
			directories = append(directories, usage.WorkingDirectory)
		}
	}

	protocols = UniqueStrings(protocols)
	processes = UniqueStrings(processes)
	pids = UniqueStrings(pids)
	addresses = UniqueStrings(addresses)
	states = UniqueStrings(states)
	directories = UniqueStrings(directories)

	summary := GroupSummary{
		ProtocolText:  strings.Join(protocols, " / "),
		AddressText:   strings.Join(addresses, " / "),
		StateText:     strings.Join(states, " / "),
		DirectoryText: "-",
	}
	if len(processes) == 1 {
		summary.ProcessText = processes[0]
	} else if len(processes) > 1 {
		summary.ProcessText = fmt.Sprintf("%d 个进程", len(processes))
	} else {
		summary.ProcessText = "-"
	}
	if len(pids) == 1 {
		summary.PIDText = pids[0]
	} else if len(pids) > 1 {
		summary.PIDText = fmt.Sprintf("%d 项", len(pids))
	} else {
		summary.PIDText = "-"
	}
	switch len(addresses) {
	case 0:
		summary.AddressText = "-"
	case 1:
		summary.AddressText = addresses[0]
	default:
		summary.AddressText = fmt.Sprintf("%d 个地址", len(addresses))
	}
	switch len(directories) {
	case 0:
		summary.DirectoryText = "-"
	case 1:
		summary.DirectoryText = directories[0]
		summary.SingleDirectory = directories[0]
	default:
		summary.DirectoryText = fmt.Sprintf("%d 个目录", len(directories))
	}
	return summary
}

type PortRow struct {
	Key              string
	Port             int
	IsDetail         bool
	IsExpandable     bool
	Expanded         bool
	IsProjectRow     bool
	Primary          PortUsage
	Usages           []PortUsage
	ProtocolText     string
	ProcessText      string
	PIDText          string
	AddressText      string
	StateText        string
	DirectoryText    string
	SingleDirectory  string
	ExecutablePath   string
	WorkingDirectory string
}

func BuildPortRows(ports []PortUsage, expanded map[int]bool) []PortRow {
	groups := GroupPorts(ports)
	rows := make([]PortRow, 0, len(groups))
	for _, group := range groups {
		summary := SummarizeGroup(group)
		primary := PortUsage{}
		if len(group.Usages) > 0 {
			primary = group.Usages[0]
		}
		multiple := len(group.Usages) > 1
		isExpanded := multiple && expanded[group.Port]
		rows = append(rows, PortRow{
			Key:              fmt.Sprintf("group-%d", group.Port),
			Port:             group.Port,
			IsExpandable:     multiple,
			Expanded:         isExpanded,
			IsProjectRow:     primary.IsProjectService,
			Primary:          primary,
			Usages:           append([]PortUsage(nil), group.Usages...),
			ProtocolText:     summary.ProtocolText,
			ProcessText:      summary.ProcessText,
			PIDText:          summary.PIDText,
			AddressText:      summary.AddressText,
			StateText:        summary.StateText,
			DirectoryText:    summary.DirectoryText,
			SingleDirectory:  summary.SingleDirectory,
			ExecutablePath:   primary.ExecutablePath,
			WorkingDirectory: summary.SingleDirectory,
		})
		if !isExpanded {
			continue
		}
		for _, usage := range group.Usages {
			state := usage.State
			if state == "" {
				state = "-"
			}
			directory := usage.WorkingDirectory
			if directory == "" {
				directory = "-"
			}
			singleDirectory := usage.WorkingDirectory
			rows = append(rows, PortRow{
				Key:              fmt.Sprintf("detail-%d-%s", group.Port, usage.Identity()),
				Port:             group.Port,
				IsDetail:         true,
				IsProjectRow:     usage.IsProjectService,
				Primary:          usage,
				Usages:           []PortUsage{usage},
				ProtocolText:     string(usage.Protocol),
				ProcessText:      usage.DisplayCommand(),
				PIDText:          fmt.Sprintf("%d", usage.PID),
				AddressText:      usage.Address,
				StateText:        state,
				DirectoryText:    directory,
				SingleDirectory:  singleDirectory,
				ExecutablePath:   usage.ExecutablePath,
				WorkingDirectory: usage.WorkingDirectory,
			})
		}
	}
	return rows
}

func IsLocalListenAddress(address string) bool {
	trimmed := strings.ToLower(strings.TrimSpace(address))
	if trimmed == "" {
		return false
	}
	if trimmed == "*" || strings.Contains(trimmed, "localhost") {
		return true
	}
	if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
		trimmed = trimmed[1 : len(trimmed)-1]
	}
	if zone := strings.LastIndex(trimmed, "%"); zone >= 0 {
		trimmed = trimmed[:zone]
	}
	if strings.HasPrefix(trimmed, "127.") {
		return true
	}
	ip := net.ParseIP(trimmed)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsUnspecified() {
		return true
	}
	if v4 := ip.To4(); v4 != nil && v4[0] == 127 {
		return true
	}
	return false
}
