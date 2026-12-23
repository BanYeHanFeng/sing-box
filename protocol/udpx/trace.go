package udpx

import (
	"context"

	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
	"github.com/sagernet/sing/service/filemanager"
)

const defaultTracePath = "udpx-trace"

func buildTrace(ctx context.Context, options option.UDPXTraceOptions) udpx.TraceOptions {
	if !options.Enabled {
		return udpx.TraceOptions{}
	}
	path := options.Path
	if path == "" {
		path = defaultTracePath
	}
	return udpx.TraceOptions{
		Path:     filemanager.BasePath(ctx, path),
		Capacity: options.Capacity,
	}
}
