package udpx

import (
	"net/netip"
	"strconv"
	"strings"

	"github.com/sagernet/sing-quic/udpx/faketcp"
	E "github.com/sagernet/sing/common/exceptions"
)

func normalizeFakeTCPListenAddr(addr netip.Addr) (netip.Addr, error) {
	if !addr.IsValid() {
		return netip.Addr{}, E.New("invalid listen address for fake_tcp")
	}
	addr = addr.Unmap()
	if addr.Is4() || addr.Is6() {
		return addr, nil
	}
	return netip.Addr{}, E.New("invalid listen address for fake_tcp")
}

func parseFakeTCPSourcePortRange(value string) (uint16, uint16, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		minPort, maxPort := faketcp.DefaultSourcePortRange()
		return minPort, maxPort, nil
	}
	minValue := value
	maxValue := value
	if index := strings.IndexByte(value, ':'); index >= 0 {
		minValue = value[:index]
		maxValue = value[index+1:]
	}
	minPort, err := parseFakeTCPPort(minValue)
	if err != nil {
		return 0, 0, err
	}
	maxPort, err := parseFakeTCPPort(maxValue)
	if err != nil {
		return 0, 0, err
	}
	if minPort > maxPort {
		return 0, 0, E.New("invalid fake_tcp_source_port_range ", value, ": start port exceeds end port")
	}
	return minPort, maxPort, nil
}

func parseFakeTCPPort(value string) (uint16, error) {
	port, err := strconv.ParseUint(value, 10, 16)
	if err != nil {
		return 0, E.New("invalid fake_tcp_source_port_range ", value)
	}
	if port == 0 {
		return 0, E.New("invalid fake_tcp_source_port_range port 0")
	}
	return uint16(port), nil
}
