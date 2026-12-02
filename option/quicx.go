package option

import (
	"github.com/sagernet/sing/common/json/badoption"
)

type QUICXInboundOptions struct {
	ListenOptions
	Users       []QUICXUser        `json:"users,omitempty"`
	UDPTimeout  badoption.Duration `json:"udp_timeout,omitempty"`
	IdleTimeout badoption.Duration `json:"idle_timeout,omitempty"`
	Heartbeat   badoption.Duration `json:"heartbeat,omitempty"`
	MTU         int                `json:"mtu,omitempty"`
	Trace       QUICXTraceOptions  `json:"trace,omitempty"`
}

type QUICXUser struct {
	Name     string `json:"name,omitempty"`
	Password string `json:"password,omitempty"`
}

type QUICXOutboundOptions struct {
	DialerOptions
	ServerOptions
	Password    string             `json:"password,omitempty"`
	IdleTimeout badoption.Duration `json:"idle_timeout,omitempty"`
	Heartbeat   badoption.Duration `json:"heartbeat,omitempty"`
	MTU         int                `json:"mtu,omitempty"`
	Trace       QUICXTraceOptions  `json:"trace,omitempty"`
	Network     NetworkList        `json:"network,omitempty"`
}

type QUICXTraceOptions struct {
	Enabled *bool  `json:"enabled,omitempty"`
	Path    string `json:"path,omitempty"`
	// Capacity 是 Path 目录里全部 qlog 的合计上限，单位 MB，零值使用默认值 384；
	// 写满后按最旧优先淘汰已经写完的文件，目录里已有的文件也计入占用。
	Capacity int `json:"capacity,omitempty"`
}
