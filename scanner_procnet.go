package main

import (
	"encoding/binary"
	"encoding/hex"
	"net"
	"strconv"
	"strings"
)

type ProcNetEntry struct {
	Protocol PortProtocol
	Address  string
	Port     int
	State    string
	Inode    string
}

var procTCPStates = map[string]string{
	"01": "ESTABLISHED",
	"02": "SYN_SENT",
	"03": "SYN_RECV",
	"04": "FIN_WAIT1",
	"05": "FIN_WAIT2",
	"06": "TIME_WAIT",
	"07": "CLOSE",
	"08": "CLOSE_WAIT",
	"09": "LAST_ACK",
	"0A": "LISTEN",
	"0B": "CLOSING",
}

func ParseProcNet(protocol PortProtocol, data string) []ProcNetEntry {
	lines := splitLines(data)
	if len(lines) == 0 {
		return nil
	}
	result := make([]ProcNetEntry, 0, len(lines))
	for index, line := range lines {
		if index == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		address, port, ok := DecodeProcAddress(fields[1])
		if !ok {
			continue
		}
		state := ""
		if protocol == ProtocolTCP {
			state = procTCPStates[strings.ToUpper(fields[3])]
			if state == "" {
				continue
			}
		}
		result = append(result, ProcNetEntry{
			Protocol: protocol,
			Address:  address,
			Port:     port,
			State:    state,
			Inode:    fields[9],
		})
	}
	return result
}

func DecodeProcAddress(raw string) (address string, port int, ok bool) {
	separator := strings.LastIndex(raw, ":")
	if separator <= 0 || separator == len(raw)-1 {
		return "", 0, false
	}
	ipHex := raw[:separator]
	portHex := raw[separator+1:]
	portValue, err := strconv.ParseUint(portHex, 16, 16)
	if err != nil || portValue == 0 {
		return "", 0, false
	}
	ipBytes, ok := decodeProcIP(ipHex)
	if !ok {
		return "", 0, false
	}
	return net.IP(ipBytes).String(), int(portValue), true
}

func decodeProcIP(value string) ([]byte, bool) {
	if len(value) == 8 {
		raw, err := hex.DecodeString(value)
		if err != nil || len(raw) != 4 {
			return nil, false
		}
		word := binary.BigEndian.Uint32(raw)
		result := make([]byte, 4)
		binary.NativeEndian.PutUint32(result, word)
		return result, true
	}
	if len(value) == 32 {
		raw, err := hex.DecodeString(value)
		if err != nil || len(raw) != 16 {
			return nil, false
		}
		result := make([]byte, 16)
		for wordIndex := 0; wordIndex < 4; wordIndex++ {
			word := binary.BigEndian.Uint32(raw[wordIndex*4 : wordIndex*4+4])
			binary.NativeEndian.PutUint32(result[wordIndex*4:wordIndex*4+4], word)
		}
		return result, true
	}
	return nil, false
}
