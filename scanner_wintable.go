package main

import (
	"encoding/binary"
	"fmt"
	"net"
)

const (
	winAFInet  = 2
	winAFInet6 = 23
)

type WinSocket struct {
	Protocol PortProtocol
	Address  string
	Port     int
	PID      uint32
}

func ParseWinTCPTable(family uint32, data []byte) ([]WinSocket, error) {
	rowSize := 24
	if family == winAFInet6 {
		rowSize = 56
	}
	if len(data) < 4 {
		return nil, fmt.Errorf("Windows TCP 表头不完整")
	}
	count := int(binary.LittleEndian.Uint32(data[:4]))
	if count < 0 || len(data) < 4+count*rowSize {
		return nil, fmt.Errorf("Windows TCP 表长度无效")
	}
	result := make([]WinSocket, 0, count)
	for i := 0; i < count; i++ {
		row := data[4+i*rowSize : 4+(i+1)*rowSize]
		var address string
		var portOffset, pidOffset int
		if family == winAFInet6 {
			ip := net.IP(append([]byte(nil), row[0:16]...))
			address = ip.String()
			scope := binary.LittleEndian.Uint32(row[16:20])
			if scope != 0 && !ip.IsUnspecified() {
				address = fmt.Sprintf("%s%%%d", address, scope)
			}
			portOffset = 20
			pidOffset = 52
		} else {
			address = net.IPv4(row[4], row[5], row[6], row[7]).String()
			portOffset = 8
			pidOffset = 20
		}
		port := int(binary.BigEndian.Uint16(row[portOffset : portOffset+2]))
		if port == 0 {
			continue
		}
		pid := binary.LittleEndian.Uint32(row[pidOffset : pidOffset+4])
		result = append(result, WinSocket{
			Protocol: ProtocolTCP,
			Address:  address,
			Port:     port,
			PID:      pid,
		})
	}
	return result, nil
}

func ParseWinUDPTable(family uint32, data []byte) ([]WinSocket, error) {
	rowSize := 12
	if family == winAFInet6 {
		rowSize = 28
	}
	if len(data) < 4 {
		return nil, fmt.Errorf("Windows UDP 表头不完整")
	}
	count := int(binary.LittleEndian.Uint32(data[:4]))
	if count < 0 || len(data) < 4+count*rowSize {
		return nil, fmt.Errorf("Windows UDP 表长度无效")
	}
	result := make([]WinSocket, 0, count)
	for i := 0; i < count; i++ {
		row := data[4+i*rowSize : 4+(i+1)*rowSize]
		var address string
		var portOffset, pidOffset int
		if family == winAFInet6 {
			ip := net.IP(append([]byte(nil), row[0:16]...))
			address = ip.String()
			scope := binary.LittleEndian.Uint32(row[16:20])
			if scope != 0 && !ip.IsUnspecified() {
				address = fmt.Sprintf("%s%%%d", address, scope)
			}
			portOffset = 20
			pidOffset = 24
		} else {
			address = net.IPv4(row[0], row[1], row[2], row[3]).String()
			portOffset = 4
			pidOffset = 8
		}
		port := int(binary.BigEndian.Uint16(row[portOffset : portOffset+2]))
		if port == 0 {
			continue
		}
		pid := binary.LittleEndian.Uint32(row[pidOffset : pidOffset+4])
		result = append(result, WinSocket{
			Protocol: ProtocolUDP,
			Address:  address,
			Port:     port,
			PID:      pid,
		})
	}
	return result, nil
}
