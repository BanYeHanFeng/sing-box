package udpx

import (
	"context"
	"net"
	"os"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/common/dialer"
	"github.com/sagernet/sing-box/common/rstguard"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
	"github.com/sagernet/sing-quic/udpx/faketcp"
	"github.com/sagernet/sing/common/bufio"
	E "github.com/sagernet/sing/common/exceptions"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
)

func RegisterOutbound(registry *outbound.Registry) {
	outbound.Register[option.UDPXOutboundOptions](registry, C.TypeUDPX, NewOutbound)
}

var _ adapter.InterfaceUpdateListener = (*Outbound)(nil)

type Outbound struct {
	outbound.Adapter
	logger      logger.ContextLogger
	client      *udpx.Client
	fakeTCP     bool
	fakePortMin uint16
	fakePortMax uint16
	rstGuard    *rstguard.Guard
}

func NewOutbound(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options option.UDPXOutboundOptions) (adapter.Outbound, error) {
	if options.Password == "" {
		return nil, E.New("missing password")
	}
	err := validateTransportOptions(time.Duration(options.IdleTimeout), time.Duration(options.Heartbeat), options.MTU)
	if err != nil {
		return nil, err
	}
	err = validateTraceOptions(options.Trace)
	if err != nil {
		return nil, err
	}
	uplink, downlink, err := parseTransportOptions(options.Transport)
	if err != nil {
		return nil, err
	}
	fakeTCP := usesFakeTCP(uplink, downlink)
	var (
		fakePortMin uint16
		fakePortMax uint16
		fakeOptions *udpx.FakeTCPOptions
	)
	if fakeTCP {
		if !faketcp.Supported {
			return nil, E.New("fake_tcp is only supported on Linux and Android")
		}
		if options.Detour != "" {
			return nil, E.New("`detour` is not supported with fake_tcp")
		}
		fakePortMin, fakePortMax, err = parseFakeTCPSourcePortRange(options.FakeTCPSourcePortRange)
		if err != nil {
			return nil, err
		}
		networkManager := service.FromContext[adapter.NetworkManager](ctx)
		fakeOptions = &udpx.FakeTCPOptions{
			SourcePortMin: fakePortMin,
			SourcePortMax: fakePortMax,
			WrapSocket: func(conn net.PacketConn) (net.PacketConn, error) {
				return dialer.RegisterEBPFSelfBypassPacketConnLifecycle(networkManager, conn)
			},
		}
	}
	outboundDialer, err := dialer.New(ctx, options.DialerOptions, options.ServerIsDomain())
	if err != nil {
		return nil, err
	}
	client, err := udpx.NewClient(udpx.ClientOptions{
		Context:       ctx,
		Dialer:        outboundDialer,
		ServerAddress: options.ServerOptions.Build(),
		Password:      options.Password,
		Uplink:        uplink,
		Downlink:      downlink,
		FakeTCP:       fakeOptions,
		TransportOptions: udpx.TransportOptions{
			Logger:      logger,
			IdleTimeout: time.Duration(options.IdleTimeout),
			Heartbeat:   time.Duration(options.Heartbeat),
			MTU:         options.MTU,
			Trace:       buildTrace(options.Trace),
		},
	})
	if err != nil {
		return nil, err
	}
	return &Outbound{
		Adapter:     outbound.NewAdapterWithDialerOptions(C.TypeUDPX, tag, options.Network.Build(), options.DialerOptions),
		logger:      logger,
		client:      client,
		fakeTCP:     fakeTCP,
		fakePortMin: fakePortMin,
		fakePortMax: fakePortMax,
	}, nil
}

func (h *Outbound) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart || !h.fakeTCP {
		return nil
	}
	guard, err := rstguard.Install(rstguard.Rule{
		Tag:     "out-" + h.Tag(),
		PortMin: h.fakePortMin,
		PortMax: h.fakePortMax,
	})
	if err != nil {
		return E.Cause(err, "install fake TCP RST guard")
	}
	h.rstGuard = guard
	scope.Add(guard.Close)
	h.logger.Info("fake TCP RST guard installed: ", guard.Describe())
	return nil
}

func (h *Outbound) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	switch N.NetworkName(network) {
	case N.NetworkTCP:
		h.logger.InfoContext(ctx, "outbound connection to ", destination)
		return h.client.DialConn(ctx, destination)
	case N.NetworkUDP:
		conn, err := h.ListenPacket(ctx, destination)
		if err != nil {
			return nil, err
		}
		return bufio.NewBindPacketConn(conn, destination), nil
	default:
		return nil, E.New("unsupported network: ", network)
	}
}

func (h *Outbound) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	h.logger.InfoContext(ctx, "outbound packet connection to ", destination)
	return h.client.ListenPacket(ctx)
}

func (h *Outbound) InterfaceUpdated(ctx context.Context) {
	h.client.Reset()
	if h.rstGuard != nil {
		if err := h.rstGuard.Ensure(); err != nil {
			h.logger.Warn("failed to refresh fake TCP RST guard: ", err)
		}
	}
}

func (h *Outbound) Close() error {
	return E.Errors(h.rstGuard.Close(), h.client.CloseWithError(os.ErrClosed))
}
