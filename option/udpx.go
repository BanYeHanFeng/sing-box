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
	FakeTCP     bool               `json:"fake_tcp,omitempty"`
}

type UDPXUser struct {
	Name     string `json:"name,omitempty"`
	Password string `json:"password,omitempty"`
}

type UDPXOutboundOptions struct {
	DialerOptions
	ServerOptions
	Password               string             `json:"password,omitempty"`
	IdleTimeout            badoption.Duration `json:"idle_timeout,omitempty"`
	Heartbeat              badoption.Duration `json:"heartbeat,omitempty"`
	MTU                    int                `json:"mtu,omitempty"`
	Trace                  UDPXTraceOptions   `json:"trace,omitempty"`
	Network                NetworkList        `json:"network,omitempty"`
	FakeTCP                bool               `json:"fake_tcp,omitempty"`
	FakeTCPSourcePortRange string             `json:"fake_tcp_source_port_range,omitempty"`
}

type UDPXTraceOptions struct {
	Path     string `json:"path,omitempty"`
	Capacity int    `json:"capacity,omitempty"`
}
