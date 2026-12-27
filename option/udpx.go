package option

import (
	"github.com/sagernet/sing/common/json/badoption"
)

type UDPXInboundOptions struct {
	ListenOptions
	Users       []UDPXUser         `json:"users,omitempty"`
	UDPTimeout  badoption.Duration `json:"udp_timeout,omitempty"`
	IdleTimeout badoption.Duration `json:"idle_timeout,omitempty"`
	Heartbeat   badoption.Duration `json:"heartbeat,omitempty"`
	MTU         int                `json:"mtu,omitempty"`
	Trace       UDPXTraceOptions   `json:"trace,omitempty"`
	FEC         *bool              `json:"fec,omitempty"`
}

type UDPXUser struct {
	Name     string `json:"name,omitempty"`
	Password string `json:"password,omitempty"`
}

type UDPXOutboundOptions struct {
	DialerOptions
	ServerOptions
	Password    string               `json:"password,omitempty"`
	IdleTimeout badoption.Duration   `json:"idle_timeout,omitempty"`
	Heartbeat   badoption.Duration   `json:"heartbeat,omitempty"`
	MTU         int                  `json:"mtu,omitempty"`
	Trace       UDPXTraceOptions     `json:"trace,omitempty"`
	PathProbe   UDPXPathProbeOptions `json:"path_probe,omitempty"`
	FEC         *bool                `json:"fec,omitempty"`
	Network     NetworkList          `json:"network,omitempty"`
}

type UDPXPathProbeOptions struct {
	Enabled    bool               `json:"enabled,omitempty"`
	Candidates *int               `json:"candidates,omitempty"`
	Interval   badoption.Duration `json:"interval,omitempty"`
	Window     badoption.Duration `json:"window,omitempty"`
}

type UDPXTraceOptions struct {
	Enabled  bool   `json:"enabled,omitempty"`
	Path     string `json:"path,omitempty"`
	Capacity int    `json:"capacity,omitempty"`
}
