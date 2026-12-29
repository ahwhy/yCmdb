# 本地开发与联调

## 1. 准备数据库

仓库不再依赖外部 demo 库，本地可用 MySQL 5.7+/8.0 或 MariaDB 10.6+。这里以免安装 MariaDB 为例：

```bash
# 下载并解压 mariadb-10.11.x-winx64.zip 到任意目录(不要提交进仓库)
# 初始化数据目录
mysql_install_db.exe --datadir=<mariadb>/data --password=root123456

# 启动(默认 3306, 仅监听 127.0.0.1)
mysqld.exe --defaults-file=<your-my.ini> --console
```

建库并导入表结构：

```bash
mysql -h127.0.0.1 -uroot -proot123456 -e "CREATE DATABASE cmdb DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_general_ci;"
mysql -h127.0.0.1 -uroot -proot123456 cmdb < docs/schema/tables.sql
```

> 若之前已按旧版 `tables.sql` 建过表，需要重新导入或手动补齐缺失列并把时间字段改为 `bigint(13)`。
> `resource_meta` 审计字段可用以下 SQL 增量升级：
>
> ```sql
> ALTER TABLE resource_meta
>   ADD COLUMN update_at bigint(13) NOT NULL DEFAULT 0 COMMENT '更新时间' AFTER create_at,
>   ADD COLUMN create_by varchar(64) NOT NULL DEFAULT '' COMMENT '创建人' AFTER update_at,
>   ADD COLUMN update_by varchar(64) NOT NULL DEFAULT '' COMMENT '更新人' AFTER create_by;
> ```
>
> 本次新增的 `resource_disk`、`resource_domain`、`resource_eip`、`resource_oss`、`resource_slb` 描述表请直接执行 `docs/schema/tables.sql` 中对应的 `CREATE TABLE` 语句，或重新导入整份建表脚本。

## 2. 本地配置

```bash
cp etc/config.example.toml etc/cmdb-api.local.toml
```

按实际数据库账号修改 `[mysql]`，`[app].encrypt_key` 用于加密 `secret.api_secret`。

与本次可观测性/性能相关的配置项（均已在 `config.example.toml` 给出示例）：

```toml
[log]
# text 便于本地阅读；生产建议改为 json，访问日志会带 request_id/method/route/status/duration_ms/user 等字段
format = "text"

# 资源查询缓存: memory(进程内, 默认) 或 redis(多实例共享)
[resource]
cache_enabled = true
cache_backend = "memory"
cache_ttl_second = 10
cache_max_entries = 512

# cache_backend = "redis" 时生效
[resource.redis]
addr = "127.0.0.1:6379"
password = ""
db = 0
prefix = "ycmdb:resource:"
dial_timeout_second = 2
read_timeout_second = 1
write_timeout_second = 1
pool_size = 16

# 同步任务并发控制：超额时在 queue_timeout_second 内排队，超时返回 HTTP 429
[task]
max_concurrent = 4
max_concurrent_per_secret = 1
queue_timeout_second = 5
sync_timeout_second = 1800
```

## 3. 启动服务

```bash
go run main.go -f etc/cmdb-api.local.toml start
# 或
make run CONF=etc/cmdb-api.local.toml
```

启动成功后：

- HTTP: `http://127.0.0.1:8050/yCmdb/api/v1/...`
- gRPC: `127.0.0.1:18060`
- OpenAPI: `http://127.0.0.1:8050/apidocs.json`
- 健康检查: `GET http://127.0.0.1:8050/healthz`（探测 MySQL，失败返回 503）
- Prometheus 指标: `GET http://127.0.0.1:8050/metrics`（不经过 mcenter 鉴权，生产需在网关/防火墙层限制访问）
- gRPC 健康检查: `grpc.health.v1.Health/Check`（service 为空字符串）

### 3.0 可观测性

- **健康检查**：`GET`/`HEAD /healthz` 返回 `{"status":"ok","version":"...","uptime_seconds":...,"checks":{"mysql":"ok"}}`；MySQL 不可用时返回 `503` 且 `checks.mysql` 为 `unhealthy`（不暴露内部错误细节，详细错误写入日志）；其他方法返回 `405`。收到 `SIGINT`/`SIGTERM` 等信号时，HTTP 与 gRPC 会并行优雅关闭（gRPC 10 秒未完成则强制停止）。
- **HTTP 指标**（`/metrics`）：
  - `ycmdb_http_requests_total{method,route,code}`、`ycmdb_http_request_duration_seconds{method,route}`（`route` 为路由模版，避免路径参数造成标签基数膨胀；未匹配到任何路由的请求统一归类为 `route="unmatched"`，并通过外层状态记录器还原真实的 `404/405/415` 状态码）；
  - `ycmdb_resource_cache_hits_total` / `ycmdb_resource_cache_misses_total` / `ycmdb_resource_cache_entries`；
  - `ycmdb_task_created_total{resource_type}`、`ycmdb_task_rejected_total{resource_type,reason}`、`ycmdb_task_running`、`ycmdb_task_sync_duration_seconds{resource_type,status}`、`ycmdb_task_queue_wait_seconds`；
  - `ycmdb_db_open_connections` / `in_use` / `idle` / `max_open_connections` 等连接池指标。
- **访问日志**：每个进入 RESTful 路由的请求都会输出一条 `http request` 结构化日志（`request_id`、`method`、`route`、`path`、`status`、`duration_ms`、`client_ip`、`user`），并在响应头返回 `X-Request-Id`（请求已携带时原样透传）。`[log].format = "json"` 时直接输出 JSON。
- **任务日志**：同步任务开始/结束各输出一条结构化日志（`task_id`、`resource_type`、`secret_id`、`status`、`total_succeed`、`total_failed`、`duration_ms`），失败原因记录在 `task.message` / `task_record`。

说明：HTTP/gRPC 的认证与鉴权依赖 mcenter(`[mcenter]` 配置)。本地未部署 mcenter 时，服务可以正常启动、查询数据库，但受保护接口会返回 `401`。

### 3.1 RESTful 接口一览

所有业务接口统一挂载在 `/yCmdb/api/v1/{module}` 下（`{module}` 为小写应用名，由 `apps.LoadRESTfulApp` 按路由前缀自动拼接）：

| 模块 | 路由前缀 | 接口 | 说明 | 鉴权 |
|---|---|---|---|---|
| resource | `/yCmdb/api/v1/resource` | `GET /search` | 检索资源；支持 `keywords/domain/namespace/env/vendor/resource_type(或 type)/usage_mode/status/owner/tag/with_tags` 与分页参数 | Token |
| | | `GET /discovery/prometheus` | Prometheus 服务发现，自动附加 `prometheus.io/.*/enabled=true` 标签条件 | Token |
| host | `/yCmdb/api/v1/host` | `POST /hosts`、`GET /hosts`、`GET /hosts/{id}`、`PUT /hosts/{id}`、`PATCH /hosts/{id}`、`DELETE /hosts/{id}` | 主机管理；请求体为 `{"resource":{"meta":{...},"spec":{...},"cost":{...},"status":{...}},"describe":{...}}`（响应中 `resource` 为扁平序列化）；`PUT` 全量替换可编辑字段、`PATCH` 仅更新请求体出现的字段、`DELETE` 为软删除 | Token + RBAC |
| secret | `/yCmdb/api/v1/secret` | `POST /secrets`、`GET /secrets`、`GET /secrets/{id}`、`DELETE /secrets/{id}` | 凭证管理；响应的 `api_secret` 一律脱敏为 `******` | Token + RBAC |
| | | `GET /credential_types` | 凭证类型枚举（下拉框字典） | Token |
| task | `/yCmdb/api/v1/task` | `POST /tasks`、`GET /tasks`、`GET /tasks/{id}`、`GET /tasks/{id}/records` | 资源同步任务（创建后异步执行，用 records 查看逐条结果）；并发已满且排队超时返回 `429`；请求可传 `timeout`(秒) 覆盖默认超时；`GET /tasks` 支持 `page_size/page_number/keywords/resource_type` | Token + RBAC |
| rds | `/yCmdb/api/v1/rds` | `POST /rds`、`GET /rds` | RDS 实例保存（`resource` + `describe`）与查询；`GET /rds` 支持 `page_size/page_number/keywords/vendor` | Token + RBAC |
| disk | `/yCmdb/api/v1/disk` | `POST /disks`、`GET /disks`、`GET /disks/{id}`、`DELETE /disks/{id}` | 云盘管理（`resource` + `describe`）；列表支持 `page_size/page_number/keywords/vendor`；删除为资源软删除并删除 `resource_disk` 记录 | Token + RBAC |
| domain | `/yCmdb/api/v1/domain` | `POST /domains`、`GET /domains`、`GET /domains/{id}`、`DELETE /domains/{id}` | 域名管理（`resource` + `describe` + `records`）；解析记录以 JSON 存储于 `resource_domain.records` | Token + RBAC |
| eip | `/yCmdb/api/v1/eip` | `POST /eips`、`GET /eips`、`GET /eips/{id}`、`DELETE /eips/{id}` | 弹性公网 IP 管理（`resource` + `describe`） | Token + RBAC |
| oss | `/yCmdb/api/v1/oss` | `POST /oss`、`GET /oss`、`GET /oss/{id}`、`DELETE /oss/{id}` | 对象存储 Bucket 管理（`resource` + `describe`，`describe` 含 `acl/storage_class/endpoint/versioning_enabled/extra`） | Token + RBAC |
| slb | `/yCmdb/api/v1/slb` | `POST /slbs`、`GET /slbs`、`GET /slbs/{id}`、`DELETE /slbs/{id}` | 负载均衡管理（`resource` + `describe`） | Token + RBAC |
| bill | `/yCmdb/api/v1/bill` | `GET /bills`、`POST /bills/confirm`、`DELETE /bills?task_id=` | 账单查询 / 确认聚合 / 按任务删除 | Token + RBAC |

账单查询参数：`month=YYYY-MM`、`vendor`（`ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON`，大小写不敏感；`ALIYUN` 通过 proto3 `optional` 字段可正常过滤）、`domain`、`namespace`、`env`、`account_id`、`region_code`、`product_code`、`instance_id`、`tags=key=value[,key=value]`、`page_size`、`page_number`。
主机查询参数：`page_size`、`page_number`、`keywords`、`vendor`（非法值返回 `400`）。
RDS/云盘/域名/EIP/OSS/SLB 查询参数：`page_size`、`page_number`、`keywords`、`vendor`（非法值返回 `400`）。
资源检索 `with_tags`：默认 `false`，响应中裁剪资源标签（`spec.tags` 为空）；传 `with_tags=true` 时返回完整标签。标签过滤条件（`tag=...`）始终生效，不受 `with_tags` 影响。各业务模块（host/rds/disk/domain/eip/oss/slb）的列表接口内部固定返回标签。
任务查询参数：`page_size`、`page_number`、`keywords`、`resource_type`（如 `HOST`/`RDS`/`BILL`，非法值返回 `400`；`HOST=0` 借助 proto3 `optional` 可正常过滤；与 `keywords` 为 AND 组合过滤）。
Prometheus 服务发现标签：资源标签 key 为 `prometheus.io/<name>/enabled`（值 `true` 开启采集），可选 `prometheus.io/<name>/port`、`prometheus.io/<name>/path`；未配置端口时 HOST 默认 `9100`、RDS 默认 `6221`。检索接口用 `.*` 通配 `<name>`（转换为 SQL `LIKE %`）。
`POST /bills/confirm` 请求体为 `{"task_id":"..."}`；`SyncBill` 仅由 task 模块内部通过 gRPC 调用，不暴露 HTTP 接口。
写接口（`POST`/`PUT`/`PATCH`）的请求必须带 `Content-Type: application/json`，否则 go-restful 无法按 `Consumes` 匹配路由，会返回 `415`。
所有列表接口的分页参数统一规则：`page_size` 默认 `20`、最大 `200`（超过按 `200` 处理），`page_number` 从 `1` 开始；偏移量有上限保护，避免超大分页参数拖垮数据库或在 32 位构建上发生整型溢出。

### 3.2 鉴权说明（mcenter）

- `protocol/http.go` 通过容器过滤器安装 `middleware.RestfulServerInterceptor()`，鉴权与否由各路由的 go-restful Metadata 决定：
  - `label.Auth=Enable`：校验 `Authorization: Bearer <access_token>`（调用 mcenter `ValidateToken`）；
  - `label.Permission=Enable`：在 Token 合法的基础上，再按 endpoint 路径做 RBAC 权限校验（mcenter 超级管理员跳过）；
  - `label.Resource`、`label.Action`：用于 endpoint 注册与权限条目的资源/动作标识。
- 服务启动时会把路由表注册到 mcenter（`RegistryEndpoint`）；未部署 mcenter 时仅打印 warn 日志，不影响进程启动。
- 本地调试示例（受保护接口需要先在 mcenter 登录拿到 token）：

```bash
TOKEN='<mcenter access token>'
# 账单查询
curl -H "Authorization: Bearer $TOKEN" \
  'http://127.0.0.1:8050/yCmdb/api/v1/bill/bills?month=2026-12&vendor=TENCENT&page_size=20&page_number=1'
# 确认账单
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"task_id":"<task_id>"}' \
  'http://127.0.0.1:8050/yCmdb/api/v1/bill/bills/confirm'
# 核对全部路由与参数定义
curl http://127.0.0.1:8050/apidocs.json
```

### 3.3 数据层：缓存、审计与软删除

- **查询缓存**（`apps/resource/store/cache.go`、`cache_redis.go`）：`Search`/`LoadResources` 结果按请求/ID 缓存（TTL 见 `[resource].cache_ttl_second`）。任何 `SaveResource`/`DeleteResources` 都会使缓存整体失效；缓存 key 显式携带版本号（`search:v<version>:<hash>` / `load:v<version>:<hex>`），避免并发写入时把过期结果回填进新版本缓存。缓存命中/未命中/条目数暴露在 `/metrics`。
  - `cache_backend = "memory"`（默认）：进程内缓存，最大条目数 `cache_max_entries`，写入时本实例立即失效；多实例部署时其他实例最多在 TTL 内不可见，因此默认 TTL 为 10s。
  - `cache_backend = "redis"`：多实例共享缓存（go-redis），key 带 `[resource.redis].prefix` 与 TTL；失效通过 `INCR <prefix>version` 提升全局版本号，所有实例立即生效（旧 key 靠 TTL 自然过期）。启动时 Redis 不可达会打印告警并降级为关闭缓存（服务仍可启动）；运行期读写失败按未命中/忽略处理，日志限频。
- **审计字段**（`resource_meta`）：`create_at`/`create_by` 仅首次插入写入，之后更新保持不变；`update_at`/`update_by` 每次保存更新；`detete_at`/`detete_by` 记录软删除时间与操作人。操作人来源：REST 接口取 mcenter token 的 `username`，同步任务记为 `task:<task_id>`，其余默认 `system`。`resource.Meta` proto 已包含 `update_at/create_by/update_by`，接口响应会返回这三个字段。
- **软删除**：`DeleteResources` 只更新 `resource_meta.detete_at/detete_by`，`resource_spec/cost/status/tag` 保留用于审计与恢复；`Search`/`LoadResources` 自动过滤 `detete_at != 0` 的记录。对同一 `id` 再次 `SaveResource` 会自动恢复（清空删除标记）。
- **统一资源模型**：host/rds/disk/domain/eip/oss/slb 等模块直接使用 `resource.Resource`（Meta/Spec/Cost/Status），旧的 `resource.Base/Information` 与 `legacy.go` 桥接已移除；枚举统一使用新版 `resource.VENDOR_*` / `resource.TYPE_*` / `resource.PAY_MODE_*`，HTTP/JSON 输入同时兼容枚举名（如 `TENCENT`、`HOST`）与数值字符串。
- **标签裁剪**：`Search` 在 `with_tags=false`（默认）时会裁掉返回资源的 `spec.tags`，缓存 key 包含完整 `SearchRequest`（含 `with_tags`），因此带标签与不带标签的查询缓存互不干扰；Prometheus 服务发现会强制 `with_tags=true`。

## 4. 测试

单元测试：

```bash
go test -short ./...
```

实库集成测试（默认跳过，通过 `CMDB_IT_DSN` 开启）：

```bash
export CMDB_IT_DSN='root:root123456@tcp(127.0.0.1:3306)/cmdb?charset=utf8mb4&parseTime=True&loc=Local'
go test -count=1 -run IT ./apps/...
# 或
make test-it CMDB_IT_DSN="$CMDB_IT_DSN"
```

覆盖范围：资源五表(meta/spec/cost/status/tag)存取与检索、`with_tags` 标签裁剪、Prometheus 通配标签检索、资源缓存失效/审计字段/软删除与恢复、多实例共享缓存失效（`cache_shared_test.go`）与 Redis 后端校验（`cache_redis_test.go`，无需真实 Redis）、host/rds 生命周期（`PUT`/`PATCH`/软删除、关键字+厂商过滤）、disk/domain/eip/oss/slb 生命周期（保存/查询/详情/删除、描述表字段与关键字+厂商过滤，含 domain 解析记录 JSON 持久化）、secret 加密落库与脱敏查询、task 与 task_record（含并发限流器单测、`resource_type` 参数解析、与 `keywords` 组合过滤）、账单同步/确认/查询/删除（含 `vendor=ALIYUN` 过滤），资源检索/主机/RDS/新资源模块的 REST 接口与 Prometheus 发现（`apps/resource/api/resource_test.go`、`apps/resource/discovery_test.go`、各模块 `api/*_test.go`），以及 `/healthz`、`/metrics`、访问日志指标的单元测试。

## 5. 已知问题(后续处理)

- 认证依赖 mcenter；本地没有 mcenter 时只能通过单测/集成测试验证核心逻辑。
- `[mcenter]` 未配置时服务启动会打印 registry 失败日志，但不影响本地进程运行。
- host/secret/task/rds/disk/domain/eip/oss/slb/bill 接口开启了 RBAC（`Permission`）：非超级管理员需要在 mcenter 中为其角色授予对应 endpoint 权限，否则返回 403；`resource/search`、`resource/discovery/prometheus`、`secret/credential_types` 仅校验 Token。
- `GET /resource/discovery/prometheus` 现在也要求携带 Token（原实现未开启认证），Prometheus 抓取需配置 `authorization.credentials`。
- `/metrics` 与 `/healthz` 不经过 mcenter 鉴权，生产环境需通过反向代理/防火墙限制 `/metrics` 仅监控系统可访问。
- `/healthz` 每次探测会执行一次 DB ping；数据库故障期间配合探针重试可能每次等待最长 5s(首次建连) / 2s(ping 超时)，需合理设置探针超时时间。
- 软删除数据默认不物理清理，长期运行需要定期归档/清理已删除的 `resource_meta` 及其子表数据（后续可加清理任务）。
- Redis 共享缓存失效通过版本号 key 实现，被淘汰的旧 key 不会立即删除，依赖 TTL 自然过期；`cache_ttl_second` 不宜设置过大。
- host/rds/disk/domain/eip/oss/slb 的 HTTP 请求体中 `resource` 需按 `meta/spec/cost/status` 结构化传入（响应为扁平序列化），两者形态不对称，客户端对接时注意区分。
- disk/domain/eip/oss/slb 已完成模块接口、描述表与存储，但云厂商 SDK 同步适配暂未接入（`CreateTask` 仍只接受 `HOST`/`RDS`/`BILL`），目前需通过 REST/gRPC 直接写入资源。
- `make gen` 依赖本地 `protoc` 与 Go 插件；无 protoc 环境可使用仓库外自建的 protocompile 生成工具（见上文相关说明）。
- `apps/domain` 的 proto 文件为 `domain_resource.proto`（避免与 mcenter 的 `apps/domain/pb/domain.proto` 全局冲突），后续新增 proto 时注意文件路径不要与依赖模块重名。
