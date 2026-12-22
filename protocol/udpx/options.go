package udpx

import (
	"time"

	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
)

const defaultIdleTimeout = 30 * time.Second

func validateTransportOptions(idleTimeout time.Duration, heartbeat time.Duration, mtu int) error {
	if mtu < 0 {
		return E.New("invalid mtu ", mtu)
	}
	if idleTimeout < 0 {
		return E.New("invalid idle_timeout ", idleTimeout)
	}
	if heartbeat < 0 {
		return E.New("invalid heartbeat ", heartbeat)
	}
	effectiveIdleTimeout := idleTimeout
	if effectiveIdleTimeout == 0 {
		effectiveIdleTimeout = defaultIdleTimeout
	}
	if heartbeat > 0 && heartbeat >= effectiveIdleTimeout {
		return E.New("invalid heartbeat ", heartbeat, ": must be less than idle_timeout ", effectiveIdleTimeout)
	}
	return nil
}

func validateTraceOptions(options option.UDPXTraceOptions) error {
	if options.Capacity < 0 {
		return E.New("invalid trace.capacity ", options.Capacity)
	}
	return nil
}
