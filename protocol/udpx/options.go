package udpx

import (
	"time"

	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
	E "github.com/sagernet/sing/common/exceptions"
)

const (
	defaultIdleTimeout         = 30 * time.Second
	defaultPathProbeCandidates = 8
)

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

func validatePathProbeOptions(options option.UDPXPathProbeOptions) error {
	if options.Candidates != nil {
		if *options.Candidates < 0 {
			return E.New("invalid path_probe.candidates ", *options.Candidates)
		}
		if options.Enabled && *options.Candidates == 0 {
			return E.New("invalid path_probe.candidates 0")
		}
	}
	if options.Interval < 0 {
		return E.New("invalid path_probe.interval ", time.Duration(options.Interval))
	}
	if options.Window < 0 {
		return E.New("invalid path_probe.window ", time.Duration(options.Window))
	}
	return nil
}

func buildFEC(options *bool) udpx.FECConfig {
	if options == nil {
		return udpx.FECConfig{Enabled: true}
	}
	return udpx.FECConfig{Enabled: *options}
}

func buildPathProbe(options option.UDPXPathProbeOptions) udpx.PathProbeOptions {
	if !options.Enabled {
		return udpx.PathProbeOptions{}
	}
	config := udpx.PathProbeOptions{
		Candidates: defaultPathProbeCandidates,
	}
	if options.Candidates != nil {
		config.Candidates = *options.Candidates
	}
	config.Interval = time.Duration(options.Interval)
	config.Window = time.Duration(options.Window)
	return config
}
