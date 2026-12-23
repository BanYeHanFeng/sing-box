package udpx

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-quic/udpx"
	"github.com/sagernet/sing/common/json"
	"github.com/sagernet/sing/common/json/badoption"
	"github.com/sagernet/sing/service/filemanager"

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
		"fec": false,
		"trace": {"enabled": true, "path": "/tmp/udpx-qlog", "capacity": 64}
	}`), &options))
	created, err := NewInbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-in", options)
	require.NoError(t, err)
	inbound := created.(*Inbound)
	require.Equal(t, []string{"alice"}, inbound.userNameList)
	require.Equal(t, 1400, options.MTU)
	require.Equal(t, udpx.FECConfig{Enabled: false}, buildFEC(options.FEC))
	require.Equal(t, udpx.TraceOptions{Path: "/tmp/udpx-qlog", Capacity: 64}, buildTrace(context.Background(), options.Trace))
	require.Equal(t, udpx.FECConfig{Enabled: false}, buildFEC(options.FEC))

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
			options.Trace = option.UDPXTraceOptions{Enabled: true, Path: "qlog", Capacity: -1}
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
		"fec": false,
		"trace": {"enabled": true, "path": "/tmp/udpx-qlog", "capacity": 64}
	}`), &options))
	created, err := NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", options)
	require.NoError(t, err)
	require.NoError(t, created.(*Outbound).Close())
	require.Equal(t, udpx.TraceOptions{Path: "/tmp/udpx-qlog", Capacity: 64}, buildTrace(context.Background(), options.Trace))

	withProbe := options
	require.NoError(t, json.Unmarshal([]byte(`{
		"server": "127.0.0.1",
		"server_port": 1080,
		"password": "password",
		"path_probe": {"enabled": true, "candidates": 4, "interval": "500ms", "window": "30s"}
	}`), &withProbe))
	created, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", withProbe)
	require.NoError(t, err)
	require.NoError(t, created.(*Outbound).Close())
	require.Equal(t, udpx.PathProbeOptions{
		Candidates: 4,
		Interval:   500 * time.Millisecond,
		Window:     30 * time.Second,
	}, buildPathProbe(withProbe.PathProbe))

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
	negativeCandidates := -1
	invalidProbe := options
	invalidProbe.PathProbe = option.UDPXPathProbeOptions{Candidates: &negativeCandidates}
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", invalidProbe)
	require.ErrorContains(t, err, "path_probe.candidates")
	zeroCandidates := 0
	invalidEnabledProbe := options
	invalidEnabledProbe.PathProbe = option.UDPXPathProbeOptions{Enabled: true, Candidates: &zeroCandidates}
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", invalidEnabledProbe)
	require.ErrorContains(t, err, "path_probe.candidates")
	invalidProbeInterval := options
	invalidProbeInterval.PathProbe = option.UDPXPathProbeOptions{Interval: -badoption.Duration(time.Millisecond)}
	_, err = NewOutbound(context.Background(), nil, log.NewNOPFactory().NewLogger("udpx"), "udpx-out", invalidProbeInterval)
	require.ErrorContains(t, err, "path_probe.interval")
}

func TestPathProbeOptions(t *testing.T) {
	require.Equal(t, udpx.PathProbeOptions{}, buildPathProbe(option.UDPXPathProbeOptions{}))
	require.Equal(t, udpx.PathProbeOptions{Candidates: 8}, buildPathProbe(option.UDPXPathProbeOptions{Enabled: true}))
	candidates := 4
	configured := option.UDPXPathProbeOptions{
		Enabled:    true,
		Candidates: &candidates,
		Interval:   badoption.Duration(500 * time.Millisecond),
		Window:     badoption.Duration(30 * time.Second),
	}
	require.Equal(t, udpx.PathProbeOptions{
		Candidates: 4,
		Interval:   500 * time.Millisecond,
		Window:     30 * time.Second,
	}, buildPathProbe(configured))
	require.Equal(t, udpx.PathProbeOptions{}, buildPathProbe(option.UDPXPathProbeOptions{
		Candidates: &candidates,
		Interval:   badoption.Duration(500 * time.Millisecond),
		Window:     badoption.Duration(30 * time.Second),
	}))
	require.NoError(t, validatePathProbeOptions(configured))
	disabled := 0
	require.ErrorContains(t, validatePathProbeOptions(option.UDPXPathProbeOptions{Enabled: true, Candidates: &disabled}), "path_probe.candidates")
	negative := -1
	require.ErrorContains(t, validatePathProbeOptions(option.UDPXPathProbeOptions{Candidates: &negative}), "path_probe.candidates")
	require.ErrorContains(t, validatePathProbeOptions(option.UDPXPathProbeOptions{Interval: -1}), "path_probe.interval")
	require.ErrorContains(t, validatePathProbeOptions(option.UDPXPathProbeOptions{Window: -1}), "path_probe.window")
}

func TestFECOptions(t *testing.T) {
	require.Equal(t, udpx.FECConfig{Enabled: true}, buildFEC(nil))
	enabled := true
	require.Equal(t, udpx.FECConfig{Enabled: true}, buildFEC(&enabled))
	disabled := false
	require.Equal(t, udpx.FECConfig{Enabled: false}, buildFEC(&disabled))
}

func TestTraceOptions(t *testing.T) {
	require.Equal(t, udpx.TraceOptions{}, buildTrace(context.Background(), option.UDPXTraceOptions{}))
	require.Equal(t, udpx.TraceOptions{}, buildTrace(context.Background(), option.UDPXTraceOptions{Path: "qlog", Capacity: 64}))
	require.Equal(t, udpx.TraceOptions{Path: "udpx-trace", Capacity: 64}, buildTrace(context.Background(), option.UDPXTraceOptions{Enabled: true, Capacity: 64}))
	require.Equal(t, udpx.TraceOptions{Path: "/tmp/udpx-qlog", Capacity: 64}, buildTrace(context.Background(), option.UDPXTraceOptions{Enabled: true, Path: "/tmp/udpx-qlog", Capacity: 64}))
	var trace option.UDPXTraceOptions
	require.NoError(t, json.Unmarshal([]byte(`{"enabled": true, "path": "qlog", "capacity": 64}`), &trace))
	require.Equal(t, udpx.TraceOptions{Path: "qlog", Capacity: 64}, buildTrace(context.Background(), trace))
	baseDir := t.TempDir()
	baseCtx := filemanager.WithDefault(context.Background(), baseDir, "", 0, 0)
	require.Equal(t, udpx.TraceOptions{Path: filepath.Join(baseDir, "udpx-trace")}, buildTrace(baseCtx, option.UDPXTraceOptions{Enabled: true}))
	require.Equal(t, udpx.TraceOptions{Path: filepath.Join(baseDir, "qlog"), Capacity: 64}, buildTrace(baseCtx, trace))
}
