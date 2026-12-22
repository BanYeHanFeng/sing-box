package udpx

import (
	"context"
	"net"
	"net/netip"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/common/dialer"
	"github.com/sagernet/sing-box/common/listener"
	"github.com/sagernet/sing-box/common/rstguard"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
	"github.com/sagernet/sing-quic/udpx/faketcp"
	"github.com/sagernet/sing/common"
	"github.com/sagernet/sing/common/auth"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
)

func RegisterInbound(registry *inbound.Registry) {
	inbound.Register[option.UDPXInboundOptions](registry, C.TypeUDPX, NewInbound)
}

var _ adapter.InterfaceUpdateListener = (*Inbound)(nil)

type Inbound struct {
	inbound.Adapter
	router         adapter.ConnectionRouterEx
	logger         log.ContextLogger
	listener       *listener.Listener
	server         *udpx.Service[int]
	userNameList   []string
	networkManager adapter.NetworkManager
	uplink         udpx.TransportKind
	downlink       udpx.TransportKind
	fakeListenAddr netip.Addr
	fakeListenPort uint16
	fakeOriginDest M.Socksaddr
	fakeConn       net.PacketConn
	rstGuard       *rstguard.Guard
}

func NewInbound(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options option.UDPXInboundOptions) (adapter.Inbound, error) {
	if len(options.Users) == 0 {
		return nil, E.New("missing users")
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
	userList := make([]udpx.UserEntry[int], 0, len(options.Users))
	userNameList := make([]string, 0, len(options.Users))
	for index, user := range options.Users {
		if user.Password == "" {
			return nil, E.New("missing password for user ", index)
		}
		userList = append(userList, udpx.UserEntry[int]{User: index, Password: user.Password})
		userNameList = append(userNameList, user.Name)
	}
	inbound := &Inbound{
		Adapter: inbound.NewAdapter(C.TypeUDPX, tag),
		router:  router,
		logger:  logger,
		listener: listener.New(listener.Options{
			Context: ctx,
			Logger:  logger,
			Listen:  options.ListenOptions,
		}),
		networkManager: service.FromContext[adapter.NetworkManager](ctx),
		uplink:         uplink,
		downlink:       downlink,
	}
	if usesFakeTCP(uplink, downlink) {
		if !faketcp.Supported {
			return nil, E.New("fake_tcp is only supported on Linux and Android")
		}
		if options.ListenPort == 0 {
			return nil, E.New("missing listen_port for fake_tcp")
		}
		if options.NetNs != "" {
			return nil, E.New("`netns` is not supported with fake_tcp")
		}
		listenAddr := options.ListenOptions.Listen.Build(netip.AddrFrom4([4]byte{127, 0, 0, 1}))
		normalized, normalizeErr := normalizeFakeTCPListenAddr(listenAddr)
		if normalizeErr != nil {
			return nil, normalizeErr
		}
		inbound.fakeListenAddr = normalized
		inbound.fakeListenPort = options.ListenPort
		inbound.fakeOriginDest = M.SocksaddrFrom(normalized, options.ListenPort)
	}
	var udpTimeout time.Duration
	if options.UDPTimeout != 0 {
		udpTimeout = time.Duration(options.UDPTimeout)
	} else {
		udpTimeout = C.UDPTimeout
	}
	service, err := udpx.NewService[int](udpx.ServiceOptions{
		Context:    ctx,
		UDPTimeout: udpTimeout,
		Handler:    inbound,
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
	service.UpdateUsers(userList)
	inbound.server = service
	inbound.userNameList = userNameList
	return inbound, nil
}

func (h *Inbound) NewConnectionEx(ctx context.Context, conn net.Conn, source M.Socksaddr, destination M.Socksaddr, onClose N.CloseHandlerFunc) {
	ctx = log.ContextWithNewID(ctx)
	var metadata adapter.InboundContext
	metadata.Inbound = h.Tag()
	metadata.InboundType = h.Type()
	//nolint:staticcheck
	metadata.InboundDetour = h.listener.ListenOptions().Detour
	//nolint:staticcheck
	metadata.OriginDestination = h.originDestination()
	metadata.Source = source
	metadata.Destination = destination
	h.logger.InfoContext(ctx, "inbound connection from ", metadata.Source)
	userID, _ := auth.UserFromContext[int](ctx)
	if userName := h.userNameList[userID]; userName != "" {
		metadata.User = userName
		h.logger.InfoContext(ctx, "[", userName, "] inbound connection to ", metadata.Destination)
	} else {
		h.logger.InfoContext(ctx, "inbound connection to ", metadata.Destination)
	}
	h.router.RouteConnectionEx(ctx, conn, metadata, onClose)
}

func (h *Inbound) NewPacketConnectionEx(ctx context.Context, conn N.PacketConn, source M.Socksaddr, destination M.Socksaddr, onClose N.CloseHandlerFunc) {
	ctx = log.ContextWithNewID(ctx)
	var metadata adapter.InboundContext
	metadata.Inbound = h.Tag()
	metadata.InboundType = h.Type()
	//nolint:staticcheck
	metadata.InboundDetour = h.listener.ListenOptions().Detour
	//nolint:staticcheck
	metadata.OriginDestination = h.originDestination()
	metadata.Source = source
	metadata.Destination = destination
	h.logger.InfoContext(ctx, "inbound packet connection from ", metadata.Source)
	userID, _ := auth.UserFromContext[int](ctx)
	if userName := h.userNameList[userID]; userName != "" {
		metadata.User = userName
		h.logger.InfoContext(ctx, "[", userName, "] inbound packet connection to ", metadata.Destination)
	} else {
		h.logger.InfoContext(ctx, "inbound packet connection to ", metadata.Destination)
	}
	h.router.RoutePacketConnectionEx(ctx, conn, metadata, onClose)
}

func (h *Inbound) originDestination() M.Socksaddr {
	if usesFakeTCP(h.uplink, h.downlink) {
		return h.fakeOriginDest
	}
	return h.listener.UDPAddr()
}

func (h *Inbound) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart {
		return nil
	}
	var udpConn net.PacketConn
	var fakeConn net.PacketConn
	var err error
	if h.uplink == udpx.TransportUDP || h.downlink == udpx.TransportUDP {
		udpConn, err = h.listener.ListenUDP()
		if err != nil {
			return err
		}
		scope.Add(h.listener.Close)
	}
	if usesFakeTCP(h.uplink, h.downlink) {
		fakeConn, err = h.listenFakeTCP(scope)
		if err != nil {
			if udpConn != nil {
				_ = h.listener.Close()
			}
			return err
		}
		h.fakeConn = fakeConn
	}
	recvConn := udpConn
	if h.uplink == udpx.TransportFakeTCP {
		recvConn = fakeConn
	}
	sendConn := udpConn
	if h.downlink == udpx.TransportFakeTCP {
		sendConn = fakeConn
	}
	err = h.server.Start(recvConn, sendConn)
	if err != nil {
		return err
	}
	scope.Add(h.server.Close)
	return nil
}

func (h *Inbound) listenFakeTCP(scope *adapter.Scope) (net.PacketConn, error) {
	guard, err := rstguard.Install(rstguard.Rule{
		Tag:     "in-" + h.Tag(),
		PortMin: h.fakeListenPort,
		PortMax: h.fakeListenPort,
	})
	if err != nil {
		return nil, E.Cause(err, "install fake TCP RST guard")
	}
	h.rstGuard = guard
	scope.Add(guard.Close)
	h.logger.Info("fake TCP RST guard installed: ", guard.Describe())
	fakeConn, err := faketcp.Listen(faketcp.ListenOptions{
		ListenAddr:    h.fakeListenAddr,
		Port:          h.fakeListenPort,
		BindInterface: h.listener.ListenOptions().BindInterface,
		RoutingMark:   uint32(h.listener.ListenOptions().RoutingMark),
		Admit:         h.server.AdmitSyn,
		Logger:        h.logger,
	})
	if err != nil {
		_ = h.rstGuard.Close()
		return nil, E.Cause(err, "listen fake TCP")
	}
	wrappedConn, err := dialer.RegisterEBPFSelfBypassPacketConnLifecycle(h.networkManager, fakeConn)
	if err != nil {
		_ = fakeConn.Close()
		_ = h.rstGuard.Close()
		return nil, E.Cause(err, "register fake TCP socket")
	}
	scope.Add(func() error { return wrappedConn.Close() })
	return wrappedConn, nil
}

func (h *Inbound) InterfaceUpdated(ctx context.Context) {
	if h.rstGuard == nil {
		return
	}
	if err := h.rstGuard.Ensure(); err != nil {
		h.logger.Warn("failed to refresh fake TCP RST guard: ", err)
	}
}

func (h *Inbound) Close() error {
	serverErr := common.Close(common.PtrOrNil(h.server))
	var fakeErr error
	if h.fakeConn != nil {
		fakeErr = h.fakeConn.Close()
	}
	return E.Errors(serverErr, fakeErr, common.Close(
		h.listener,
		common.PtrOrNil(h.rstGuard),
	))
}
