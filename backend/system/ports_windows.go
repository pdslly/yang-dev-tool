//go:build windows

package system

import (
	"encoding/binary"
	"fmt"
	"net"
	"sort"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	iphlpapi                = windows.NewLazySystemDLL("iphlpapi.dll")
	procGetExtendedTcpTable = iphlpapi.NewProc("GetExtendedTcpTable")
	procGetExtendedUdpTable = iphlpapi.NewProc("GetExtendedUdpTable")
)

const (
	afInet  = 2
	afInet6 = 23

	tcpTableOwnerPidAll = 5
	udpTableOwnerPid    = 1
)

type mibTcpRowOwnerPid struct {
	State      uint32
	LocalAddr  uint32
	LocalPort  uint32
	RemoteAddr uint32
	RemotePort uint32
	OwningPid  uint32
}

type mibTcp6RowOwnerPid struct {
	LocalAddr     [16]byte
	LocalScopeId  uint32
	LocalPort     uint32
	RemoteAddr    [16]byte
	RemoteScopeId uint32
	RemotePort    uint32
	State         uint32
	OwningPid     uint32
}

type mibUdpRowOwnerPid struct {
	LocalAddr uint32
	LocalPort uint32
	OwningPid uint32
}

type mibUdp6RowOwnerPid struct {
	LocalAddr    [16]byte
	LocalScopeId uint32
	LocalPort    uint32
	OwningPid    uint32
}

func ntohs(port uint32) uint16 {
	p := uint16(port & 0xFFFF)
	return (p >> 8) | (p << 8)
}

func ipv4FromUint32(addr uint32) string {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, addr)
	return net.IP(b).String()
}

func tcpStateName(state uint32) string {
	switch state {
	case 1:
		return "CLOSED"
	case 2:
		return "LISTEN"
	case 3:
		return "SYN_SENT"
	case 4:
		return "SYN_RCVD"
	case 5:
		return "ESTABLISHED"
	case 6:
		return "FIN_WAIT1"
	case 7:
		return "FIN_WAIT2"
	case 8:
		return "CLOSE_WAIT"
	case 9:
		return "CLOSING"
	case 10:
		return "LAST_ACK"
	case 11:
		return "TIME_WAIT"
	case 12:
		return "DELETE_TCB"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", state)
	}
}

func listPortsPlatform() ([]PortEntry, error) {
	procMap := buildProcessInfoMap()
	var entries []PortEntry

	if tcp4, err := getTcp4Table(procMap); err == nil {
		entries = append(entries, tcp4...)
	}
	if tcp6, err := getTcp6Table(procMap); err == nil {
		entries = append(entries, tcp6...)
	}
	if udp4, err := getUdp4Table(procMap); err == nil {
		entries = append(entries, udp4...)
	}
	if udp6, err := getUdp6Table(procMap); err == nil {
		entries = append(entries, udp6...)
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].State == "LISTEN" && entries[j].State != "LISTEN" {
			return true
		}
		if entries[i].State != "LISTEN" && entries[j].State == "LISTEN" {
			return false
		}
		if entries[i].Port != entries[j].Port {
			return entries[i].Port < entries[j].Port
		}
		return entries[i].Protocol < entries[j].Protocol
	})

	return entries, nil
}

func fillProcessMeta(e *PortEntry, procMap map[uint32]procMeta) {
	if e.PID == 0 {
		e.ProcessName = "System Idle"
		return
	}
	if e.PID == 4 {
		e.ProcessName = "System"
		return
	}
	if meta, ok := procMap[e.PID]; ok {
		e.ProcessName = meta.Name
		e.ProcessPath = meta.Path
	} else {
		e.ProcessName = fmt.Sprintf("PID %d", e.PID)
	}
}

func getTcp4Table(procMap map[uint32]procMeta) ([]PortEntry, error) {
	var size uint32
	procGetExtendedTcpTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, afInet, tcpTableOwnerPidAll, 0)
	if size == 0 {
		return nil, nil
	}
	buf := make([]byte, size)
	ret, _, _ := procGetExtendedTcpTable.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		afInet,
		tcpTableOwnerPidAll,
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("GetExtendedTcpTable(IPv4) failed: %d", ret)
	}

	numEntries := *(*uint32)(unsafe.Pointer(&buf[0]))
	rowSize := unsafe.Sizeof(mibTcpRowOwnerPid{})
	base := unsafe.Add(unsafe.Pointer(&buf[0]), unsafe.Sizeof(numEntries))

	out := make([]PortEntry, 0, numEntries)
	for i := uint32(0); i < numEntries; i++ {
		row := (*mibTcpRowOwnerPid)(unsafe.Add(base, uintptr(i)*rowSize))
		entry := PortEntry{
			Port:       ntohs(row.LocalPort),
			Protocol:   "TCP",
			PID:        row.OwningPid,
			Address:    ipv4FromUint32(row.LocalAddr),
			RemoteAddr: fmt.Sprintf("%s:%d", ipv4FromUint32(row.RemoteAddr), ntohs(row.RemotePort)),
			State:      tcpStateName(row.State),
		}
		fillProcessMeta(&entry, procMap)
		out = append(out, entry)
	}
	return out, nil
}

func getTcp6Table(procMap map[uint32]procMeta) ([]PortEntry, error) {
	var size uint32
	procGetExtendedTcpTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, afInet6, tcpTableOwnerPidAll, 0)
	if size == 0 {
		return nil, nil
	}
	buf := make([]byte, size)
	ret, _, _ := procGetExtendedTcpTable.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		afInet6,
		tcpTableOwnerPidAll,
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("GetExtendedTcpTable(IPv6) failed: %d", ret)
	}

	numEntries := *(*uint32)(unsafe.Pointer(&buf[0]))
	rowSize := unsafe.Sizeof(mibTcp6RowOwnerPid{})
	base := unsafe.Add(unsafe.Pointer(&buf[0]), unsafe.Sizeof(numEntries))

	out := make([]PortEntry, 0, numEntries)
	for i := uint32(0); i < numEntries; i++ {
		row := (*mibTcp6RowOwnerPid)(unsafe.Add(base, uintptr(i)*rowSize))
		entry := PortEntry{
			Port:       ntohs(row.LocalPort),
			Protocol:   "TCP6",
			PID:        row.OwningPid,
			Address:    net.IP(row.LocalAddr[:]).String(),
			RemoteAddr: fmt.Sprintf("[%s]:%d", net.IP(row.RemoteAddr[:]).String(), ntohs(row.RemotePort)),
			State:      tcpStateName(row.State),
		}
		fillProcessMeta(&entry, procMap)
		out = append(out, entry)
	}
	return out, nil
}

func getUdp4Table(procMap map[uint32]procMeta) ([]PortEntry, error) {
	var size uint32
	procGetExtendedUdpTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, afInet, udpTableOwnerPid, 0)
	if size == 0 {
		return nil, nil
	}
	buf := make([]byte, size)
	ret, _, _ := procGetExtendedUdpTable.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		afInet,
		udpTableOwnerPid,
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("GetExtendedUdpTable(IPv4) failed: %d", ret)
	}

	numEntries := *(*uint32)(unsafe.Pointer(&buf[0]))
	rowSize := unsafe.Sizeof(mibUdpRowOwnerPid{})
	base := unsafe.Add(unsafe.Pointer(&buf[0]), unsafe.Sizeof(numEntries))

	out := make([]PortEntry, 0, numEntries)
	for i := uint32(0); i < numEntries; i++ {
		row := (*mibUdpRowOwnerPid)(unsafe.Add(base, uintptr(i)*rowSize))
		entry := PortEntry{
			Port:     ntohs(row.LocalPort),
			Protocol: "UDP",
			PID:      row.OwningPid,
			Address:  ipv4FromUint32(row.LocalAddr),
			State:    "BOUND",
		}
		fillProcessMeta(&entry, procMap)
		out = append(out, entry)
	}
	return out, nil
}

func getUdp6Table(procMap map[uint32]procMeta) ([]PortEntry, error) {
	var size uint32
	procGetExtendedUdpTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, afInet6, udpTableOwnerPid, 0)
	if size == 0 {
		return nil, nil
	}
	buf := make([]byte, size)
	ret, _, _ := procGetExtendedUdpTable.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		afInet6,
		udpTableOwnerPid,
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("GetExtendedUdpTable(IPv6) failed: %d", ret)
	}

	numEntries := *(*uint32)(unsafe.Pointer(&buf[0]))
	rowSize := unsafe.Sizeof(mibUdp6RowOwnerPid{})
	base := unsafe.Add(unsafe.Pointer(&buf[0]), unsafe.Sizeof(numEntries))

	out := make([]PortEntry, 0, numEntries)
	for i := uint32(0); i < numEntries; i++ {
		row := (*mibUdp6RowOwnerPid)(unsafe.Add(base, uintptr(i)*rowSize))
		entry := PortEntry{
			Port:     ntohs(row.LocalPort),
			Protocol: "UDP6",
			PID:      row.OwningPid,
			Address:  net.IP(row.LocalAddr[:]).String(),
			State:    "BOUND",
		}
		fillProcessMeta(&entry, procMap)
		out = append(out, entry)
	}
	return out, nil
}
