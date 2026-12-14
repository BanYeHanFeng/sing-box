package quicx

import (
	"context"
	"testing"

	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/quicx"
	"github.com/sagernet/sing/common/json"

	"github.com/stretchr/testify/require"
)

func TestInboundOptions(t *testing.T) {
	var options option.QUICXInboundOptions
	require.NoError(t, json.Unmarshal([]byte(`{
		"listen": "127.0.0.1",
		"listen_port": 1080,
		"users": [{"name": "alice", "password": "password"}],
		"udp_timeout": "1m",
		"idle_timeout": "30s",
		"heartbeat": "10s",
		"mtu": 1352,
		"trace": {"path": "/tmp/quicx-qlog", "capacity": 64}
	}`), &options))
	created, err := NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("quicx"), "quicx-in", options)
	require.NoError(t, err)
	inbound := created.(*Inbound)
	require.Equal(t, []string{"alice"}, inbound.userNameList)
	require.Equal(t, quicx.TraceOptions{Path: "/tmp/quicx-qlog", Capacity: 64}, buildTrace(options.Trace))

	_, err = NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("quicx"), "quicx-in", option.QUICXInboundOptions{})
	require.ErrorContains(t, err, "missing users")
	options.Users[0].Password = ""
	_, err = NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("quicx"), "quicx-in", options)
	require.ErrorContains(t, err, "missing password")
}

func TestOutboundOptions(t *testing.T) {
	var options option.QUICXOutboundOptions
	require.NoError(t, json.Unmarshal([]byte(`{
		"server": "127.0.0.1",
		"server_port": 1080,
		"password": "password",
		"idle_timeout": "30s",
		"heartbeat": "10s",
		"mtu": 1352,
		"network": "tcp",
		"trace": {"path": "/tmp/quicx-qlog", "capacity": 64}
	}`), &options))
	created, err := NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("quicx"), "quicx-out", options)
	require.NoError(t, err)
	require.NoError(t, created.(*Outbound).Close())
	require.Equal(t, quicx.TraceOptions{Path: "/tmp/quicx-qlog", Capacity: 64}, buildTrace(options.Trace))
}

func TestTraceOptions(t *testing.T) {
	require.Equal(t, quicx.TraceOptions{}, buildTrace(option.QUICXTraceOptions{}))
	require.Equal(t, quicx.TraceOptions{}, buildTrace(option.QUICXTraceOptions{Capacity: 64}))
	require.Equal(t, quicx.TraceOptions{Path: "qlog", Capacity: 64}, buildTrace(option.QUICXTraceOptions{Path: "qlog", Capacity: 64}))
	var trace option.QUICXTraceOptions
	require.NoError(t, json.Unmarshal([]byte(`{"path": "qlog", "capacity": 64}`), &trace))
	require.Equal(t, quicx.TraceOptions{Path: "qlog", Capacity: 64}, buildTrace(trace))
}
