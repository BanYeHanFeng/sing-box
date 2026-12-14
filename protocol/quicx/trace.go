package quicx

import (
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/quicx"
)

func buildTrace(options option.QUICXTraceOptions) quicx.TraceOptions {
	if options.Path == "" {
		return quicx.TraceOptions{}
	}
	return quicx.TraceOptions{
		Path:     options.Path,
		Capacity: options.Capacity,
	}
}
