package udpx

import (
	"context"
	"net"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/common/listener"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
	"github.com/sagernet/sing/common"
	"github.com/sagernet/sing/common/auth"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

func RegisterInbound(registry *inbound.Registry) {
	inbound.Register[option.UDPXInboundOptions](registry, C.TypeUDPX, NewInbound)
}

type Inbound struct {
	inbound.Adapter
	router       adapter.ConnectionRouterEx
	logger       log.ContextLogger
	listener     *listener.Listener
	server       *udpx.Service[int]
	userNameList []string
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
			Trace:       buildTrace(ctx, options.Trace),
			FEC:         buildFEC(options.FEC),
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
	metadata.OriginDestination = h.listener.UDPAddr()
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
	metadata.OriginDestination = h.listener.UDPAddr()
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

func (h *Inbound) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart {
		return nil
	}
	udpConn, err := h.listener.ListenUDP()
	if err != nil {
		return err
	}
	scope.Add(h.listener.Close)
	err = h.server.Start(udpConn)
	if err != nil {
		return err
	}
	scope.Add(h.server.Close)
	return nil
}

func (h *Inbound) Close() error {
	return E.Errors(
		common.Close(common.PtrOrNil(h.server)),
		common.Close(h.listener),
	)
}
