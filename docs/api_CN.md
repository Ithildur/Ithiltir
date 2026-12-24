[<img src="../web/public/brandlogo.svg" alt="" width="20" height="20"> Ithiltir Dash](../README_CN.md) · [文档索引](https://www.ithiltir.dev/docs) · [English](api.md)

# API

本文定义当前 HTTP 契约。

接入 API 前先查[鉴权模型](#鉴权模型)和[命名空间](#命名空间)。采集与查询接口见[节点运行时指标](#节点运行时指标字段)、[流量统计](#流量统计)和[虚拟机当前快照](#虚拟机当前快照)。站点品牌和后台配置见[管理系统设置](#管理系统设置)。

## 连接与鉴权

### 基础

- `/api/version` 和 `/api/admin` 下在命名空间表中写作 `GET /`、`POST /`、`PUT /` 或 `PATCH /` 的模块根操作，同时接受命名空间路径及其带尾斜线形式，不发生重定向。`PATCH` 和 `DELETE /api/admin/nodes/{id}` 也接受尾斜线。两种形式使用相同的鉴权和 handler；其他端点不会自动增加尾斜线别名。
- `/api` 及 `/api/...` 的所有响应均使用 `Cache-Control: no-store`，包括鉴权和路由错误。API 请求体上限为 24 MiB，个别接口可以设置更小的上限。限制在读取请求体时生效；未读取的超大请求体不会将路由 404 或 405 改为 413。
- 方法名区分大小写。服务实现 GET、HEAD、POST、PUT、PATCH 和 DELETE。其他方法，包括 OPTIONS、TRACE、CONNECT、`BREW` 和小写 `get`，在路由及文件回退前返回 501；API 响应使用 `not_implemented`，非 API 响应使用纯文本。这些响应不包含 `Allow`。
- 对于已实现的方法，未知 API 路径返回 `404 not_found`；已有 API 端点不允许的方法返回 `405 method_not_allowed`，并通过 `Allow` 列出已注册方法。API 端点的 GET 不隐含 HEAD。安装脚本仅允许 GET 和 HEAD，其他已实现的方法返回 405 和 `Allow: GET, HEAD`，不进入下载鉴权或文件回退。
- JSON 请求体端点要求合法的 `application/json` 媒体类型，允许 `charset=utf-8` 等合法参数；媒体类型参数格式错误时返回 `415 unsupported_media_type`。

- API 基础路径：`/api`
- JSON 请求字段名区分大小写；各接口未另行约束时，未知字段会被忽略。重复的对象键和无效 UTF-8 按无效 JSON 拒绝。未设置的普通响应集合序列化为空数组或空对象；可选的空集合可能省略。客户端解析 JSON 响应时，不得依赖空白字符、对象键顺序或 HTML 字符转义形式。
- Dash 只支持根路径部署，不支持在 `app.public_url` 中配置路径前缀
- `app.public_url` 接受 HTTP 和 HTTPS；主机必须是 IP 字面量或 ASCII DNS 名称，可选端口范围为 1～65535；国际化域名必须使用 IDNA/punycode 形式；裸 IP 默认使用 HTTP，裸域名默认使用 HTTPS
- JSON 错误包装：

```json
{ "code": "<string>", "message": "<string>" }
```

### 鉴权模型

| 方式                                   | 用途                                                |
| -------------------------------------- | --------------------------------------------------- |
| 管理员密码                             | `POST /api/auth/login`                              |
| refresh cookie + `X-CSRF-Token`        | `POST /api/auth/refresh`、`POST /api/auth/logout`   |
| `Authorization: Bearer <access_token>` | 管理 API 和可选鉴权读取                             |
| `X-Node-Secret`                        | Node 上报、节点身份读取和 deploy 资产下载           |
| `upgrade_token` query                  | 只给旧 Node 自动升级使用的临时 deploy 资产下载授权  |

Bearer 可选端点会把缺失、格式错误、过期、已撤销或其他非法 Bearer token 当作匿名请求处理。这是有意设计：它们是提供可选管理员视图的公开端点，不是带游客兜底的鉴权端点。Refresh cookie 使用 `SameSite=Strict`，refresh/logout 还必须提交匹配的 `X-CSRF-Token`。
管理员密码通过 `monitor_dash_pwd` 提供，至少包含 8 个可见 ASCII 字符，且不得包含空白字符。

### 命名空间

| 前缀                                          | 鉴权                                                                                   | 资源                                                                                                                                                                                    |
| --------------------------------------------- | -------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/api/auth`                                   | 登录用管理员密码；刷新和登出用 refresh cookie + `X-CSRF-Token`；`/sessions*` 用 Bearer | `POST /login`、`POST /refresh`、`POST /logout`、`GET /sessions`、`DELETE /sessions/current`、`DELETE /sessions`、`DELETE /sessions/{sid}`                                           |
| `/api/version`                                | 无                                                                                     | `GET /`                                                                                                                                                                                 |
| `/api/front`                                  | Bearer 可选                                                                            | `GET /brand`、`GET /metrics`、`GET /metrics/{id}`、`GET /groups`                                                                                                                         |
| `/api/metrics`                                | Bearer 可选；历史指标默认只对已授权用户开放                                            | `GET /history`、`GET /uptime`、`GET /uptime/day`、`GET /online`（已废弃）                                                                                                               |
| `/api/statistics`                             | Bearer 可选                                                                            | `GET /access`                                                                                                                                                                           |
| `/api/statistics/traffic`                     | Bearer 可选；`PATCH /settings` 需要 Bearer                                             | `GET /settings`、`PATCH /settings`、`GET /ifaces`、`GET /summary`、`GET /daily`、`GET /monthly`                                                                                         |
| `/api/node`                                   | `X-Node-Secret`                                                                        | `POST /identity`、`POST /metrics`、`POST /static`、`POST /virt`                                                                                                                            |
| `/api/virt`                                   | 快照读取允许符合条件的游客，历史查询需要管理员 Bearer                                                         | `GET /{id}`、`GET /{id}/vms/{vmid}/history`                                                                                                                                              |
| `/api/admin/groups`                           | Bearer                                                                                 | `GET /`、`GET /map`、`POST /`、`PATCH /{id}`、`DELETE /{id}`                                                                                                                            |
| `/api/admin/nodes`                            | Bearer                                                                                 | `GET /`、`GET /deploy`、`POST /`、`PUT /display-order`、`PATCH /traffic-p95`、`PATCH /{id}`、`POST /{id}/upgrade`、`GET /{id}/virt/capabilities`、`GET /traffic/rebuild`、`POST /{id}/traffic/rebuild`、`DELETE /{id}` |
| `/api/admin/alerts/events`                    | Bearer                                                                                 | `GET /`、`GET /summary`、`GET /servers`                                                                                                                                                 |
| `/api/admin/alerts/rules`                     | Bearer                                                                                 | `GET /`、`POST /`、`PATCH /{id}`、`DELETE /{id}`                                                                                                                                        |
| `/api/admin/alerts/mounts`                    | Bearer                                                                                 | `GET /`、`PUT /`                                                                                                                                                                        |
| `/api/admin/alerts/settings`                  | Bearer                                                                                 | `GET /`、`PUT /`                                                                                                                                                                        |
| `/api/admin/alerts/channels`                  | Bearer                                                                                 | `GET /`、`POST /`、`GET /{id}`、`PUT /{id}`、`PUT /{id}/enabled`、`POST /{id}/test`、`DELETE /{id}`                                                                                     |
| `/api/admin/alerts/channels/telegram/mtproto` | Bearer                                                                                 | `POST /code`、`POST /verify`、`POST /password`、`POST /ping`                                                                                                                            |
| `/api/admin/system`                           | Bearer                                                                                 | `GET /theme-css`、`PUT /theme-css`                                                                                                                                                       |
| `/api/admin/system/dash-update`               | Bearer                                                                                 | `GET /status`、`GET /check`、`POST /run`、`GET /release-notes`                                                                                                                          |
| `/api/admin/system/settings`                  | Bearer                                                                                 | `GET /`、`PUT /`、`PATCH /`                                                                                                                                                             |
| `/api/admin/system/themes`                    | Bearer                                                                                 | `GET /`、`POST /upload`、`POST /{id}/apply`、`DELETE /{id}`                                                                                                                             |

### 匿名读取

- `/api/front/brand` 可匿名读取。
- `GET /api/front/metrics` 的全量和分页响应均为 `{ "sent_at": "...", "nodes": [...] }`。`sent_at` 是 Dash 准备发送响应时的 UTC 时间，使用 RFC 3339 格式。它与每个节点的 `observation.received_at` 之差是距上次接收上报的时长。空结果返回 `nodes: []`。
- `GET /api/front/metrics/{id}` 返回单个节点，结构与 `nodes` 的一项相同。游客只能读取对其可见的节点。节点不存在、已删除、尚无上报，或对当前游客不可见时，返回 `404 not_found`。ID 无效时返回 `400 invalid_id`。
- `/api/front/metrics` 和 `/api/front/groups` 允许匿名读取，但匿名结果只包含游客可见节点。匿名 `/api/front/groups` 会省略没有游客可见节点的分组。
- `GET /api/metrics/online` **已废弃**，保留按上报样本数计算的 `24h` 和 `7d` 查询，游客可读取游客可见节点。响应头 `Deprecation: @1797292800` 表示自 2026-12-15 起废弃。新客户端应使用下方按观测时长统计的 Uptime 接口，两者的统计口径和响应结构不同。
- `/api/metrics/uptime` 和 `/api/metrics/uptime/day` 由 `uptime_guest_visible` 和节点游客可见性控制，不使用独立的历史访问设置。
- `/api/metrics/history` 默认需要 Bearer。只有 `history_guest_access_mode` 为 `by_node` 时，匿名读取才按游客可见节点放开。
- `/api/statistics/access` 可匿名读取，返回 `history_guest_access_mode`、`traffic_guest_access_mode` 和 `pve_guest_visible`。
- `/api/virt/{id}` 仅在 `pve_guest_visible` 开启且宿主机游客可见时允许游客读取。游客响应省略 IP，默认隐藏 VM 名称。`/api/virt/{id}/vms/{vmid}/history` 始终要求管理员认证。
- `/api/statistics/traffic/*` 的匿名读取由流量设置控制，并仍受节点游客可见性限制。
- `GET /api/front/metrics` 在节点配置了标签时，会在节点元数据中包含字符串数组 `node.tags`。

### 认证会话

- `POST /api/auth/login` 请求体必须包含 `password` 和 `persistence`；`persistence` 只允许 `session` 或 `persistent`。兼容字段 `username` 可以省略，Dash 的固定密码鉴权不会使用它。
- 登录成功返回 `{ "access_token": "...", "expires_at": "<RFC3339>", "csrf_token": "..." }`，并写入 refresh/CSRF cookie。
- 登录请求体为空、顶层值为 `null`、JSON 格式错误或字段类型不匹配时返回 `400 invalid_json`。对象中缺少 `persistence`、该字段为 `null` 或字符串取值不受支持时返回 `400 invalid_persistence`。凭据错误返回 `401 unauthorized`，超过登录频率限制时返回 `429 rate_limited`。
- Redis 和内存模式下，管理员均最多保留 255 个未过期会话。达到上限后，新登录返回 `401 unauthorized` / `invalid credentials`。已有会话仍可使用，包括数量已经超过上限的情况；刷新不额外占用会话名额。会话过期或撤销后释放名额。
- `POST /api/auth/refresh` 使用 refresh cookie 和 `X-CSRF-Token`，轮换会话并返回与登录相同的响应字段。`POST /api/auth/logout` 使用相同鉴权，成功返回 `204` 并清除会话 cookie。
- 默认 Redis 模式下，认证会话保存在 Redis 中，在过期或被撤销前可跨 Dash 重启和原地升级继续有效；使用 `--no-redis` 时，会话只存在于当前进程，并在 Dash 重启后失效。
- `GET /api/auth/sessions` 返回当前 Bearer token 用户的 `{ "sessions": [...] }`。每项包含 `id`、`expires_at`、`session_only` 和 `current`。
- `DELETE /api/auth/sessions/current`、`DELETE /api/auth/sessions` 和 `DELETE /api/auth/sessions/{sid}` 成功时返回 `204`。

### 契约规则

- 未知或格式错误的值在边界直接拒绝，不会静默归一化成另一个合法请求。
- JSON 请求体超过路由上限时返回 `413 body_too_large`。
- 自动绑定 JSON 请求体的接口要求提交 JSON 对象。JSON 格式错误、缺少请求体或顶层值为 `null` 时，默认返回 `400 invalid_request`，`POST /api/node/virt` 返回 `400 invalid_virt`。登录接口遵循上文的登录规则。对象内部各字段仍按对应接口的约定处理 `null`。
- 路径和查询参数的类型转换及数值范围校验先于 JSON 解码。例如，向 `PATCH /api/admin/nodes/0` 提交格式错误的 JSON 时，节点 ID 校验先失败，返回 `400 invalid_id`。
- 自动绑定查询参数的接口只接受每个声明参数出现一次。参数重复或查询串格式错误时返回 `400 invalid_request`，VM 历史查询返回 `400 invalid_query`。整数参数使用十进制，前后不加空格。不使用的可选整数参数应省略，空值会触发校验错误。
- 核心持久化存储和必需依赖失败会明确返回错误。文档声明的可选边界保留降级语义：Bearer 可选读取转为匿名视图，当前主题不可用时使用前端默认皮肤并暴露 `missing` 或 `broken` 状态。

### 非 API HTTP 路径

| 路径                          | 作用                                                                       |
| ----------------------------- | -------------------------------------------------------------------------- |
| `/theme/active.css`           | 实际解析出的主题 CSS；配置主题缺失或损坏时返回用于前端默认皮肤的空覆盖 CSS |
| `/theme/active.json`          | 实际解析出的主题 manifest；默认主题及回退到默认主题时返回 404              |
| `/theme/runtime.json`         | 公开 GET 和 HEAD，读取当前主题布局与样式，使用 `Cache-Control: no-store`   |
| `/theme/preview/{id}.png`     | 主题预览图                                                                 |
| `/theme-bootstrap.js`         | 启动主题引导脚本；固定使用 `Cache-Control: no-store`                       |
| `/deploy/linux/install.sh`    | Linux Node 安装脚本                                                        |
| `/deploy/macos/install.sh`    | macOS Node 安装脚本                                                        |
| `/deploy/windows/install.ps1` | Windows Node 安装脚本                                                      |
| `/deploy/*`                   | 打包携带的节点发布资产；需要 `X-Node-Secret` 或临时 `upgrade_token`        |
| `/`                           | SPA                                                                        |

`GET /theme/runtime.json` 一次解析主题，返回 `200` 和 `{ "manifest": {...}, "css": "..." }`。清单和样式分别沿用 `/theme/active.json` 和 `/theme/active.css` 的格式。启用管理员 CSS 时额外返回字符串 `custom_css`。默认主题及缺失或损坏回退时，若存在启用的管理员 CSS 则 `manifest` 为 `null`，`css` 为空字符串，否则返回无正文的 `204`。存储错误返回 `503 theme_unavailable`。默认主题下，`GET /theme/active.json` 返回 `404 not_found`。这两个接口的错误响应体均为 JSON。HEAD 无正文。

`GET` 和 `HEAD /theme/assets/{id}.{sha256}.{filename}` 公开已安装的主题图片，返回真实图片类型、`X-Content-Type-Options: nosniff` 和 `Cache-Control: public, max-age=31536000, immutable`。图片不存在或哈希不符返回 `404`，读取失败返回 `500`。

## 节点上报与更新

### 节点 HTTP 鉴权与静态上报

`/api/node` 下的接口在解码 JSON 前检查 `X-Node-Secret`。密钥缺失或无效时返回 `401 unauthorized`。凭据查询服务不可用时返回 `503 service_unavailable`。

这些接口按 IPv4 /24 或 IPv6 /40 网段共享限额，每分钟允许 600 次入口鉴权失败。只有密钥缺失或无效才计入限额。超额后，鉴权失败返回 `429 rate_limited`，有效密钥仍可通过。

`POST /api/node/metrics` 和 `POST /api/node/virt` 在写入前复核凭据。此时密钥已失效的请求不写入，返回 `401 unauthorized`，不计入入口限额。

`POST /api/node/static` 接受最大 1 MiB 的 JSON 请求体。写入成功返回 HTTP 200，响应体为 JSON 对象 `{}`。

### 节点运行时指标字段

- `POST /api/node/metrics` 接受可选的 `metrics.disk.smart`、`metrics.thermal` 和 `metrics.pressure`。旧 Node 可以不带这些字段。
- 每份指标报告的 `metrics.disk.base_io`、`metrics.disk.logical`、`metrics.network` 和 `metrics.disk.smart.devices` 合计最多 1024 项。所有提交项均在过滤或持久化前计入总量。超额整份拒绝，HTTP 返回 `422 invalid_metrics`，gRPC 返回 `INVALID_ARGUMENT` / `invalid_metrics`；仍受 1 MiB 报文大小限制。
- 指标入库截止时间为服务端接收时间后 5 秒，鉴权、请求体读取和节点锁等待均消耗该预算。预算耗尽的上报返回 `503 service_unavailable`，不写入指标；接收时间排序和 Node 原始 `timestamp` 的含义不变。
- 持久化的字节数、容量、计数器和 uptime 必须是有符号 64 位范围内的非负 JSON 整数；进程数和连接数使用有符号 32 位范围；`/api/node/static` 的上报间隔使用有符号 32 位范围，CPU 拓扑计数使用有符号 16 位范围。普通正整数的 JSON 编码不变，因此现有 Node 继续兼容。整数超出接收类型范围时返回 `400 invalid_request`；负数、非法比例或非法速率返回 `422 invalid_metrics` 或 `422 invalid_static_payload`。
- 写入 PostgreSQL 定长标识列的文本会在持久化前校验：Node 版本 64 字符，hostname 和磁盘名称 255，磁盘 ref 320，磁盘 kind/role 与 RAID health 16，网卡名称 64，文件系统类型及逻辑盘 health/level 32。静态 OS/platform/arch 限 32 字符，platform/kernel 版本限 255。路径、挂载点和硬件描述使用不定长 TEXT。超长值返回 `422 invalid_metrics` 或 `422 invalid_static_payload`，不会静默截断。
- 并发上报按服务端接收时间决定当前投影。因执行顺序倒置而较晚完成的旧接收样本仍写入指标历史，但不会覆盖当前指标、前台热点快照或触发新的告警评估；请求中的 `timestamp` 只作为 Node 上报时间保存，不决定当前投影顺序。
- `metrics.disk.smart` 是磁盘 SMART 运行时状态，进入独立热点缓存，不写入 PostgreSQL 指标快照。确认是物理盘的 SMART 温度可归约成按设备区分的 `disk.temp_c` 历史值。`metrics.thermal` 保存硬件温度传感器，位置在 metrics 根级；thermal 会写入 PostgreSQL 指标快照，但在前台缓存中作为独立字段缓存保存。
- `metrics.pressure` 是 Linux PSI（Pressure Stall Information）。它可以包含 `cpu`、`memory`、`io`，每项可带 `some` 和 `full` 数值组。每个组包含 `avg10`、`avg60`、`avg300` 百分比和累计 `total` 微秒。Dashboard 会把这些值保存成固定数值时序列；采集状态/原因字符串不持久化。缺失的组保持 `NULL`，表示不可用，不会当成 0 压力。
- `disk.smart.devices` 和 `thermal.sensors` 是数组。字段存在但结果为空时使用 `[]`，不是 `null`。
- `temp_c`、`power_on_hours`、`lifetime_used_percent`、`critical_warning`、`media_errors`、`high_c`、`critical_c` 等可选数值读不到时省略，不转换成 `0`。
- `disk.smart.devices[].critical_warning` 是 NVMe 的原始 critical warning bitset。`disk.smart.devices[].media_errors` 是可读到时上报的 NVMe SMART `media_errors` 计数；告警文案会用 SMART UI 条目号 `0E` 标识。`disk.smart.devices[].failing_attrs[]` 只包含当前 `FAILING_NOW` 的 ATA SMART 属性。
- SMART 和 thermal 的 `status` 是开放字符串。已知值包括 `ok`、`partial`、`unsupported`、`not_found`、`no_permission`、`timeout`、`error`、`no_cache`、`stale`、`no_tool`、`standby`。
- `disk.smart.status` 是采集状态，`disk.smart.devices[].health` 是磁盘健康结果。`status=ok` 且 `health=failed` 表示采集成功但磁盘健康失败。
- `status=no_cache`、`no_tool` 或 `unsupported` 不表示磁盘故障。`status=stale` 会保留最后一次 `devices[]`，同时标记缓存过期。
- `GET /api/front/metrics` 会把节点最新热点快照、SMART 字段缓存和 thermal 字段缓存组合成节点视图，返回 `disk.smart`、`disk.temperature_devices`、顶层 `thermal` 和顶层 `pressure`。`pressure` 直接取自该次指标快照。`disk.temperature_devices` 是后端推导出的物理盘名称列表，可作为 `disk.temp_c` 历史查询的 `device`。
- `/api/metrics/history` 支持 `cpu.temp_c`、`disk.temp_c` 和 PSI 平均值指标：`pressure.cpu.some_avg10|avg60|avg300`、`pressure.memory.some_avg10|avg60|avg300`、`pressure.memory.full_avg10|avg60|avg300`、`pressure.io.some_avg10|avg60|avg300`、`pressure.io.full_avg10|avg60|avg300`。CPU 温度来自 thermal 的 CPU 传感器。硬盘温度来自确认是物理盘的 SMART 设备；虚拟盘和 RAID 设备不会持久化。带 `device` 时查询 `disk.temperature_devices` 中的单块物理盘；不带 `device` 时聚合已持久化的物理盘记录。`30m`、`1h`、`12h`、`24h` 查询 raw；`1w` 查询 15 分钟聚合；`15d` 通过加权的 15 分钟聚合生成 30 分钟点；`30d` 查询 1 小时聚合。温度和公开 PSI 平均值使用相同聚合路径，聚合查询包含最新 real-time raw 尾部。

### Node 更新

- `POST /api/node/metrics` 成功响应包含 `update`。
- 无待升级任务时，`update` 为 `null`。
- 有待升级任务时，`update` 包含 `id`、`version`、`url`、`sha256` 和 `size`。
- `url` 可能包含短期有效的 `upgrade_token`，让旧 Node 不发送 `X-Node-Secret` 也能下载本次升级的精确资产。客户端必须按原样使用返回的 URL。
- 待升级任务是易失状态，Node 上报完全相同的目标版本或 SemVer 优先级更高的版本后清除。同一 SemVer 优先级但 build metadata 不同的版本视为不同节点二进制，仍可下发。

### Node gRPC 传输

原 HTTP 接口继续可用。`ithiltir.node.v1.Node` 服务复用 Dash 现有监听地址，通过 TCP 上的 HTTP/2 通信，不启用 `app.grpc_port`。TLS 代理须以 gRPC 转发 `/ithiltir.node.v1.Node/`。契约单源位于 `protocol/node.proto`；`bash scripts/generate-node-protocol.sh [node仓库目录]` 使用固定 Go 生成器版本同步两个仓库。

通过 metadata `x-node-secret` 鉴权。`Identify(Empty)` 返回 `install_id`、`created`、`protocol_version: 1`；`Metrics(Report)` 在 `Reply.json` 中返回原 JSON 响应及更新 manifest；`Static(Report)`、`Virt(Report)` 处理成功后返回 `Empty`。`Report.json` 使用原 UTF-8 JSON 载荷，保留缺失值和 64 位整数。指标/静态载荷仍限 1 MiB，VM 快照仍限 4 MiB。HTTP 和 gRPC 共享校验、接收截止时间、节点锁、状态更新和响应构造。

鉴权失败返回 `UNAUTHENTICATED`，按 IP 限流；限流或消息超限返回 `RESOURCE_EXHAUSTED`，非法 JSON/报告字段返回 `INVALID_ARGUMENT`。受理失败按原错误边界映射为 `UNAVAILABLE` 或 `INTERNAL`。VM 快照更新失败返回 `UNAVAILABLE`，错误标识为 `virt_unavailable`；HTTP 保持 `503 virt_unavailable`。

`Connect` 是 Node 主动建立的独立双向查询流，首条能力声明须在 5 秒内到达。重连替换该节点的旧会话。派发前及连接期间每秒复查凭据；双方每 20 秒发送心跳，60 秒无消息关闭连接，心跳不刷新指标和在线率。查询总预算 10 秒，每节点最多 32 个待完成查询，结果上限 2 MiB。断线使待完成查询失败，不自动重放。

Node 设置 `ITHILTIR_NODE_TRANSPORT=http|grpc|auto` 选择传输，默认 `http` 以兼容已有安装。`grpc` 只使用 RPC；`auto` 在上报前探测 `Identify`，成功后该目标在进程生命周期内固定使用 gRPC，探测不可达或不兼容时可选择同 URL、同协议的 HTTP。鉴权/授权失败不切换到 HTTP。auto/grpc 不允许因 TLS 失败降级到明文；显式或默认 HTTP 保留原回退行为和 `--require-https` 限制。Node 禁用策略重试（gRPC 仍可透明重试确定尚未处理的调用），指标应答不确定时不跨传输重发，按原周期采集下一份指标；VM 快照继续按采样时间去重。

## 监控数据查询

### 节点 Uptime

- `GET /api/metrics/uptime`（兼容尾斜线）返回 `{enabled, timezone, generated_at, warning_sla, error_sla, nodes}`。每个节点包含字符串 `server_id` 和按日期升序排列的 45 个 `days`，包括今天；每天包含 `date`（`YYYY-MM-DD`）、`percent`（0～100 或 `null`）和 `observed_ms`（已观测毫秒数）。日期使用 `app.timezone`，未配置时使用服务端本地时区；没有观测的日期也始终返回。
- 已认证请求返回全部未删除节点。游客只有在 `uptime_guest_visible` 开启时才能读取游客可见节点；关闭时日统计返回 `200`、`enabled: false` 和空节点列表。SLA 阈值来自系统设置，不影响采样。
- `GET /api/metrics/uptime/day?server_id=<id>&date=YYYY-MM-DD`（兼容 `/day/`）返回 `{date, hours, observed_ms}`，两个数组各有 24 项，按当地钟表小时索引。缺失和未来小时的百分比为 `null`、观测毫秒数为零；夏令时跳过的小时为未知，重复小时合并时长。游客访问关闭返回 `403 forbidden`；对游客，隐藏、删除或不存在的节点统一返回 `404 not_found`。节点 ID 非法或日期超出同一 45 天窗口时返回 `400 invalid_request`，数据库故障返回 `503 service_unavailable`。
- 在线率为 `100 × 在线毫秒数 / 观测毫秒数`，按时长加权。一次上报的有效区间从服务端接收时间延续至 `app.node_offline_threshold` 之后，重叠区间只计算一次；节点首次创建当前指标行时开始统计。只计入已结束的分钟，正常在整分后 6 秒归集，今天和当前小时的值最多约滞后一分钟加归集延时。缺失分钟表示未知，不计入分母；百分比不保证覆盖完整，`observed_ms` 表明已观测时长。
- 卡片的日统计独立每 60 秒刷新，仅在展开某天时加载小时明细。关闭游客访问会隐藏 Uptime；退出登录后丢弃已认证状态下读取的 Uptime 数据。

### 告警指标

- 内置 SMART 健康失败和 NVMe 关键告警规则和内置 RAID 失效规则一样默认挂载。
- 用户自定义规则可使用 `disk.smart.failed`、`disk.smart.nvme.critical_warning`、`disk.smart.attribute_failing`、`disk.smart.max_temp_c` 和 `thermal.max_temp_c`。
- `disk.smart.failed` 只统计 SMART 健康结果为 `failed` 的设备，不把 `no_cache`、`no_tool`、`unsupported` 或其他采集状态计为磁盘故障。
- `disk.smart.nvme.critical_warning` 统计 `critical_warning` bitset 非 0 的设备数。`disk.smart.attribute_failing` 统计当前 `FAILING_NOW` 的 SMART 属性数。
- 缺失 `disk.smart` 不表示 SMART 故障。节点没有 SMART 上报时，内置 SMART 规则不会触发。

### 流量统计

- `GET /api/statistics/traffic/settings` 返回 `guest_access_mode`、`usage_mode`、`cycle_mode`、`billing_start_day`、`billing_anchor_date`、`billing_timezone` 和 `direction_mode`。其中账期字段仅用于兼容旧响应结构，固定表示应用时区中从 1 号开始的自然月，不再是可修改的全局默认值。
- `PATCH /api/statistics/traffic/settings` 只接受 `guest_access_mode`、`usage_mode` 和 `direction_mode` 的局部更新。提交任意账期字段返回 `400 billing_cycle_is_per_node`；账期必须通过节点接口修改。Lite 切换为 Billing 时，后台 Facts 物化器从最近 30 分钟开始，`204` 响应不会等待物化完成；Lite 期间更早且仍在保留期内的节点事实可通过节点重建接口按需补齐。Billing 切换为 Lite 不等待运行中的重建任务；该任务会在下一分块检查时停止。成功返回 `204`。
- 可修改字段的允许值：`guest_access_mode`: `disabled`、`by_node`；`usage_mode`: `lite`、`billing`；`direction_mode`: `out`、`both`、`max`、`max_bucket_p95`。
- 流量查询使用每个节点显式保存的账期字段。只有 `traffic_direction_mode=default` 会继承全局统计方向，其余值均为节点覆盖。
- `lite` 和 `billing` 模式都会使用有效账期作为月度边界；`billing` 额外启用日统计、P95、覆盖率、5 分钟事实和月度计费快照。
- `GET /daily` 要求 `usage_mode=billing`，否则返回 `409 traffic_daily_requires_billing`。`period` 可选，允许 `current`、`previous`，省略时为 `current`。
- `GET /monthly` 支持 `months` 和 `period`。`months` 必须在 1 到 24 之间，非法值返回 `400 invalid_request`；`period=current` 从本账期开始，`period=previous` 从上账期开始，省略时为 `current`。响应字段 `includes_current` 在 `period=current` 时为 `true`，在 `period=previous` 时为 `false`。
- `out` 取出站，`both` 取入站和出站之和，`max` 对每项指标取入站和出站中的较大值。`max_bucket_p95` 的总流量和峰值与 `max` 相同。计算 P95 时，每个有效的 5 分钟桶取入站、出站平均速率中的较大值，去掉最高的 5% 样本（数量向下取整），取剩余样本中的最大值。该模式省略 `selected_p95_direction`。
- 流量 summary、daily、monthly 响应保留原始 `in_*` 和 `out_*` 字段，并通过 `selected_bytes`、`selected_p95_bytes_per_sec`、`selected_peak_bytes_per_sec` 及其方向字段暴露当前计费视图。
- 客户端使用 `coverage_ratio`、`data_complete`、`gap_count` 和 `reset_count` 展示样本覆盖率和准确性提示。
- `p95_status` 为 `available` 时才会返回 P95 数值。在 `max_bucket_p95` 模式下，旧月度快照仍可返回已保存的入站和出站 P95，`selected_p95_bytes_per_sec` 可能为 `null`。

### 虚拟机当前快照

- `POST /api/node/virt`：使用 `X-Node-Secret`，节点归属由密钥决定；JSON body 上限 4 MiB，不影响 `/api/node/metrics` 的 1 MiB 限制。成功返回 `204`，不携带更新 manifest。
- `GET /api/virt/{id}`：使用下述 VM 访问策略。返回 `{ "snapshot": ..., "received_at": ..., "stale": false }`。节点存在但未上报时，前两项为 `null`、`stale` 为 `true`；节点不存在或已删除时返回 `404 not_found`。
- `GET /api/admin/nodes/deploy` 返回布尔字段 `pve`，表示本机安装包是否包含与内置 Node 版本匹配且校验通过的 PVE 工具。为 true 时，管理台提供 PVE 部署命令，由去掉 `sudo` 的 `scripts.linux.command_prefix`、节点 secret 和 `--pve` 组成，在 root shell 中执行。`scripts` 的键仍为 `linux`、`macos` 和 `windows`。

Node 上报体与管理员快照使用以下结构；游客快照会裁剪下述隐私字段：

```json
{
  "schema": 1,
  "provider": "pve",
  "host": "pve-a",
  "collected_at": "2026-09-28T10:00:00Z",
  "last_success_at": "2026-09-28T10:00:00Z",
  "ttl_seconds": 90,
  "status": "ok",
  "vms": [{"id": 100, "name": "guest", "status": "running", "template": false, "collected_at": "2026-09-28T10:00:00Z", "ttl_seconds": 90, "cpus": 2, "cpu_ratio": 0.25}]
}
```

`status` 为 `ok` 或 `error`。成功时 `last_success_at` 为最近一次成功读取 VM 清单的时间，可早于快照组装时间 `collected_at`，`vms: []` 表示成功枚举且没有 VM；失败时必须提供 `error`，可保留上次成功的 VM 列表及时间，没有历史样本时允许 `vms: null`。读取接口以成功采样时间和接收时间共同判定过期；重新上传旧缓存不会刷新其采样时间，同时间戳的重试不会刷新接收时间。较旧报告返回 `204` 但不覆盖当前快照。

每台 VM 的必填字段为 `id`、`name`、`status`、`template`；可选字段为 `qmp_status`、`cpus`、`cpu_ratio`、`memory_bytes`、`memory_limit_bytes`、`disk_capacity_bytes`、`disk_read_bytes`、`disk_write_bytes`、`net_in_bytes`、`net_out_bytes`、`net_rate_limits_mbps`、`uptime_seconds`、`ips`。缺失表示未知，不补零。CPU 按相邻 `/proc` 进程计数差值除以时间和 VM vCPU 数计算，首次采样未知；内存采用扣除文件缓存的 cgroup 用量，有 balloon 数据时使用来宾总量减空闲量；磁盘容量为低频查询的 PVE `maxdisk`；磁盘和网络字节数为累计计数，不是速率或来宾文件系统用量。`qmp_status` 保留暂停等 QEMU 状态。关机 VM 保留在清单中，模板排除；只有 QMP 状态为 `running` 才上报动态指标和 IP。

每台 VM 使用独立的可选 `collected_at`、`ttl_seconds`（helper 使用 90 秒）记录实际观测时间，而非外层快照组装时间。缺少观测时间表示动态指标未知。helper 和 Dash 对过期 VM 省略 CPU、内存用量、磁盘/网络计数和运行时长，将状态标为 `unknown`，同时保留原观测时间及配置信息；IP 新鲜度仍独立判断。

可选 `net_rate_limits_mbps` 按网卡名（如 `net0`）上报 PVE 配置限速，值为 JSON 数字，单位 Mbps（1 Mbps = 1,000,000 bit/s），四舍五入至两位小数；JSON 数字不补尾随零。PVE `rate` 按 MiB/s 换算，例如 `12.5` 上报 `104.86`。同一值分别适用于收、发方向，不是 VM 所有网卡共享的总额度。`0` 表示该网卡未配置限速；字段缺失表示未采集到网卡配置。helper 每轮直接读取本机 `/etc/pve/qemu-server/<vmid>.conf` 的当前配置，忽略待应用修改和快照段；限速值解析失败时省略该字段并记录日志，基础指标继续上报。

Guest Agent IP 通过可选 `ips` 数组返回，每台 VM 最多 1024 个不重复的 IPv4/IPv6 地址，包含私网地址，排除回环、链路本地、未指定、多播及非法地址。IP 通过本机 QGA socket 独立采集，只查询 QMP 状态明确为 `running` 且启用了 Guest Agent 的 VM。调度器每 3 秒检查到期任务，最多 8 路并发，每台 VM 总超时 3 秒，每轮预算 10 秒，轮次不重叠。成功后间隔 60 秒再查，失败按 1、2、5 分钟退避；健康刷新优先，失败重试最多占用 2 个槽位。这些间隔是最小等待时间，负载饱和时查询可能推迟。VM 重启或 agent 配置变化会清除该 VM 的旧 IP 和冷却状态。helper 进程锁保证单进程运行，IP 采集循环等待当前轮次完成后再启动下一轮；仅 root 可读的 `/run/ithiltir-node/pve-guest` 状态可跨 helper 重启保留，宿主重启后重建。基础采集只读 IP 缓存，不等待 QGA。

可选字段 `ips_collected_at`、`ips_ttl_seconds` 独立描述 IP 样本新鲜度。helper 使用 900 秒 IP TTL；复用时保留原采样时间，省略过期样本以及已知早于 VM 本次启动的样本。成功查询无地址时可以只有新鲜度字段而没有 `ips`。查询失败仅在原 IP 样本未过期时继续使用；读取方必须单独判断 IP 新鲜度，不能只看快照 `stale`。兼容不带这两个字段的报告，此时 IP 新鲜度未知；提供时，IP 时间必须非零且不晚于外层快照的 `collected_at`，TTL 为 1–3600。IP 时间可以晚于该 VM 的 `collected_at`。

最多 4096 台 VM，ID 不得重复；名称和宿主名最多 255 字节，状态字符串最多 64 字节，错误最多 1024 字节；计数器必须是非负有符号 64 位整数。`ttl_seconds` 为 1–3600，采集时间不能超前服务端时间超过 5 分钟。非法 JSON 或数据返回 `400 invalid_virt`；超限返回 `413 body_too_large`；密钥无效返回 `401 unauthorized`（仅入口鉴权失败受限流约束）；快照更新失败返回 `503 virt_unavailable`。

该接口只暂存宿主机 VM 当前快照，不生成独立节点、不更新宿主在线率、不写宿主历史或流量统计。Dash 在 Redis 中缓存每宿主最新一份快照，`--no-redis` 模式使用进程内存。两种模式均从接收时间起保留 10 分钟，重复或较旧报告不刷新接收时间和过期时间。采样时间已超过 10 分钟的报告返回 `204`，但不再缓存。新鲜度继续使用报告中的 `ttl_seconds`，因此快照可能在缓存到期前已标记过期。缓存到期或内存模式重启后，`snapshot`、`received_at` 为 `null`，`stale` 为 `true`，直到收到新样本。Redis 模式下，Dash 重启后仅可继续读取 Redis 仍保留且未超过原过期时间的快照。Redis 读写失败返回 `503 virt_unavailable`，不会当作空快照，也不切换到内存。暂不提供 LXC、HA 配置和 VM 控制接口；VM 历史按下述接口实时查询。

快照读取接口还返回 `vm_cpu_threshold`（整数，默认 80）、`vm_memory_threshold`（整数，默认 90）、`vm_memory_enabled`（布尔值，默认 false），没有快照时也返回这些字段。`GET /api/admin/nodes` 返回上述持久化节点设置，并提供可选的 `os`、`platform`、`kernel_version` 字段用于识别系统。`PATCH /api/admin/nodes/{id}` 接受这三个设置字段；未提交或为 null 时保留原值。阈值必须为 1–100 的整数，范围错误返回 `400 invalid_vm_threshold`，字段类型错误返回 `400 invalid_request`。

节点高级设置弹窗配置 VM 历史图表标注，非 PVE 节点的入口置灰禁用。CPU 使用百分比阈值。内存标注需显式开启，并使用每个历史点的 `memory_limit_bytes` 计算参考线；上限缺失或为零时不能判断。标注按所选 AVERAGE/MAX 值统计严格超过阈值的采样点，不把缺失值补零，也不据此认定持续超限。这些设置不发送通知。

### PVE 历史查询

系统设置包含 `pve_guest_visible` 和 `pve_guest_names_visible`，均默认 `false`。游客读取快照要求访客访问开启且宿主机游客可见。游客响应始终省略 `ips`、`ips_collected_at`、`ips_ttl_seconds` 和原始采集错误 `error`；仅在名称展示开启时返回 `name`，`status` 仍表示采集是否失败。GET、PATCH、PUT `/api/admin/system/settings` 均支持这两个字段；省略或为 `null` 的更新保持原值。管理员访问不受影响。

`GET /api/virt/{id}` 的游客访问受全局开关和宿主机可见性控制：关闭时返回 `403 forbidden`；开启时，隐藏、不存在或已删除的宿主机返回 `404 not_found`。读取访问设置或节点可见性失败时返回 `503 virt_unavailable`。`GET /api/virt/{id}/vms/{vmid}/history` 要求有效的管理员 Bearer token；未提供、无效或过期时，在数据库和节点查询前返回 `401 unauthorized`。响应使用 `Cache-Control: no-store`。

历史接口从已连接节点的 PVE RRD 读取数据。参数：`timeframe=hour|day|week|month|year`，默认 `hour`；`consolidation=AVERAGE|MAX`，默认 `AVERAGE`。响应包含 `source: "pve_rrd"`、`vm_id`、`timeframe`、`consolidation`、`collected_at`、`points`。每点包含 `timestamp`；可选字段为 `cpu_ratio`、`memory_bytes`、`memory_limit_bytes`、`disk_read_bytes_per_second`、`disk_write_bytes_per_second`、`net_in_bytes_per_second`、`net_out_bytes_per_second`。缺失值表示未知，历史聚合和分辨率由 PVE 决定；`collected_at` 是读取时间，不是每个历史点的采样时间。

历史查询错误：`400 invalid_query`/`invalid_id`、`401 unauthorized`、`404 not_found`（节点）/`vm_not_found`（VM）、`429 busy`、`501 unsupported`、`503 node_offline`/`virt_unavailable`、`504 deadline_exceeded`、`502 source_unavailable`/`invalid_result`。查询要求本地新鲜的成功 VM 清单及支持历史查询的 helper 服务。Dash 不持久化 VM 历史，不将其计入宿主流量、在线率或计费。

`GET /api/admin/nodes/{id}/virt/capabilities` 仅供管理员进行安装诊断，返回 `{"connected":true,"pve_history":true,"version":"...","helper_version":"..."}`；会话断开时能力标志为 false。缺少鉴权时返回 `401 unauthorized`。

有权限的访客可点击面板卡片上的 PVE 系统图标进入 `/pve/{id}`，查看 VM 列表和当前指标。管理员可展开 VM 行查看 IP、详情和历史曲线；`?vm={vmid}` 选择虚拟机。其他系统图标保持展示用途。离线或过期快照在 10 分钟缓存保留期内仍可查看；历史查询要求节点查询会话在线。

## 后台管理

### 管理节点

- `GET /api/admin/nodes/` 包含 `traffic_p95_enabled`、`traffic_cycle_mode`、`traffic_billing_start_day`、`traffic_billing_anchor_date`、`traffic_billing_timezone`、`traffic_direction_mode`、`tags` 和 `version`。`tags` 始终是字符串数组。
- `version.version` 是 Node 最后上报版本；缺失、非法或低于受支持节点版本下限时，`version.is_outdated` 为 true。上报的 Node 版本支持自动更新协议时，`version.supports_auto_update` 为 true；平台支持和打包更新资产是否可用会在请求升级时继续校验。
- `PATCH /api/admin/nodes/{id}` 接受 `traffic_p95_enabled`、`tags` 和节点流量字段。非账期字段未提交时保持不变。节点账期字段是原子组：只要提交 `traffic_cycle_mode`、`traffic_billing_start_day`、`traffic_billing_anchor_date` 或 `traffic_billing_timezone` 中任意一个字段，就必须同时提交 `traffic_cycle_mode` 和该模式使用的全部字段，否则返回 `400 invalid_traffic_cycle_settings`。账期和统计方向变更立即生效；账期改变时，该节点受影响的月度派生数据会失效，并在后台从新旧当前账期较早的起点局部重算仍在保留期内的网卡 raw。局部重算期间只暂停该节点的 Lite 实时累计，不会回退全局进度或阻塞其他节点；受影响节点在追平前可能暂时没有当前账期统计或只显示部分覆盖。`calendar_month` 使用 `traffic_billing_timezone`；`clamp_to_month_end` 使用 `traffic_billing_start_day` 和 `traffic_billing_timezone`；`whmcs_compatible` 使用 `traffic_billing_anchor_date` 和 `traffic_billing_timezone`，`traffic_billing_start_day` 由锚点日期推导。兼容旧客户端的输入别名 `default` 仍可在不带账期字段时提交，但会保存为从 1 号开始的显式 `calendar_month`。`tags` 接受字符串数组；值会 trim，空值和重复值会被删除，`[]` 表示清空标签。响应中的 `traffic_cycle_mode` 只包含 `calendar_month`、`whmcs_compatible`、`clamp_to_month_end`；`traffic_direction_mode` 允许 `default`、`out`、`both`、`max`、`max_bucket_p95`。
- `PATCH /api/admin/nodes/{id}` 会 trim `secret`；字段必须包含 8–128 个 Unicode 字符，否则返回 `400 invalid_secret`。提交的 `secret` 已属于其他节点时返回 `409 duplicate_secret`。
- 提交的节点 `name` 会 trim，必须包含 1 到 64 个 Unicode 字符且不得含控制字符；非法值返回 `400 invalid_name`。
- `GET /api/admin/nodes/deploy` 在 `scripts` 下返回各平台的 `url` 和 `command_prefix`；把节点 secret 追加到 `command_prefix` 后就是可直接执行的一行安装命令。
- `PATCH /api/admin/nodes/traffic-p95` 接受 `ids` 和 `enabled`。`enabled` 必填。`ids` 必须是非空正整数数组，不能重复，最多 10000 项。该命令先校验所有节点 ID，再在一个事务中更新全部选中节点。成功返回 `204`；任一节点不存在或已删除时返回 `404 not_found`，且不会更新任何节点。
- `GET /api/admin/nodes/traffic/rebuild` 返回当前进程内的单例重建状态。没有任务时返回 `status=idle`；运行中包含 `server_id`、`running=true` 和 `started_at`；结束后保持 `completed` 或 `failed`，直到下一次任务替换。Dash 重启会终止运行中任务并把该状态重置为 `idle`。失败状态只暴露稳定的 `code` 和 `error`，不会返回内部错误字符串。
- `POST /api/admin/nodes/{id}/traffic/rebuild` 启动 Billing 专用任务，根据保留期内的网卡 raw 重建该节点的 5 分钟流量事实。成功返回 `202` 和同样的状态体；节点不存在或已删除时返回 `404 not_found`；Lite 模式返回 `409 traffic_rebuild_requires_billing`；已有任意重建任务运行时返回 `409 traffic_rebuild_running`。重建范围取网卡 raw 保留期与 `database.traffic_retention_days` 的交集。任务按 6 小时串行分块重写事实，并在同一事务中让重叠月度快照失效；分块之间释放流量写入门。运行中切换到 Lite 时，已开始的分块先完成，后续分块停止，任务以 `traffic_rebuild_requires_billing` 失败。超出保留窗口的数据不会被恢复。
- 非法 `tags` 返回 `400 invalid_tags`。
- 每个节点都保存显式账期。新节点默认为 `calendar_month` 且 `traffic_billing_start_day=1`；非 `whmcs_compatible` 模式保存空 `traffic_billing_anchor_date`；空 `traffic_billing_timezone` 在读取时使用应用时区。
- 节点的 `traffic_direction_mode` 为 `default` 时继承全局统计方向。设置为 `out`、`both`、`max` 或 `max_bucket_p95` 时，仅覆盖该节点的统计方向。
- 非法节点流量字段返回 `400 invalid_traffic_cycle_mode`、`invalid_traffic_cycle_settings`、`invalid_traffic_billing_start_day`、`invalid_traffic_billing_anchor_date`、`invalid_traffic_billing_timezone` 或 `invalid_traffic_direction_mode`。
- `POST /api/admin/nodes/{id}/upgrade` 成功返回 `204`；节点无法接收自动下发更新时返回 `409 node_upgrade_unsupported`；打包版本、平台或资产不可用时返回 `409`；Dash 无法生成旧 Node 临时下载授权时返回 `503 node_upgrade_grant_error`。

### 管理分组

- `GET /api/admin/groups/` 返回分组列表；`GET /api/admin/groups/map` 返回节点管理客户端使用的分组查找表。
- `POST /api/admin/groups/` 创建分组；`PATCH /api/admin/groups/{id}` 更新已提交字段；`DELETE /api/admin/groups/{id}` 删除分组。
- 分组名会 trim，不能为空，最多 64 个 Unicode 字符，且不得含控制字符。备注会 trim，最多 255 个 Unicode 字符，且不得含控制字符。创建时分别返回 `400 invalid_name` 或 `invalid_remark`；更新时任一非法值返回 `400 invalid_fields`，两个字段都未提交时返回 `400 no_fields`。

### 管理告警事件

- `GET /api/admin/alerts/events` 返回活跃节点的告警事件 `{ "items": [...], "next_cursor": "...", "has_more": true }`，不包含已删除节点。`has_more=false` 时 `next_cursor` 为 `null`。每项包含 `id`、`rule_id`、`rule_generation`、`server_id`、`server_name`、`server_hostname`、`status`、`metric`、`rule_name`、`first_trigger_at` 和 `last_trigger_at`。`server_ip`、`closed_at`、`current_value`、`effective_threshold`、`close_reason`、`title` 和 `message` 在有值时返回。节点快照过期或暂时不可用不会关闭已有的非离线告警；只有新鲜样本明确证明条件消失后，事件才会报告为已恢复。
- 查询参数：`server_id` 可按节点筛选；`status` 允许 `open`、`closed`、`all`，省略时为 `open`；`metric` 按告警指标名筛选；`from` 和 `to` 为可选 RFC3339 时间，提供时按 `last_trigger_at` 过滤；`limit` 默认 200，最大 500；`cursor` 传入上一页响应的 `next_cursor` 后按 `last_trigger_at DESC, id DESC` 继续读取下一页。
- `GET /api/admin/alerts/events/summary` 返回每台存在未恢复告警的节点摘要 `{ "items": [...] }`。每项包含 `server_id`、`open_count`、`last_trigger_at`、`metric`、`rule_name` 和 `metrics`，用于节点概览显示当前告警状态。`metric` 和 `rule_name` 表示最近一条未恢复事件；`metrics` 按最近触发时间倒序列出未恢复事件指标。摘要不按时间过滤。
- `GET /api/admin/alerts/events/servers` 返回可用于筛选的活跃服务器选项 `{ "items": [{ "id": 1, "name": "..." }] }`。

### 管理告警挂载

- `GET /api/admin/alerts/mounts/` 返回规则、节点及每个节点的挂载状态。
- `PUT /api/admin/alerts/mounts/` 接受非空 `rule_ids`、非空正整数 `server_ids` 和必填布尔值 `mounted`；重复 ID 会合并，未知规则或节点返回 `400 invalid_fields`。数据库更新成功后返回 `204`，后续告警评估在进程内排队；持久化或校验查询失败返回 `503 db_error`，不会返回缓存或告警运行时专用错误。

### 管理告警通知渠道

- `GET /api/admin/alerts/channels` 和 `GET /api/admin/alerts/channels/{id}` 返回脱敏后的渠道配置及投递健康状态。存量配置无法按当前 schema 解码时，对应渠道仍保留在成功响应中，但 `config` 为 `null`；单个非法渠道不会导致整个列表失败。管理界面会继续显示该渠道以供删除，但不允许编辑、启用、重新选作通知目标或测试。`delivery_status` 在首次成功投递前为 `unknown`；成功投递且当前无阻塞任务时为 `healthy`；存在投递失败或阻塞通知时为 `degraded`；渠道停用时为 `disabled`。
- 投递健康字段包括 `last_success_at`、`last_failure_at`、`consecutive_failures`、`last_error_code`、`last_error`、`next_retry_at`、`next_probe_at`、`pending_count` 和 `blocked_count`。没有值的可选时间及错误字段为 `null`。`next_retry_at` 是最早的瞬时失败重试时间，管理端按本地时间显示为 `YYYYMMDD HH:mm:ss`；`next_probe_at` 是最早的阻塞恢复探测时间。`pending_count` 包含待发送、发送中、重试、阻塞和暂停通知；`blocked_count` 是其中等待低频恢复探测的通知数。
- `updated_at` 表示最近一次渠道配置或启停状态变更；后台健康状态更新不会改变 API 返回的该时间。
- 渠道名会 trim，不能为空，最多 64 个 Unicode 字符，且不得含控制字符。非法创建或全量替换请求返回 `400 invalid_fields`。
- Telegram、邮件和 Webhook 的 `config.language` 均接受 `system`、`zh` 或 `en`。`system` 在消息入队时跟随后端 `app.language`；创建渠道或读取存量配置时，缺少该字段等同于 `system`。同类型渠道全量替换时，省略该字段会保留已有显式语言，以兼容旧客户端；改变渠道类型且省略时恢复为 `system`。告警、渠道测试消息和 Dash 更新通知都使用渠道语言。
- 通知标题和正文按渠道语言渲染后写入 outbox。修改渠道语言只影响之后入队的通知；已经入队的通知保留原有文本和语言。
- password、token、hash、session 和 Webhook secret 都是不透明凭据。兼容更新时，字段省略或严格为空字符串才继承存量值；强类型配置字段不接受 JSON `null`。通过校验的非空值不会 trim 或做其他规范化，首尾空白会保留。
- Webhook `url` 必须是包含非空主机名的绝对 HTTP 或 HTTPS URL，不允许用户信息或 fragment。
- `PUT /api/admin/alerts/channels/{id}` 全量替换渠道配置。保存同类型渠道后，处于重试、阻塞或暂停状态的通知会立即唤醒并重置重试次数预算；改变渠道类型会丢弃按旧类型创建的通知。如果请求读取当前 secret/session 后、提交前渠道已发生变化，请求会返回 `409 channel_changed`，不会覆盖更新的 revision。
- `PUT /api/admin/alerts/channels/{id}/enabled` 接受 `{ "enabled": true|false }`。停用会暂停尚未发送的通知；重新启用会立即唤醒这些通知，并保留此前的降级状态直到真实投递成功；单纯重新启用不会把渠道标为健康。
- `POST /api/admin/alerts/channels/{id}/test` 的远端发送窗口最长 10 秒。成功后会把本次受测配置标为健康并立即唤醒阻塞通知；测试失败会记录与后台 worker 相同的结构化投递错误。如果成功恢复状态或失败测试错误中的任一结果持久化失败，API 返回 `503 db_error`，不会返回尚未写入健康状态的测试结论。并发保存新配置时以新配置为准，旧 revision 的测试结果不会修改新配置的健康状态。
- Telegram Bot 收到 HTTP `429` 时，会采用 HTTP `Retry-After` 响应头和 Bot API JSON `parameters.retry_after` 中较长的等待时间，并受 worker 的重试上限约束。
- 通知 HTTP 客户端最多跟随五次重定向。每一跳都必须保持初始主机名和请求方法；同协议跳转必须保持有效端口，HTTP 可以升级到 HTTPS，HTTPS 降级、跨主机、含用户信息及同协议换端口都会被拒绝。通知请求是 POST，因此只跟随保留方法和请求体的 `307`/`308`，会把 POST 改成 GET 的 `301`/`302`/`303` 会被拒绝。Webhook 签名和渠道凭据只会在该跳通过检查后发送。重定向策略拒绝是确定性投递错误，会将渠道任务置为 `blocked` 并进入低频恢复探测，而不是按瞬时网络故障密集重试。
- `POST /api/admin/alerts/channels/telegram/mtproto/code` 成功时返回 `login_id` 和可选的 `timeout`（秒）。未返回 `timeout` 时，仍可用 `login_id` 提交验证码。
- `POST /api/admin/alerts/channels/telegram/mtproto/verify` 在登录完成时返回 `204`，无响应体。需要二次验证时返回 `200` 和 `{"password_required":true}`，客户端继续向 `/password` 提交密码。
- `/verify` 要求提交 `login_id` 和 `code`。任一字段缺失或去除首尾空白后为空时返回 `400 invalid_fields`。`login_id` 不存在或已过期时返回 `404 not_found`。
- 验证码错误时返回 `400 invalid_code`，可用原 `login_id` 重新提交正确的验证码。验证码过期时返回 `400 code_expired`，原 `login_id` 失效，必须重新调用 `/code` 发起登录。验证服务故障返回 `503 notify_error`，可保留验证码和 `login_id` 重试。
- `/telegram/mtproto/code`、`/verify` 和 `/password` 的 MTProto 登录状态故障返回 `503 login_state_error`。完成登录时只修改发起流程时对应渠道 revision 的 session；渠道被并发替换时，`/verify` 或 `/password` 返回 `409 channel_changed`，必须重新开始登录。
- 删除渠道会同时将其从告警设置中移除，并丢弃该渠道尚未发送的通知。

### 管理系统设置

- `GET /api/admin/system/settings` 返回 `history_guest_access_mode`、`dash_update_channel`、`dash_update_mode`、`logo_url`、`page_title`、`topbar_text`、`pve_guest_visible`、`pve_guest_names_visible`、`uptime_guest_visible`、`uptime_warning_sla` 和 `uptime_error_sla`。`dash_update_channel` 为 `release` 或 `prerelease`；`dash_update_mode` 为 `manual`、`notify` 或 `auto`。
- `PATCH /api/admin/system/settings` 只校验并更新请求实际提交的字段，因此并发修改不同字段不会互相覆盖，未改动的旧 HTTP Logo 也不会阻断其他字段修改。空更新返回 `400 no_fields`；提交字段非法时返回 `400 invalid_fields`。
- `PUT /api/admin/system/settings` 全量替换设置文档，必须提交 `history_guest_access_mode`、`dash_update_channel`、`dash_update_mode`、`logo_url`、`page_title` 和 `topbar_text`。
- `uptime_guest_visible` 默认为 `true`；`uptime_warning_sla`、`uptime_error_sla` 使用百分数，默认分别为 `99`、`95`。阈值按每日在线率定义：低于 warning 为黄色，低于 error 为红色，错误状态优先；必须满足 `0 <= error < warning <= 100`，允许小数。PATCH 和 PUT 中未提交或为 `null` 的 uptime 字段保持原值，以兼容旧客户端；非法阈值返回 `400 invalid_fields`，整个设置更新回滚。这些设置控制新增 Uptime 接口和卡片展示；采样及既有 `/api/metrics/online` 的鉴权保持独立。
- `logo_url` 可以是内置路径、同源绝对路径、base64 SVG、PNG、JPEG、GIF、WebP 或 ICO data URL，或外部 HTTPS URL；外部 HTTP URL 会被拒绝。
- 旧版本已保存的外部 HTTP Logo 会为兼容继续读取。在 HTTPS 页面上，浏览器仍可能按混合内容（mixed content）规则拦截；此时 Logo 和 favicon 会回退到内置 Logo。

### 管理主题

- `GET /api/admin/system/themes/` 返回可读取的内置和自定义主题。每项包含 `id`、`name`、`version`、`author`、`description`、`layout`、`format_version`、`deprecated`、`built_in`、`active`、`deletable`、`missing`、`broken`、`has_preview`、`created_at` 和 `updated_at`。当前主题包均返回 `format_version=2` 和 `deprecated=false`。
- 打包、上传和运行只接受显式声明 `format_version: 2` 的主题。缺失版本或使用其他版本会导致上传返回 `400 invalid_theme_package`。清单响应包含数字字段 `format_version`。
- `tokens.css` 定义语义变量，`recipes.css` 只接受[组件变量表](theme-variables.md#recipescss)中的属性。两个文件只允许 `:root` 和 `:root.dark`。函数按白名单校验，图片用 `theme-asset("file.webp")` 引用包内 `assets/` 下的 PNG、JPEG 或 WebP。具体限制见[主题制作指南](themes_CN.md)。
- 管理员通过 `GET /api/admin/system/theme-css` 读取 `{ "enabled": false, "css": "" }` 形式的独立覆盖配置。使用 `PUT` 提交同一完整结构，成功返回 `204`。两个字段必填，CSS 上限 128 KiB，启用时不得为空白。字段无效返回 `400 invalid_fields`，读写失败返回 `500 theme_storage_unavailable`。启用后 CSS 对全站公开。
- v2 清单必须包含 `layout` 对象，填 `{}` 使用默认布局。`/theme/active.json`、`/theme/runtime.json` 中的 `manifest`、管理端列表和上传响应均返回补齐默认值的 `layout`。`layout.admin` 包含 `navigation` 和 `frame`。`layout.dashboard` 包含 `summary`、`density`、`navigation`、`width`、`regions` 和 `nodes`，其中 `nodes` 包含 `view`、`details`、`metrics` 和 `regions`。非法布局上传返回 `400 invalid_theme_package`。详见[可选值与默认值](themes_CN.md)。
- 主题 CSS 只允许自定义属性声明。单文件不是有效 UTF-8、超过 1 MiB、声明总数超过 1024、自定义属性名超过 128 字节、值超过 4096 个 Unicode 字符，或值中含 `!important`、`url()`、`image-set()`、`src()`、`expression()` 等可加载资源的函数时，主题包会被拒绝。校验按 CSS 字符串、转义和函数 token 解析；这些单词在引号文本中仍合法，转义函数名也不能绕过限制。
- `POST /api/admin/system/themes/upload` 接受一个 `file` part，其中 ZIP 内容最大 20 MiB；整个 multipart 请求最大 21 MiB，额外 1 MiB 用于边界、头部和其他 framing 开销。Dash 为该上传路由提供最长 5 分钟的请求读取和响应写入窗口。
- 配置的当前主题 ID 即使对应主题包缺失或损坏也继续保留。运行时回退到前端内置默认皮肤；列表返回合成的 `missing` 或 `broken` 项，并通过 `X-Dash-Warning: theme_active_missing` 或 `X-Dash-Warning: theme_active_broken` 暴露状态，管理员仍可重新上传该主题包或选择其他皮肤。

### 管理 Dash 更新

- `GET /api/admin/system/dash-update/status` 返回最近一次 Dash 更新任务状态。`status` 为 `idle`、`running`、`completed` 或 `failed`。响应包含 `available`，并可能包含 `id`、`action`、`channel`、`target_version`、`phase`、`failure_code`、`recovery_path`、`started_at`、`finished_at`、`exit_code`、`log_tail` 和 `unavailable_reason`。必须继续恢复的失败事务使用 `failure_code=recovery_required`；`recovery_path` 指向本机保留的恢复文件。成功向前恢复后任务改为 `completed`；迁移前成功回滚后任务保持 `failed`，使用 `failure_code=rolled_back` 并清空恢复路径。
- `GET /api/admin/system/dash-update/check?channel=release|prerelease` 返回 `current_version`、`current_channel`、`target_channel`、`latest_version`、`install_revision`、`version_status` 和 `bundled_node_version`。`install_revision` 是用于固定后续执行计划的不透明 SHA-256 安装身份。`version_status` 为 `available`、`current`、`ahead` 或 `unknown`。省略 `channel` 时默认使用 `release`；`prerelease` 只检查 prerelease 发布。本机可用性、安装状态和 GitHub 查询在同一个有界响应预算内并行执行；非法 `channel` 返回 `400 invalid_fields`；本机更新器缺失或被恢复事务阻断时返回 `503 dash_update_unavailable`；GitHub Releases 查询失败或超时返回 `502 dash_update_check_failed`。
- `POST /api/admin/system/dash-update/run` 必须提交 `action=update|reinstall`、`channel=release|prerelease` 和 `lang=zh|en`。当前客户端还会把前一次检查中的 `target_version`、`expected_current_version` 和 `expected_install_revision` 原样提交；这三个字段必须同时存在。为兼容旧客户端，三个字段都省略时，服务端会在入队前执行有界且无副作用的新检查；任务提交使用独立的有界窗口。任务一旦持久预留，即使 transient unit 的提交结果暂时不确定，也以其状态资源为权威结果。不可变计划在执行器启动前持久化；执行器取得跨进程锁后校验当前版本和安装修订号。过期计划仍作为任务接收，但最终以 `failure_code=install_changed` 失败，绝不会另选目标。普通 `update` 要求目标版本更高；目标相同时会在任务持久化前返回 `409 dash_update_current`，调用方必须显式使用 `reinstall` 才能重新应用同一 release。成功返回 `202` 和状态体。已有任务正在运行时返回 `409` 和该任务的状态体。字段非法返回 `400 invalid_fields`，更新器不可用返回 `503 dash_update_unavailable`。
- `dash_update_mode=notify` 会让 Dash 按配置通道定期检查更新，并为每个已启用通知渠道入队可用更新提醒。`dash_update_mode=auto` 会定期检查并在发现更高版本时自动启动更新；无法启动更新器时入队失败通知，已启动任务进入终态后入队结果通知，成功启动本身不再单独通知。各渠道通过持久化通知 outbox 独立投递和重试。
- 管理端控制器基于 Linux/systemd，通过 transient unit 启动打包 Dash 二进制中的 `dash update execute`；`update_dash_linux.sh` 只保留为手工兼容包装。Release 包必须使用格式 v1，包含匹配的 `release.env`、`bin/dash`、`dist/index.html`、`deploy` 下覆盖五个受支持平台/架构目标的全部七个 node/runner 资产、`configs/config.example.yaml` 和 Linux 安装/更新脚本，且这些必需文件不能为空、`Ithiltir-dash/` 下只能有普通文件和目录。`release.env` 以 SHA-256 绑定每个内置资产，候选 Dash 二进制必须同时报告 manifest 中的 Dash 版本和打包节点版本。压缩大小、解压大小和条目数都有硬限制。更新任务可能重启 Dash，调用方收到 `202` 后必须容忍短暂断连。迁移或服务启动需要恢复时，以 root 执行 `DASH_HOME/bin/dash update recover`。
- `GET /api/admin/system/dash-update/release-notes?lang=zh|en` 从文档站返回 `{ "source_url": "...", "html": "..." }`；非法 `lang` 返回 `400 invalid_fields`；抓取失败返回 `502 release_notes_fetch_failed`。
