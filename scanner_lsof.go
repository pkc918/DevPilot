package main

import (
	"strconv"
	"strings"
)

type LsofProcess struct {
	PID     int
	PPID    int
	Command string
	UID     string
}

type LsofScan struct {
	Ports     []PortUsage
	Processes map[int]LsofProcess
}

func ParseLsofNetwork(output string) LsofScan {
	result := LsofScan{Processes: make(map[int]LsofProcess)}
	seen := make(map[string]struct{})
	current := LsofProcess{}
	currentProtocol := PortProtocol("")
	currentState := ""

	for _, line := range splitLines(output) {
		if line == "" {
			continue
		}
		marker := line[0]
		value := line[1:]
		switch marker {
		case 'p':
			pid, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				current = LsofProcess{}
				continue
			}
			current = LsofProcess{PID: pid}
			currentProtocol = ""
			currentState = ""
		case 'R':
			ppid, _ := strconv.Atoi(strings.TrimSpace(value))
			current.PPID = ppid
		case 'c':
			current.Command = value
		case 'u':
			current.UID = strings.TrimSpace(value)
		case 'f':
			currentProtocol = ""
			currentState = ""
		case 'P':
			switch strings.ToUpper(strings.TrimSpace(value)) {
			case "TCP":
				currentProtocol = ProtocolTCP
				currentState = ""
			case "UDP":
				currentProtocol = ProtocolUDP
				currentState = ""
			default:
				currentProtocol = ""
			}
		case 'T':
			if strings.HasPrefix(value, "ST=") {
				currentState = strings.TrimPrefix(value, "ST=")
			}
		case 'n':
			if currentProtocol == "" || current.PID <= 0 {
				continue
			}
			address, port, ok := ParseLsofEndpoint(value)
			if !ok {
				continue
			}
			state := currentState
			if currentProtocol == ProtocolUDP {
				state = ""
			} else if state == "" {
				state = "LISTEN"
			}
			usage := PortUsage{
				Command:  current.Command,
				PID:      current.PID,
				User:     current.UID,
				Protocol: currentProtocol,
				Address:  address,
				Port:     port,
				State:    state,
			}
			usage.ID = usage.Identity()
			if _, exists := seen[usage.ID]; exists {
				continue
			}
			seen[usage.ID] = struct{}{}
			result.Ports = append(result.Ports, usage)
			if current.PID > 0 {
				result.Processes[current.PID] = current
			}
		}
	}
	result.Ports = NormalizePorts(result.Ports)
	return result
}

func ParseLsofEndpoint(text string) (address string, port int, ok bool) {
	endpoint := text
	if index := strings.Index(endpoint, "->"); index >= 0 {
		endpoint = endpoint[:index]
	}
	endpoint = strings.TrimSpace(endpoint)
	separator := strings.LastIndex(endpoint, ":")
	if separator < 0 {
		return "", 0, false
	}
	portValue, err := strconv.Atoi(endpoint[separator+1:])
	if err != nil || portValue <= 0 || portValue > 65535 {
		return "", 0, false
	}
	address = endpoint[:separator]
	if address == "" {
		address = "*"
	}
	return address, portValue, true
}

type LsofFileDetails struct {
	WorkingDirectory string
	ExecutablePath   string
}

func ParseLsofFileDetails(output string) map[int]LsofFileDetails {
	result := make(map[int]LsofFileDetails)
	currentPID := 0
	currentFD := ""
	for _, line := range splitLines(output) {
		if line == "" {
			continue
		}
		marker := line[0]
		value := line[1:]
		switch marker {
		case 'p':
			currentPID, _ = strconv.Atoi(strings.TrimSpace(value))
			currentFD = ""
		case 'f':
			currentFD = value
		case 'n':
			if currentPID <= 0 || value == "" {
				continue
			}
			details := result[currentPID]
			switch currentFD {
			case "cwd":
				details.WorkingDirectory = value
			case "txt":
				if details.ExecutablePath == "" && value != "/usr/lib/dyld" {
					details.ExecutablePath = value
				}
			}
			result[currentPID] = details
		}
	}
	return result
}

func ParseLsofCommands(output string) map[int]string {
	result := make(map[int]string)
	currentPID := 0
	for _, line := range splitLines(output) {
		if line == "" {
			continue
		}
		marker := line[0]
		value := line[1:]
		switch marker {
		case 'p':
			currentPID, _ = strconv.Atoi(strings.TrimSpace(value))
		case 'c':
			if currentPID > 0 && value != "" {
				result[currentPID] = value
			}
		}
	}
	return result
}

func splitLines(value string) []string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	return strings.Split(value, "\n")
}

func countNonEmptyLines(value string) int {
	count := 0
	for _, line := range splitLines(value) {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}
