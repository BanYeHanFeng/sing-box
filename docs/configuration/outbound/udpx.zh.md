### 结构

```json
{
  "type": "udpx",
  "tag": "udpx-out",

  ... // 拨号字段

  "server": "127.0.0.1",
  "server_port": 1080,
  "password": "hello",
  "network": "",
  "idle_timeout": "",
  "heartbeat": "",
  "mtu": 0,
  "trace": {
    "path": "",
    "capacity": 0
  },
  "transport": {
    "uplink": "udp",
    "downlink": "udp"
  }
}
```

### 字段

#### server

==必填==

服务器地址

#### server_port

==必填==

服务器端口

#### password

==必填==

udpx 用户密码

#### network

启用的网络协议

`tcp` 或 `udp`

默认所有

#### idle_timeout

连接空闲超时

默认使用 `30s`

#### heartbeat

发送心跳包以保持连接存活的时间间隔

默认使用 `idle_timeout` 一半的时间间隔

#### mtu

最大传输单元

默认自动探测

#### trace

传输层追踪日志配置

#### trace.path

追踪日志输出目录

#### trace.capacity

追踪目录总大小上限，单位：MiB

默认使用 `384`

#### transport

传输方式

fake_tcp 即 udp 伪装 tcp (缓解部分 udp qos)

仅支持 android linux (需 root 权限)

#### transport.uplink

客户端传输方式

可选值: `udp`, `fake_tcp`

默认使用 `udp`

#### transport.downlink

服务端传输方式

可选值: `udp`, `fake_tcp`

默认使用 `udp`

#### fake_tcp_source_port_range

任一方向使用 `fake_tcp` 时 fake TCP 使用的本地端口范围，同时是客户端 RST 防护规则覆盖的端口范围

默认使用内核临时端口范围之外的推荐范围