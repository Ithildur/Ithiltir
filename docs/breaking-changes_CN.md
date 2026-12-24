[<img src="../web/public/brandlogo.svg" alt="" width="20" height="20"> Ithiltir Dash](../README_CN.md) · [文档索引](https://www.ithiltir.dev/docs) · [English](breaking-changes.md)

# 破坏性变更

按版本从新到旧列出升级时需要调整的客户端、配置和部署脚本。

## 0.5.1（2026-12-24）

### 仪表盘

已移除访客的“节点布局”设置。节点视图和详情打开方式由当前主题决定。浏览器中保存的旧布局偏好不再生效，无需手动清除。

### HTTP 客户端

- `POST /api/admin/alerts/channels/telegram/mtproto/verify` 此前对验证码错误和过期都返回 `503 notify_error`。收到 `400 invalid_code` 时，提示用户重新输入验证码并沿用原 `login_id`。收到 `400 code_expired` 时，丢弃原 `login_id` 并重新获取验证码。收到 `503 notify_error` 时，保留当前登录状态以便重试。
- `POST /api/node/static` 成功时仍返回 HTTP 200，响应体由纯文本 `ok` 改为 JSON 对象 `{}`。自定义客户端应按状态码判断成功。现有 Ithiltir-node 无需调整。
- 需要 JSON 对象的接口拒绝顶层 `null`。登录时提交 `null` 返回 `400 invalid_json`，提交 `{}` 返回 `400 invalid_persistence`。路径和查询参数的数值范围在解码请求体前校验。
- 每个已声明的查询参数只传一次。查询串格式错误或参数重复会返回 HTTP 400。可选整数参数不用时应省略，例如告警事件的 `server_id` 和 `limit`。空值和带前后空格的整数会被拒绝。
- `GET /theme/active.json` 的 404 和 `GET /theme/runtime.json` 的 503 现在返回 JSON 错误对象。按状态码或 `code` 字段处理错误，分别为 `not_found` 和 `theme_unavailable`。
- 节点 HTTP 接口仅对入口鉴权失败限流。若密钥在接收请求后失效，指标和 VM 快照写入复核失败返回 `401 unauthorized`，即使入口限额已耗尽也不会返回 429。

### 源码集成

直接使用 Kit Go API 的扩展请参阅 [EiluneKit v0.6.0-beta.1 破坏性变更](https://github.com/Ithildur/EiluneKit/blob/v0.6.0-beta.1/CHANGELOG.md#breaking)。

## 0.5.0（2026-12-17）

从 `0.4.2` 升级前，备份 PostgreSQL 和配置文件，单独保存已有的 `configs/notify-config.key`。受管安装执行 `dash update` 时自动应用迁移 `0018`。手工部署先停止旧进程，在原 `DASH_HOME` 下用新版 `dash migrate` 完成迁移，再启动新版 Dash。

PostgreSQL 16 和 17 可继续使用。**应用 `0018` 后，Dash `0.4.2` 及更早版本会拒绝启动。** 回退时需恢复升级前的数据库、对应的密钥和旧版程序。

### 旧库升级到 0013

在原数据库执行 `SELECT max(version_id) FROM goose_db_version WHERE is_applied;` 确认版本。空库直接新装。版本在 `0013` 及以上的数据库走常规更新流程。旧库工具仅接受 `0001`～`0012`。

停止 Dash，备份 PostgreSQL，并单独备份已有的 `configs/notify-config.key`。将新版安装包解压到独立目录，进入其中的 `Ithiltir-dash/`。以下命令使用默认安装路径。**所有命令都要设置 `DASH_HOME` 指向原安装目录**，`-config` 只指定配置文件，不能指定密钥目录。

```bash
home=/opt/Ithiltir-dash
sudo env DASH_HOME="$home" ./tools/migrate-legacy -config "$home/configs/config.local.yaml"
```

工具完成通知配置加密和指标历史回填后停在 `0013`。跨越 `0011` 时，单独备份生成的 `$home/configs/notify-config.key`。原始指标的清理任务在后续迁移读取 `database.metrics_raw_retention_days` 后才启用，默认保留 8 天。需要保留更久时，请先在原配置中设置天数。

**受管安装**从新版包目录执行以下命令。它会下载目标版本、执行迁移并切换版本。确认成功后再启动已手动停止的服务。

```bash
sudo env DASH_HOME="$home" ./bin/dash update
```

`0.2.7` 及更早版本的旧二进制没有 `update` 子命令，旧版 `update_dash_linux.sh` 替换文件时会删除通知密钥。请勿使用这两个旧入口。

**手工部署**从新版包目录执行以下命令，然后部署并启动配套的新版 Dash，保留原配置和密钥。

```bash
sudo env DASH_HOME="$home" ./bin/dash migrate -config "$home/configs/config.local.yaml"
```

中断后检查数据库版本。低于 `0013` 时排除故障并重跑旧库工具，达到 `0013` 后只需继续相应的新版步骤。受管更新已进入恢复流程时，从新版包目录执行 `sudo env DASH_HOME="$home" ./bin/dash update recover`。不要启动旧版服务。回滚需一起恢复原数据库、密钥和对应版本的程序。

## 0.4.2（2026-12-12）

从 `0.4.1` 升级前，备份 PostgreSQL、`$DASH_HOME/themes/` 和原始主题包。迁移 `0017` 新增流量统计方向 `max_bucket_p95` 和月度快照列。迁移后不能只换回旧二进制。

主题包必须显式声明 `"format_version": 2` 和 `layout` 对象。旧包需将 `skin` 改为 `layout`，将 `admin.shell` 改为 `admin.navigation`。移除选择器中的 `[data-theme=…]`，把组件变量移到 `recipes.css`，按[主题制作指南](themes_CN.md)用原 ID 重新打包上传。未迁移的已选主题标记为 `broken`，页面回退到默认主题。

读取主题清单、主题列表和上传响应的客户端需改读 `layout` 和 `layout.admin.navigation`。选择 `max_bucket_p95` 后，流量 API 省略 `selected_p95_direction`。旧月度快照的 `selected_p95_bytes_per_sec` 可能为 `null`。

## 0.4.1（2026-11-23）

### 指标响应

`GET /api/front/metrics` 现在返回包含 `sent_at` 和 `nodes` 的对象。原先直接遍历顶层数组的客户端需改为遍历 `response.nodes`，分页响应也采用该结构。判断节点上报距今多久时，使用 `response.sent_at` 作为服务端当前时间。

### 本版数据库要求

从正式版 `0.4.0` 升级无需新增数据库迁移。

### 源码打包

从源码打包时，原先调用 `scripts/package.ps1` 的脚本需改用 `bash scripts/package.sh`。读取解包安装目录的脚本需将路径从 `<out>/build/Ithiltir-dash/` 改为 `<out>/<os>/<arch>/Ithiltir-dash/`。

## 0.4.0

### 数据库升级

- 从 `0.3.3` 升级会应用迁移 `0015` 和 `0016`。`0016` 新增默认关闭的游客 VM 名称开关。`0015` 新增 PVE 可见性和节点 VM 图表设置，删除未使用的通知/控制任务租约字段、恒为空对象的旧通知 `config` 列，以及固定的全局账期列。已有通知密文、渠道设置、节点账期、指标及流量历史保持不变，通知密钥无需更换。
- 升级前备份 PostgreSQL，并单独备份 `$DASH_HOME/configs/notify-config.key`。受管 `dash update` 会先停止 Dash，执行迁移后再启动新版本。手工部署应先停止旧 Dash，使用新二进制和原有 `DASH_HOME` 执行 `dash migrate -config <配置路径>`，然后启动连接该数据库的新二进制。
- Dash 与数据库结构必须配套升级。应用 `0015` 后，仅换回 `0.3.3` 二进制不构成回滚：旧二进制会拒绝启动于更高版本的 schema。受管更新中断时使用 `dash update recover`；迁移一旦开始，恢复会继续完成候选版本，不会让旧二进制连接已经变更的 schema。
- 新安装执行完整迁移链；已有安装只执行待应用迁移。

### Node 与 PVE 兼容性

- 现有 HTTP 节点上报保持兼容，Node 默认传输仍为 HTTP。Dash `0.4.0` 的 gRPC 上报和 PVE 监控配套 Node `0.3.0`，PVE 监控还需要同版本的 root helper 服务，无需增加第二个公开端口。
- Dash 发版流程会打入所选 Node release 的 PVE helper。打包 Dash `0.4.0` 前，应先发布 Node `0.3.0`，并提供 `Ithiltir-pve-cache-linux-amd64` 和 `Ithiltir-pve-cache-linux-arm64` 两个资产；helper 与内置 Node 使用同一版本。
- Node 自更新不会替换 root 所有的 PVE helper 和服务单元，带 `--pve` 重装会安装或更新它们，并配置历史查询所需的 gRPC 传输。反向代理需转发 gRPC。PVE 游客访问默认关闭。安装及代理配置见 [Node 部署说明](../deploy/node/README.md#optional-pve-monitoring)。

## 0.3.3（2026-09-19）

### Uptime 时长统计

- 从 `0.3.2` 升级会新增迁移 `0014` 并开始采集 Uptime 历史，不会自动追溯升级前的在线率。已有节点及指标历史保持不变。
- 早期 `0.3.3` 预发布版使用 `node_online.online` 和 `samples`；正式版使用 `online_ms` 和 `observed_ms`，小时聚合同步改为时长之和。旧布尔值不能还原分钟内的在线时长，不提供旧格式适配或伪造转换。
- 仍使用布尔版 `0014` 的测试实例需要停止 Dash，备份并重建 Uptime 分钟表、小时聚合及其任务，再应用正式版 `0014` 并运行 `dash migrate`。这会重新开始 Uptime 历史，节点及 CPU、内存等指标历史不重建。已使用时长结构的实例保留 Uptime 历史。数据库与 Dash 必须配套更新，Goose 不会自动重跑已经执行的 `0014`。

## 0.3.0（2026-08-01）

### 基础运行配置

- `monitor_dash_pwd` 至少包含 8 个可见 ASCII 字符，且不得包含空白字符；现有安装若使用更短的管理员密码，必须在启动升级后的 Dash 前完成替换。
- `app.public_url` 现在只接受 IP 字面量或 ASCII DNS 名称，端口范围为 1～65535；国际化域名必须配置为 IDNA/punycode 形式。
- 未知 YAML 字段和显式填写的非法时长会在启动时被拒绝，不再静默忽略或替换为默认值；省略时长字段仍使用文档定义的默认值。

### 通知渠道配置

- `dash migrate` 会使用 AES-256-GCM 加密完整通知渠道配置，把当前逻辑行中的明文替换为 `{}`，并且只在数据库尚无密文时创建 `$DASH_HOME/configs/notify-config.key`。该密钥必须与 PostgreSQL 分开备份。密钥缺失、格式错误或无法解密任一存量渠道时，启动会直接失败，不会生成替代密钥或回退到明文。该迁移不提供物理安全擦除：MVCC 死元组、表空闲空间、保留的 WAL、副本、物理备份和存储快照仍可能包含旧明文，必须按对应的存储及备份保留策略显式退役后才能解除敏感数据保护。
- 通知渠道在列表、更新、测试和发送通知时，均按当前严格 schema 校验数据库中的配置。列表和详情读取遇到非法渠道时，会保留该渠道并返回 `config: null`，不会导致整个响应失败。
- `api_id`、`smtp_port` 等整数字段不再接受数字字符串或值为整数的 JSON 浮点数。
- 未知配置字段会被拒绝。
- 不符合当前 schema 的存量配置必须删除后重新创建。管理界面会保留这些渠道以提供该恢复路径，同时禁止不安全的编辑、启用、选择和测试操作。
- 通知投递不再使用静默的 `failed_permanent` 终态。升级时，已有该状态的行会迁移为 `blocked` 并恢复低频自动探测；因此远端恢复后，历史通知可能再次送达。
- 停用渠道会暂停未发送通知；重新启用或以兼容类型替换配置会唤醒这些通知。删除渠道或改变渠道类型会明确丢弃不兼容的未发送通知。
- 渠道列表和详情响应新增投递健康字段，以及 `unknown`、`healthy`、`degraded`、`disabled` 四种 `delivery_status`。
- 渠道列表和详情响应还会返回 `next_retry_at`；唤醒兼容任务时会先重置其重试次数。
- 渠道名最多允许 64 个 Unicode 字符，且不得含控制字符。
- Webhook URL 只允许 HTTP(S)，不得含用户信息或 fragment，且最多 4096 字节。通知 HTTP 客户端最多跟随五次指向初始主机名的重定向；同协议跳转必须保持有效端口，只允许 HTTP 升级到 HTTPS，并在转发凭据前拒绝不安全跳转。POST 通知只跟随保留方法和请求体的 `307`/`308`；会降级为 GET 的 `301`/`302`/`303` 以及其他重定向策略拒绝会被记为 `blocked`，不再误按瞬时发送失败重试。邮件地址改为严格解析，收件人最多 100 个；所有渠道类型都对字段大小设置上限。
- 密码、token 和 secret 占位值仅在字段省略或值严格为空字符串时继承存量值。非空凭据材料不再 trim，首尾空白会作为凭据数据保留。
- MTProto 登录状态故障改用 `503 login_state_error`，不再使用绑定 Redis 实现的 `redis_error`。目标渠道在登录期间被替换时，完成登录返回 `409 channel_changed`，不会覆盖较新的配置。

### 节点标签

- 每个节点最多允许 32 个标签。
- 每个标签最多允许 64 个 Unicode 字符，且不得包含控制字符。
- 新写入的标签必须满足这些限制。读取存量标签时，Dash 会记录警告并丢弃不符合限制或超过数量上限的标签；存量 JSON 无法解析时整组标签为空。节点和其他指标仍会进入前台快照。

### 节点和分组元数据

- 节点名最多允许 64 个 Unicode 字符，且不得含控制字符。
- 新提交的节点 secret 会 trim，且必须包含 8～128 个 Unicode 字符；存量更短 secret 在轮换前仍可继续使用。
- Node 上报标识超过文档约定的 PostgreSQL 边界时，会在持久化前被拒绝；超长指标/静态上报现在返回 `422`，不再落到数据库错误。hostname 和磁盘标识已扩宽；操作系统路径、挂载点和硬件描述改用 `TEXT`。
- 升级迁移会在修改这些列类型前临时解压保留期内的磁盘指标 chunk，并重建可丢弃的连续聚合。运维侧需要预留临时数据库空间；迁移会恢复压缩策略，符合条件的 chunk 会在之后重新压缩。
- 分组名不能为空且最多允许 64 个 Unicode 字符；分组备注最多允许 255 个 Unicode 字符；两者均不得含控制字符。
- 空字符串不再代表节点流量模式或全局 `usage_mode=lite`；客户端必须提交允许的明确模式值。

### 告警规则

- 告警规则名称最多允许 128 个 Unicode 字符，且不得包含控制字符。
- 阈值和阈值偏移必须是有限数值；持续时间只允许 0、60 或 300 秒；冷却时间最多为 525600 分钟。
- 不满足当前规则约束的存量规则会被标记为非法；启动后的全量协调会以 `rule_invalid` 关闭该规则仍处于开放状态的告警事件。

### 鉴权、Redis 和运行态

- `auth.jwt_signing_key` 至少为 32 字节，且不得包含首尾空白。修改该密钥会使现有登录会话失效。
- 默认 Redis 模式要求 `redis.addr` 非空、实际服务端版本不低于 `6.2.0`，且配置账号允许执行 `PING` 和 `INFO server`。推荐 Redis `8.2.3+`；低于推荐版本但仍受支持时只记录警告，不阻断启动。不满足必要条件时 Dash 停止启动；`--no-redis` 跳过这些 Redis 要求。
- Redis 默认继续保存管理员会话，并保存可丢弃的前台缓存；`--no-redis` 才把会话和前台缓存放入进程内存。告警评估运行态和 MTProto 登录握手改为进程内状态，重启后重置；开放中的 firing 告警会从 PostgreSQL 恢复，pending 和 cooldown 不会恢复。
- 前台缓存迁移到带项目 namespace 的 `ithiltir:dash:front:v2:*` key 布局。已有 v1、未加 namespace 的 v2、告警运行态和 MTProto 登录态 key 会被忽略、不做双写，也不会在启动时自动删除。`auth:jwt:*` 作为会话兼容前缀继续使用，升级不会主动清除现有登录凭证。

### 皮肤清单

- 皮肤清单不允许未知字段。
- `skin.admin.shell`、`skin.admin.frame`、`skin.dashboard.summary` 和 `skin.dashboard.density` 均为必填字段，省略时不再补默认值。
- 不符合当前清单 schema 的存量自定义皮肤会被标记为损坏；替换皮肤包前，运行时使用默认皮肤。
- 主题 CSS 必须是有效 UTF-8，并新增明确的文件、声明数、属性名和值长度上限。可加载资源的函数和 `!important` 会在 CSS 转义解码后被拒绝；引号文本按语法结构解析，不再因为包含禁用单词而被误杀。

### 站点品牌

- 新写入的 `logo_url` 只接受同源绝对路径、base64 SVG/PNG/JPEG/GIF/WebP/ICO data URL 或外部 HTTPS URL。外部 HTTP URL、URL 凭据、非法 data URL 和其他图片媒体类型会被拒绝。
- 存量 HTTP Logo 为兼容继续读取，但 HTTPS 页面可能按混合内容规则拦截；此时 UI 回退到内置 Logo。

### 流量统计 API

- 账期改为归单节点所有。`PATCH /api/statistics/traffic/settings` 收到 `cycle_mode`、`billing_start_day`、`billing_anchor_date` 或 `billing_timezone` 时返回 `400 billing_cycle_is_per_node`；管理界面不再提供全局账期控件。
- 升级迁移会把所有存量 `traffic_cycle_mode=default` 节点解析为迁移前实际继承的全局账期，不排入重算，也不改变已有账期边界。新节点默认显式使用从 1 号开始的自然月。节点 PATCH 仍兼容旧输入 `traffic_cycle_mode=default`，但会规范化为该显式自然月，后续读取不再返回 `default`。
- 流量统计响应不再包含已废弃的 `stats.partial` 字段。客户端必须使用 `data_complete`、`coverage_ratio`、`gap_count` 和 `reset_count`。
- `GET /api/statistics/traffic/monthly` 只接受 1 到 24 的 `months`；超出范围返回 `400 invalid_request`，不再自动截断到 24。
- 节点流量重建只在 Billing 模式可用；Lite 模式返回 `409 traffic_rebuild_requires_billing`。运行中切换为 Lite 时，重建在下一分块检查停止。
- 升级迁移会把已有 `traffic_month_usage` 的 `covered_from` 初始化为对应 `cycle_start`，以保持旧版本“完整账期”的展示语义；这个值是兼容性假设，不是由历史原始采样证明的覆盖范围。
- 新的流量物化进度从升级时最近 30 分钟开始。升级前更早、但仍在网卡 raw 保留期内的积压不会自动重放；Billing 模式可按节点重建 5 分钟事实，Lite 的既有累计行则继续按上一条兼容性假设展示。

### 请求错误

- JSON 请求 body 超过上限时返回 `413 body_too_large`，不再与格式错误 JSON 一样返回 `400 invalid_request`。

### Dash 更新归档

- Linux 更新器现为原生 `dash update` 子命令；`update_dash_linux.sh` 只保留为参数兼容包装。新的 Linux 归档必须包含版本一致的 `bin/dash`，以及为每个内置 node/runner 资产记录 SHA-256 的 v1 `release.env`；候选二进制必须报告 manifest 中的 Dash 版本和打包节点版本。缺少这套 manifest 契约的历史归档会被内置更新器拒绝。
- 归档只允许单一根目录下的普通文件和目录，并限制为 1 GiB 压缩大小、4 GiB 解压大小和 20000 个条目。迁移失败时不再把旧二进制恢复到可能已经前移的数据库上；Dash 会保持停止并保留恢复文件。
- `goose_db_version` 是唯一数据库 schema 版本。服务启动现在要求它与二进制内置迁移完全一致；`dash migrate` 只会推进较旧 schema，并拒绝较新 schema。schema 升级后启动旧二进制不受支持。

### Dash 手动安装

- `install_dash_linux.sh` 只支持在全新主机上执行一次首次安装，不是重装或更新命令；后续所有版本变更都使用打包的 `dash update` 执行器。原有 `update_dash_linux.sh` 命令通过兼容包装继续可用。
- 手动依赖模式在收集配置前，要求本机已安装 PostgreSQL 16+，以及与其 PostgreSQL 主版本匹配的 TimescaleDB；不要求本机存在 `redis-server` 二进制。
- 收集 Redis 配置后，安装器会使用包内 Dash 二进制校验实际配置的端点，包括连通性、`PING`、`INFO server` 和 Redis 6.2.0+ 支持下限；安装器自行部署 Redis 时仍以推荐的 8.2.3+ 为目标。支持仅使用远程 Redis。

### 节点安装器重定向

- Linux、macOS 和 Windows 节点安装器不再在携带 `X-Node-Secret` 时跟随任意重定向。最多允许五次同主机跳转；同协议跳转必须保持有效端口，允许 HTTP 升级到 HTTPS，并拒绝 HTTPS 降级和跨主机跳转。
