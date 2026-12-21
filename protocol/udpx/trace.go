package udpx

import (
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
)

func buildTrace(options option.UDPXTraceOptions) udpx.TraceOptions {
	if options.Path == "" {
		return udpx.TraceOptions{}
	}
	return udpx.TraceOptions{
		Path:     options.Path,
		Capacity: options.Capacity,
	}
}
