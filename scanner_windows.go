//go:build windows

package main

import (
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	iphlpapiDLL         = windows.NewLazySystemDLL("iphlpapi.dll")
	getExtendedTcpTable = iphlpapiDLL.NewProc("GetExtendedTcpTable")
	getExtendedUdpTable = iphlpapiDLL.NewProc("GetExtendedUdpTable")
)

const (
	tcpTableOwnerPIDListener = 3
	udpTableOwnerPID         = 1
)

type windowsScanner struct{}

func newPlatformScanner() PortScanner {
	return windowsScanner{}
}

type windowsSnapshotProcess struct {
	PID  uint32
	PPID uint32
	Name string
}

type windowsProcessDetails struct {
	Name    string
	User    string
	ExePath string
	CWD     string
}

func (windowsScanner) Scan() (PortScanResult, error) {
	sockets, rawCount, err := fetchWindowsSockets()
	if err != nil {
		return PortScanResult{}, err
	}
	snapshot := snapshotWindowsProcesses()
	detailsCache := make(map[uint32]windowsProcessDetails)
	env := DefaultClassifyEnv()
	ports := make([]PortUsage, 0, len(sockets))

	for _, socket := range sockets {
		pid := int(socket.PID)
		details, ok := detailsCache[socket.PID]
		if !ok {
			details = getWindowsProcessDetails(socket.PID, snapshot[socket.PID])
			detailsCache[socket.PID] = details
		}
		command := CleanProcessName(details.Name)
		if command == "" {
			if pid == 0 {
				command = "System"
			} else {
				command = "未知进程"
			}
		}
		parentCommand := ""
		if parent, ok := snapshot[socket.PID]; ok {
			if parentInfo, exists := snapshot[parent.PPID]; exists {
				parentCommand = CleanProcessName(parentInfo.Name)
			}
		}
		usage := PortUsage{
			Command:          command,
			PID:              pid,
			User:             details.User,
			Protocol:         socket.Protocol,
			Address:          socket.Address,
			Port:             socket.Port,
			State:            "LISTEN",
			ExecutablePath:   details.ExePath,
			WorkingDirectory: details.CWD,
			ParentCommand:    parentCommand,
		}
		if socket.Protocol == ProtocolUDP {
			usage.State = ""
		}
		usage.ID = usage.Identity()
		usage.IsProjectService = ClassifyProjectService(usage, env)
		ports = append(ports, usage)
	}
	ports = NormalizePorts(ports)
	return PortScanResult{
		Ports:      ports,
		RawCount:   rawCount,
		Diagnostic: fmt.Sprintf("raw %d sockets, parsed %d ports", rawCount, len(ports)),
	}, nil
}

func (windowsScanner) Terminate(pids []int) error {
	unique := uniqueSafePIDs(pids)
	if len(unique) == 0 {
		return nil
	}
	failures := make([]string, 0)
	for _, pid := range unique {
		if terminateWindowsPID(pid) != nil {
			failures = append(failures, fmt.Sprintf("PID %d", pid))
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("关闭端口服务失败：%s（可能需要管理员权限）", strings.Join(failures, "、"))
	}
	return nil
}

func terminateWindowsPID(pid int) error {
	pidText := strconv.Itoa(pid)
	run := func(arguments ...string) error {
		cmd := exec.Command("taskkill.exe", arguments...)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		return cmd.Run()
	}
	if err := run("/PID", pidText, "/T"); err == nil {
		return nil
	}
	return run("/PID", pidText, "/T", "/F")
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

func fetchWindowsSockets() ([]WinSocket, int, error) {
	result := make([]WinSocket, 0)
	rawCount := 0
	allFailed := true
	var lastErr error

	tables := []struct {
		proc       *windows.LazyProc
		family     uint32
		tableClass uint32
		tcp        bool
	}{
		{getExtendedTcpTable, winAFInet, tcpTableOwnerPIDListener, true},
		{getExtendedTcpTable, winAFInet6, tcpTableOwnerPIDListener, true},
		{getExtendedUdpTable, winAFInet, udpTableOwnerPID, false},
		{getExtendedUdpTable, winAFInet6, udpTableOwnerPID, false},
	}
	for _, table := range tables {
		data, err := callExtendedSocketTable(table.proc, table.family, table.tableClass)
		if err != nil {
			lastErr = err
			continue
		}
		allFailed = false
		if len(data) == 0 {
			continue
		}
		var parsed []WinSocket
		if table.tcp {
			parsed, err = ParseWinTCPTable(table.family, data)
		} else {
			parsed, err = ParseWinUDPTable(table.family, data)
		}
		if err != nil {
			lastErr = err
			continue
		}
		rawCount += len(parsed)
		result = append(result, parsed...)
	}
	if allFailed && lastErr != nil {
		return nil, 0, fmt.Errorf("无法读取 Windows 网络端点：%w", lastErr)
	}
	return result, rawCount, nil
}

func callExtendedSocketTable(proc *windows.LazyProc, family, tableClass uint32) ([]byte, error) {
	if err := proc.Find(); err != nil {
		return nil, err
	}
	var size uint32
	result, _, _ := proc.Call(0, uintptr(unsafe.Pointer(&size)), 1, uintptr(family), uintptr(tableClass), 0)
	if result == 0 && size == 0 {
		return nil, nil
	}
	if result != 0 && result != uintptr(windows.ERROR_INSUFFICIENT_BUFFER) {
		return nil, windows.Errno(result)
	}
	if size == 0 {
		return nil, nil
	}
	buffer := make([]byte, size)
	result, _, _ = proc.Call(
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(unsafe.Pointer(&size)),
		1,
		uintptr(family),
		uintptr(tableClass),
		0,
	)
	if result != 0 {
		return nil, windows.Errno(result)
	}
	return buffer[:size], nil
}

func snapshotWindowsProcesses() map[uint32]windowsSnapshotProcess {
	result := make(map[uint32]windowsSnapshotProcess)
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return result
	}
	defer windows.CloseHandle(snapshot)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snapshot, &entry); err != nil {
		return result
	}
	for {
		result[entry.ProcessID] = windowsSnapshotProcess{
			PID:  entry.ProcessID,
			PPID: entry.ParentProcessID,
			Name: windows.UTF16ToString(entry.ExeFile[:]),
		}
		if err := windows.Process32Next(snapshot, &entry); err != nil {
			if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
				break
			}
			break
		}
	}
	return result
}

func getWindowsProcessDetails(pid uint32, snapshot windowsSnapshotProcess) windowsProcessDetails {
	details := windowsProcessDetails{Name: snapshot.Name}
	if pid == 0 {
		return details
	}
	accessModes := []uint32{
		windows.PROCESS_QUERY_INFORMATION | windows.PROCESS_VM_READ,
		windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.PROCESS_VM_READ,
		windows.PROCESS_QUERY_LIMITED_INFORMATION,
	}
	var handle windows.Handle
	var err error
	for _, access := range accessModes {
		handle, err = windows.OpenProcess(access, false, pid)
		if err == nil {
			break
		}
	}
	if err != nil {
		return details
	}
	defer windows.CloseHandle(handle)

	imageBuffer := make([]uint16, windows.MAX_LONG_PATH)
	imageLength := uint32(len(imageBuffer))
	if err := windows.QueryFullProcessImageName(handle, 0, &imageBuffer[0], &imageLength); err == nil {
		details.ExePath = windows.UTF16ToString(imageBuffer[:imageLength])
	}
	if owner, err := windowsProcessOwner(handle); err == nil {
		details.User = owner
	}
	if cwd, err := windowsProcessCWD(handle); err == nil {
		details.CWD = cwd
	}
	return details
}

func windowsProcessOwner(handle windows.Handle) (string, error) {
	var token windows.Token
	if err := windows.OpenProcessToken(handle, windows.TOKEN_QUERY, &token); err != nil {
		return "", err
	}
	defer token.Close()
	var needed uint32
	err := windows.GetTokenInformation(token, windows.TokenUser, nil, 0, &needed)
	if err != nil && !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return "", err
	}
	if needed == 0 {
		return "", fmt.Errorf("令牌用户信息为空")
	}
	buffer := make([]byte, needed)
	if err := windows.GetTokenInformation(token, windows.TokenUser, &buffer[0], needed, &needed); err != nil {
		return "", err
	}
	tokenUser := (*windows.Tokenuser)(unsafe.Pointer(&buffer[0]))
	if tokenUser.User.Sid == nil {
		return "", fmt.Errorf("令牌缺少用户 SID")
	}
	nameBuffer := make([]uint16, 512)
	domainBuffer := make([]uint16, 512)
	nameLength := uint32(len(nameBuffer))
	domainLength := uint32(len(domainBuffer))
	var sidType uint32
	if err := windows.LookupAccountSid(
		nil,
		tokenUser.User.Sid,
		&nameBuffer[0],
		&nameLength,
		&domainBuffer[0],
		&domainLength,
		&sidType,
	); err != nil {
		return "", err
	}
	name := windows.UTF16ToString(nameBuffer[:nameLength])
	domain := windows.UTF16ToString(domainBuffer[:domainLength])
	if domain != "" && name != "" {
		return domain + `\` + name, nil
	}
	return name, nil
}

func windowsProcessCWD(handle windows.Handle) (string, error) {
	var info struct {
		Reserved1      uintptr
		PebBaseAddress uintptr
		Reserved2      [2]uintptr
		UniqueProcess  uintptr
		Reserved3      uintptr
	}
	var returned uint32
	if err := windows.NtQueryInformationProcess(
		handle,
		windows.ProcessBasicInformation,
		unsafe.Pointer(&info),
		uint32(unsafe.Sizeof(info)),
		&returned,
	); err != nil {
		return "", err
	}
	if info.PebBaseAddress == 0 {
		return "", fmt.Errorf("进程缺少 PEB")
	}
	pointerSize := targetProcessPointerSize(handle)
	paramsPointerOffset := uintptr(0x20)
	currentDirectoryOffset := 0x38
	bufferPointerDelta := 8
	if pointerSize == 4 {
		paramsPointerOffset = 0x10
		currentDirectoryOffset = 0x24
		bufferPointerDelta = 4
	}
	paramsPointer, err := readWindowsPointer(handle, info.PebBaseAddress+paramsPointerOffset, pointerSize)
	if err != nil {
		return "", err
	}
	params := make([]byte, 0x100)
	if err := windows.ReadProcessMemory(handle, paramsPointer, &params[0], uintptr(len(params)), nil); err != nil {
		return "", err
	}
	length := int(binary.LittleEndian.Uint16(params[currentDirectoryOffset : currentDirectoryOffset+2]))
	if length <= 0 || length > 32768 {
		return "", fmt.Errorf("无效的工作目录长度")
	}
	bufferPointer, err := readWindowsPointerFromBytes(params, currentDirectoryOffset+bufferPointerDelta, pointerSize)
	if err != nil {
		return "", err
	}
	raw := make([]byte, length)
	if err := windows.ReadProcessMemory(handle, bufferPointer, &raw[0], uintptr(len(raw)), nil); err != nil {
		return "", err
	}
	utf16 := make([]uint16, length/2)
	for i := range utf16 {
		utf16[i] = binary.LittleEndian.Uint16(raw[i*2 : i*2+2])
	}
	return windows.UTF16ToString(utf16), nil
}

func targetProcessPointerSize(handle windows.Handle) int {
	native := int(unsafe.Sizeof(uintptr(0)))
	if native == 4 {
		return 4
	}
	var processMachine, nativeMachine uint16
	if err := windows.IsWow64Process2(handle, &processMachine, &nativeMachine); err == nil {
		if processMachine == pe.IMAGE_FILE_MACHINE_I386 {
			return 4
		}
		return native
	}
	var wow64 bool
	if err := windows.IsWow64Process(handle, &wow64); err == nil && wow64 {
		return 4
	}
	return native
}

func readWindowsPointer(handle windows.Handle, address uintptr, pointerSize int) (uintptr, error) {
	raw := make([]byte, pointerSize)
	if err := windows.ReadProcessMemory(handle, address, &raw[0], uintptr(pointerSize), nil); err != nil {
		return 0, err
	}
	return readWindowsPointerFromBytes(raw, 0, pointerSize)
}

func readWindowsPointerFromBytes(raw []byte, offset, pointerSize int) (uintptr, error) {
	if pointerSize == 4 {
		if len(raw) < offset+4 {
			return 0, fmt.Errorf("指针缓冲区长度不足")
		}
		return uintptr(binary.LittleEndian.Uint32(raw[offset : offset+4])), nil
	}
	if len(raw) < offset+8 {
		return 0, fmt.Errorf("指针缓冲区长度不足")
	}
	return uintptr(binary.LittleEndian.Uint64(raw[offset : offset+8])), nil
}
