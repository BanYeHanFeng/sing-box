### 结构

```json
{
  "type": "udpx",
  "tag": "udpx-in",

  ... // 监听字段

  "users": [
    {
      "name": "sekai",
      "password": "hello"
    }
  ],
  "udp_timeout": "5m",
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

### 监听字段

参阅 [监听字段](/zh/configuration/shared/listen/)。

### 字段

#### users

==必填==

udpx 用户。

#### users.password

==必填==

udpx 用户密码。

#### udp_timeout

UDP 通道空闲超时。

默认使用 `5m`。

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