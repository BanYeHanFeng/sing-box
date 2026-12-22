package udpx

import (
	"time"

	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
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

func parseTransportOptions(options option.UDPXTransportOptions) (udpx.TransportKind, udpx.TransportKind, error) {
	uplink, err := udpx.ParseTransportKind(options.Uplink)
	if err != nil {
		return 0, 0, E.Cause(err, "invalid transport.uplink")
	}
	downlink, err := udpx.ParseTransportKind(options.Downlink)
	if err != nil {
		return 0, 0, E.Cause(err, "invalid transport.downlink")
	}
	return uplink, downlink, nil
}

func usesFakeTCP(uplink udpx.TransportKind, downlink udpx.TransportKind) bool {
	return uplink == udpx.TransportFakeTCP || downlink == udpx.TransportFakeTCP
}

func validateTraceOptions(options option.UDPXTraceOptions) error {
	if options.Capacity < 0 {
		return E.New("invalid trace.capacity ", options.Capacity)
	}
	return nil
}
