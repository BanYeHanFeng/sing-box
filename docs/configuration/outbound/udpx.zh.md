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
  "fec": true,
  "trace": {
    "enabled": false,
    "path": "",
    "capacity": 0
  },
  "path_probe": {
    "enabled": false,
    "candidates": 8,
    "interval": "125ms",
    "window": "15s"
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

#### fec

自适应前向纠错 (FEC)

默认启用

根据丢包率自适应生成冗余修复包，缓解丢包

#### trace

传输层追踪日志配置

默认关闭

#### trace.enabled

启用传输层追踪日志

#### trace.path

追踪日志输出目录

默认输出配置文件所在目录

#### trace.capacity

追踪目录总大小上限，单位：MiB

默认使用 `384`

#### path_probe

路径探测

默认关闭

客户端探测丢包率并在候选路径显著优于当前路径时迁移连接

#### path_probe.enabled

启用路径探测

#### path_probe.candidates

候选路径数量

默认使用 `8`

#### path_probe.interval

每条路径的探测间隔

默认使用 `125ms`

#### path_probe.window

丢包统计窗口

默认使用 `15s`
