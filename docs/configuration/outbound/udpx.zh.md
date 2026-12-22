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
  "fake_tcp": false
}
```

### 字段

#### server

==必填==

服务器地址。

#### server_port

==必填==

服务器端口。

#### password

==必填==

udpx 用户密码。

#### network

启用的网络协议。

`tcp` 或 `udp`。

默认所有。

#### idle_timeout

连接空闲超时。

默认使用 `30s`。

#### heartbeat

发送心跳包以保持连接存活的时间间隔。

默认使用 `idle_timeout` 一半的时间间隔。

#### mtu

最大传输单元。

默认自动探测。

#### trace

传输层 qlog 追踪配置。

#### trace.path

qlog 输出目录。

#### trace.capacity

追踪目录总大小上限，单位：MiB。

默认使用 `384`。

#### fake_tcp

使用 TCP 协议号进行伪装
仅支持 SU 权限的 Linux 与 Android