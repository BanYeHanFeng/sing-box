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
  "fec": true,
  "trace": {
    "enabled": false,
    "path": "",
    "capacity": 0
  }
}
```

### 监听字段

参阅 [监听字段](/zh/configuration/shared/listen/)

### 字段

#### users

==必填==

udpx 用户

#### users.password

==必填==

udpx 用户密码

#### udp_timeout

UDP 通道空闲超时

默认使用 `5m`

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
