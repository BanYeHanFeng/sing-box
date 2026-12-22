package udpx

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
	"github.com/sagernet/sing-quic/udpx/faketcp"
	"github.com/sagernet/sing/common/json"
	"github.com/sagernet/sing/common/json/badoption"

	"github.com/stretchr/testify/require"
)

func TestInboundOptions(t *testing.T) {
	var options option.UDPXInboundOptions
	require.NoError(t, json.Unmarshal([]byte(`{
		"listen": "127.0.0.1",
		"listen_port": 1080,
		"users": [{"name": "alice", "password": "password"}],
		"udp_timeout": "1m",
		"idle_timeout": "30s",
		"heartbeat": "10s",
		"mtu": 1400,
		"trace": {"path": "/tmp/udpx-qlog", "capacity": 64}
	}`), &options))
	created, err := NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", options)
	require.NoError(t, err)
	inbound := created.(*Inbound)
	require.Equal(t, []string{"alice"}, inbound.userNameList)
	require.Equal(t, 1400, options.MTU)
	require.Equal(t, udpx.TraceOptions{Path: "/tmp/udpx-qlog", Capacity: 64}, buildTrace(options.Trace))

	_, err = NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", option.UDPXInboundOptions{})
	require.ErrorContains(t, err, "missing users")
	options.Users[0].Password = ""
	_, err = NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", options)
	require.ErrorContains(t, err, "missing password")
}

func TestValidateTransportOptions(t *testing.T) {
	require.NoError(t, validateTransportOptions(0, 0, 0))
	require.NoError(t, validateTransportOptions(30*time.Second, 10*time.Second, 0))
	require.NoError(t, validateTransportOptions(0, 29*time.Second, 0))
	require.ErrorContains(t, validateTransportOptions(-time.Second, 0, 0), "idle_timeout")
	require.ErrorContains(t, validateTransportOptions(time.Minute, -time.Second, 0), "heartbeat")
	require.ErrorContains(t, validateTransportOptions(time.Minute, time.Minute, 0), "heartbeat")
	require.ErrorContains(t, validateTransportOptions(0, 30*time.Second, 0), "heartbeat")
	require.ErrorContains(t, validateTransportOptions(10*time.Second, time.Minute, 0), "heartbeat")
	require.ErrorContains(t, validateTransportOptions(0, 0, -1), "mtu")
}

func TestInboundInvalidOptions(t *testing.T) {
	valid := func() option.UDPXInboundOptions {
		return option.UDPXInboundOptions{
			Users: []option.UDPXUser{{Name: "alice", Password: "password"}},
		}
	}
	invalidCases := []struct {
		name     string
		modify   func(options *option.UDPXInboundOptions)
		contains string
	}{
		{name: "negative idle_timeout", modify: func(options *option.UDPXInboundOptions) {
			options.IdleTimeout = -badoption.Duration(time.Second)
		}, contains: "idle_timeout"},
		{name: "heartbeat not below idle_timeout", modify: func(options *option.UDPXInboundOptions) {
			options.IdleTimeout = badoption.Duration(10 * time.Second)
			options.Heartbeat = badoption.Duration(20 * time.Second)
		}, contains: "heartbeat"},
		{name: "negative mtu", modify: func(options *option.UDPXInboundOptions) {
			options.MTU = -1
		}, contains: "mtu"},
		{name: "negative trace capacity", modify: func(options *option.UDPXInboundOptions) {
			options.Trace = option.UDPXTraceOptions{Path: "qlog", Capacity: -1}
		}, contains: "trace.capacity"},
	}
	for _, testCase := range invalidCases {
		t.Run(testCase.name, func(t *testing.T) {
			options := valid()
			testCase.modify(&options)
			_, err := NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", options)
			require.ErrorContains(t, err, testCase.contains)
		})
	}
}

func TestOutboundOptions(t *testing.T) {
	var options option.UDPXOutboundOptions
	require.NoError(t, json.Unmarshal([]byte(`{
		"server": "127.0.0.1",
		"server_port": 1080,
		"password": "password",
		"idle_timeout": "30s",
		"heartbeat": "10s",
		"network": "tcp",
		"trace": {"path": "/tmp/udpx-qlog", "capacity": 64}
	}`), &options))
	created, err := NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", options)
	require.NoError(t, err)
	require.NoError(t, created.(*Outbound).Close())
	require.Equal(t, udpx.TraceOptions{Path: "/tmp/udpx-qlog", Capacity: 64}, buildTrace(options.Trace))

	missingPassword := options
	missingPassword.Password = ""
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", missingPassword)
	require.ErrorContains(t, err, "missing password")
	invalidHeartbeat := options
	invalidHeartbeat.IdleTimeout = badoption.Duration(time.Second)
	invalidHeartbeat.Heartbeat = badoption.Duration(2 * time.Second)
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", invalidHeartbeat)
	require.ErrorContains(t, err, "heartbeat")
	invalidTrace := options
	invalidTrace.Trace = option.UDPXTraceOptions{Capacity: -1}
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", invalidTrace)
	require.ErrorContains(t, err, "trace.capacity")
	invalidMTU := options
	invalidMTU.MTU = -1
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", invalidMTU)
	require.ErrorContains(t, err, "mtu")
}

func TestTraceOptions(t *testing.T) {
	require.Equal(t, udpx.TraceOptions{}, buildTrace(option.UDPXTraceOptions{}))
	require.Equal(t, udpx.TraceOptions{}, buildTrace(option.UDPXTraceOptions{Capacity: 64}))
	require.Equal(t, udpx.TraceOptions{Path: "qlog", Capacity: 64}, buildTrace(option.UDPXTraceOptions{Path: "qlog", Capacity: 64}))
	var trace option.UDPXTraceOptions
	require.NoError(t, json.Unmarshal([]byte(`{"path": "qlog", "capacity": 64}`), &trace))
	require.Equal(t, udpx.TraceOptions{Path: "qlog", Capacity: 64}, buildTrace(trace))
}

func TestInboundFakeTCPOptions(t *testing.T) {
	if !faketcp.Supported {
		t.Skip("fake_tcp is only supported on Linux")
	}
	var options option.UDPXInboundOptions
	require.NoError(t, json.Unmarshal([]byte(`{
		"listen": "0.0.0.0",
		"listen_port": 1080,
		"users": [{"name": "alice", "password": "password"}],
		"transport": {"uplink": "fake_tcp", "downlink": "fake_tcp"}
	}`), &options))
	created, err := NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", options)
	require.NoError(t, err)
	inbound := created.(*Inbound)
	require.Equal(t, udpx.TransportFakeTCP, inbound.uplink)
	require.Equal(t, udpx.TransportFakeTCP, inbound.downlink)
	require.Equal(t, uint16(1080), inbound.fakeListenPort)
	require.True(t, inbound.fakeListenAddr.Is4() && inbound.fakeListenAddr.IsUnspecified())
	require.Equal(t, netip.MustParseAddrPort("0.0.0.0:1080"), inbound.originDestination().AddrPort())

	var unspecifiedOptions option.UDPXInboundOptions
	require.NoError(t, json.Unmarshal([]byte(`{
		"listen": "::",
		"listen_port": 1080,
		"users": [{"name": "alice", "password": "password"}],
		"transport": {"uplink": "fake_tcp", "downlink": "fake_tcp"}
	}`), &unspecifiedOptions))
	created, err = NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", unspecifiedOptions)
	require.NoError(t, err)
	inbound = created.(*Inbound)
	require.True(t, inbound.fakeListenAddr.Is6() && inbound.fakeListenAddr.IsUnspecified())
	require.Equal(t, netip.MustParseAddrPort("[::]:1080"), inbound.originDestination().AddrPort())

	ipv6Options := options
	ipv6Options.Listen = &badoption.Addr{}
	require.NoError(t, ipv6Options.Listen.UnmarshalJSON([]byte(`"::1"`)))
	created, err = NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", ipv6Options)
	require.NoError(t, err)
	inbound = created.(*Inbound)
	require.Equal(t, netip.MustParseAddr("::1"), inbound.fakeListenAddr)
	require.Equal(t, netip.MustParseAddrPort("[::1]:1080"), inbound.originDestination().AddrPort())

	missingPort := options
	missingPort.ListenPort = 0
	_, err = NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", missingPort)
	require.ErrorContains(t, err, "listen_port")

	netnsOptions := options
	netnsOptions.NetNs = "netns1"
	_, err = NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", netnsOptions)
	require.ErrorContains(t, err, "netns")
}

func TestOutboundFakeTCPOptions(t *testing.T) {
	if !faketcp.Supported {
		t.Skip("fake_tcp is only supported on Linux")
	}
	var options option.UDPXOutboundOptions
	require.NoError(t, json.Unmarshal([]byte(`{
		"server": "127.0.0.1",
		"server_port": 1080,
		"password": "password",
		"transport": {"uplink": "udp", "downlink": "fake_tcp"},
		"fake_tcp_source_port_range": "21000:21099"
	}`), &options))
	created, err := NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", options)
	require.NoError(t, err)
	outbound := created.(*Outbound)
	require.NoError(t, outbound.Close())

	invalidRange := options
	invalidRange.FakeTCPSourcePortRange = "30000:20000"
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", invalidRange)
	require.ErrorContains(t, err, "source_port_range")
	invalidRange.FakeTCPSourcePortRange = "notaport"
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", invalidRange)
	require.ErrorContains(t, err, "source_port_range")

	detour := options
	detour.Detour = "proxy"
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", detour)
	require.ErrorContains(t, err, "detour")

	defaultRange := options
	defaultRange.FakeTCPSourcePortRange = ""
	created, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", defaultRange)
	require.NoError(t, err)
	outbound = created.(*Outbound)
	require.Equal(t, true, outbound.fakeTCP)
	require.NoError(t, outbound.Close())

	udpOnly := options
	udpOnly.Transport = option.UDPXTransportOptions{}
	created, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", udpOnly)
	require.NoError(t, err)
	outbound = created.(*Outbound)
	require.False(t, outbound.fakeTCP)
	require.NoError(t, outbound.Close())

	unknown := options
	unknown.Transport = option.UDPXTransportOptions{Uplink: "quic"}
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", unknown)
	require.ErrorContains(t, err, "transport.uplink")
	unknown.Transport = option.UDPXTransportOptions{Downlink: "tcp"}
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", unknown)
	require.ErrorContains(t, err, "transport.downlink")
}

func TestFakeTCPPortRangeParsing(t *testing.T) {
	portMin, portMax, err := parseFakeTCPSourcePortRange("")
	require.NoError(t, err)
	require.NotZero(t, portMin)
	require.GreaterOrEqual(t, portMax, portMin)
	portMin, portMax, err = parseFakeTCPSourcePortRange("22000")
	require.NoError(t, err)
	require.Equal(t, uint16(22000), portMin)
	require.Equal(t, uint16(22000), portMax)
	portMin, portMax, err = parseFakeTCPSourcePortRange("22000:22999")
	require.NoError(t, err)
	require.Equal(t, uint16(22000), portMin)
	require.Equal(t, uint16(22999), portMax)
	_, _, err = parseFakeTCPSourcePortRange("22999:22000")
	require.Error(t, err)
	_, _, err = parseFakeTCPSourcePortRange("0")
	require.Error(t, err)
	_, _, err = parseFakeTCPSourcePortRange("1234:x")
	require.Error(t, err)

	addr, err := normalizeFakeTCPListenAddr(netip.MustParseAddr("::"))
	require.NoError(t, err)
	require.Equal(t, netip.MustParseAddr("::"), addr)
	addr, err = normalizeFakeTCPListenAddr(netip.MustParseAddr("::ffff:127.0.0.1"))
	require.NoError(t, err)
	require.Equal(t, netip.MustParseAddr("127.0.0.1"), addr)
	addr, err = normalizeFakeTCPListenAddr(netip.MustParseAddr("::1"))
	require.NoError(t, err)
	require.Equal(t, netip.MustParseAddr("::1"), addr)
	_, err = normalizeFakeTCPListenAddr(netip.Addr{})
	require.Error(t, err)
}
