package udpx

import (
	"net/netip"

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
