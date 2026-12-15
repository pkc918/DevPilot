package main

import (
	"encoding/binary"
	"net"
	"reflect"
	"testing"
)

func TestParseLsofNetwork(t *testing.T) {
	output := `p101
cnode
u501
R1
f22
PTCP
n127.0.0.1:3000
TST=LISTEN
p102
cpostgres
u502
R1
f7
PUDP
n*:5432
f8
PTCP
n[::1]:5432
TST=LISTEN
`
	scan := ParseLsofNetwork(output)
	if len(scan.Ports) != 3 {
		t.Fatalf("parsed %d ports: %+v", len(scan.Ports), scan.Ports)
	}
	if scan.Processes[101].Command != "node" || scan.Processes[101].PPID != 1 || scan.Processes[101].UID != "501" {
		t.Fatalf("process 101 = %+v", scan.Processes[101])
	}
	if scan.Processes[102].Command != "postgres" || scan.Processes[102].UID != "502" {
		t.Fatalf("process 102 = %+v", scan.Processes[102])
	}

	var foundTCP, foundUDP bool
	for _, port := range scan.Ports {
		if port.Protocol == ProtocolTCP && port.Port == 3000 && port.Address == "127.0.0.1" && port.State == "LISTEN" {
			foundTCP = true
		}
		if port.Protocol == ProtocolUDP && port.Port == 5432 && port.Address == "*" && port.State == "" {
			foundUDP = true
		}
	}
	if !foundTCP || !foundUDP {
		t.Fatalf("missing parsed endpoints: %+v", scan.Ports)
	}
}

func TestParseLsofEndpoint(t *testing.T) {
	tests := []struct {
		input   string
		address string
		port    int
		ok      bool
	}{
		{"*:80", "*", 80, true},
		{"127.0.0.1:3000", "127.0.0.1", 3000, true},
		{"[::1]:5173", "[::1]", 5173, true},
		{"127.0.0.1:8080->10.0.0.2:50000", "127.0.0.1", 8080, true},
		{"bad", "", 0, false},
		{"127.0.0.1:99999", "", 0, false},
	}
	for _, tc := range tests {
		address, port, ok := ParseLsofEndpoint(tc.input)
		if ok != tc.ok || address != tc.address || port != tc.port {
			t.Errorf("ParseLsofEndpoint(%q) = (%q, %d, %v)", tc.input, address, port, ok)
		}
	}
}

func TestParseLsofDetailsAndCommands(t *testing.T) {
	details := ParseLsofFileDetails(`p101
fcwd
n/Users/dev/site
ftxt
n/usr/local/bin/node
ftxt
n/usr/lib/dyld
p102
fcwd
n/Users/dev/api
ftxt
n/usr/local/bin/postgres
`)
	if details[101].WorkingDirectory != "/Users/dev/site" || details[101].ExecutablePath != "/usr/local/bin/node" {
		t.Fatalf("details 101 = %+v", details[101])
	}
	if details[102].ExecutablePath != "/usr/local/bin/postgres" {
		t.Fatalf("details 102 = %+v", details[102])
	}

	commands := ParseLsofCommands("p1\ncnode\np2\ncnpm\n")
	if !reflect.DeepEqual(commands, map[int]string{1: "node", 2: "npm"}) {
		t.Fatalf("commands = %+v", commands)
	}
}

func TestParseProcNetIPv4AndIPv6(t *testing.T) {
	data := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:0BB8 00000000:0000 0A 00000000:00000000 00:00000000 00000000 501 0 12345 1 0000000000000000 100 0 0 10 0
   1: 00000000000000000000000001000000:0050 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000 501 0 67890 1 0
   2: 0100007F:1F90 0100007F:C350 01 00000000:00000000 00:00000000 00000000 501 0 22222 1 0
`
	entries := ParseProcNet(ProtocolTCP, data)
	if len(entries) != 3 {
		t.Fatalf("parsed %d entries: %+v", len(entries), entries)
	}
	if entries[0].Address != "127.0.0.1" || entries[0].Port != 3000 || entries[0].State != "LISTEN" || entries[0].Inode != "12345" {
		t.Fatalf("IPv4 entry = %+v", entries[0])
	}
	if entries[1].Address != "::1" || entries[1].Port != 80 || entries[1].State != "LISTEN" {
		t.Fatalf("IPv6 entry = %+v", entries[1])
	}
	if entries[2].State != "ESTABLISHED" {
		t.Fatalf("established state = %q", entries[2].State)
	}
	if entries := ParseProcNet(ProtocolUDP, data); len(entries) != 3 || entries[0].State != "" {
		t.Fatalf("UDP entries = %+v", entries)
	}
	if _, _, ok := DecodeProcAddress("bad"); ok {
		t.Fatal("invalid /proc address decoded")
	}
}

func TestParseWindowsSocketTables(t *testing.T) {
	const winTCPStateListen = 2
	tcp4 := make([]byte, 4+24)
	binary.LittleEndian.PutUint32(tcp4[:4], 1)
	row := tcp4[4:]
	binary.LittleEndian.PutUint32(row[0:4], winTCPStateListen)
	copy(row[4:8], net.ParseIP("127.0.0.1").To4())
	binary.BigEndian.PutUint16(row[8:10], 3000)
	binary.LittleEndian.PutUint32(row[20:24], 991)
	tcpRows, err := ParseWinTCPTable(winAFInet, tcp4)
	if err != nil {
		t.Fatal(err)
	}
	if len(tcpRows) != 1 || tcpRows[0].Address != "127.0.0.1" || tcpRows[0].Port != 3000 || tcpRows[0].PID != 991 {
		t.Fatalf("TCP4 rows = %+v", tcpRows)
	}

	tcp6 := make([]byte, 4+56)
	binary.LittleEndian.PutUint32(tcp6[:4], 1)
	row6 := tcp6[4:]
	copy(row6[0:16], net.ParseIP("::1").To16())
	binary.BigEndian.PutUint16(row6[20:22], 5432)
	binary.LittleEndian.PutUint32(row6[52:56], 992)
	tcp6Rows, err := ParseWinTCPTable(winAFInet6, tcp6)
	if err != nil {
		t.Fatal(err)
	}
	if len(tcp6Rows) != 1 || tcp6Rows[0].Address != "::1" || tcp6Rows[0].Port != 5432 || tcp6Rows[0].PID != 992 {
		t.Fatalf("TCP6 rows = %+v", tcp6Rows)
	}

	udp4 := make([]byte, 4+12)
	binary.LittleEndian.PutUint32(udp4[:4], 1)
	urow := udp4[4:]
	copy(urow[0:4], net.ParseIP("0.0.0.0").To4())
	binary.BigEndian.PutUint16(urow[4:6], 5353)
	binary.LittleEndian.PutUint32(urow[8:12], 993)
	udpRows, err := ParseWinUDPTable(winAFInet, udp4)
	if err != nil {
		t.Fatal(err)
	}
	if len(udpRows) != 1 || udpRows[0].Address != "0.0.0.0" || udpRows[0].Port != 5353 || udpRows[0].PID != 993 {
		t.Fatalf("UDP4 rows = %+v", udpRows)
	}

	udp6 := make([]byte, 4+28)
	binary.LittleEndian.PutUint32(udp6[:4], 1)
	urow6 := udp6[4:]
	copy(urow6[0:16], net.ParseIP("::").To16())
	binary.BigEndian.PutUint16(urow6[20:22], 53)
	binary.LittleEndian.PutUint32(urow6[24:28], 994)
	udp6Rows, err := ParseWinUDPTable(winAFInet6, udp6)
	if err != nil {
		t.Fatal(err)
	}
	if len(udp6Rows) != 1 || udp6Rows[0].Address != "::" || udp6Rows[0].Port != 53 || udp6Rows[0].PID != 994 {
		t.Fatalf("UDP6 rows = %+v", udp6Rows)
	}

	if _, err := ParseWinTCPTable(winAFInet, []byte{1, 0, 0, 0}); err == nil {
		t.Fatal("truncated TCP table was accepted")
	}
	if _, err := ParseWinUDPTable(winAFInet6, []byte{1, 0, 0, 0}); err == nil {
		t.Fatal("truncated UDP table was accepted")
	}
}
