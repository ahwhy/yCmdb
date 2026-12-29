# yCmdb

yCmdb 是一个多云资产配置管理平台（CMDB）。它通过统一资源模型纳管不同云厂商的云主机、数据库、云盘、域名、弹性公网 IP、对象存储、负载均衡等资源，支持凭证加密存储、异步同步任务、账单聚合查询、资源检索与 Prometheus 服务发现，对外同时提供 RESTful API、gRPC 与 OpenAPI 文档，接入 mcenter 完成登录认证与 RBAC 鉴权。

## 支持的厂商与资源

| 厂商 | 枚举值 | 已接入 SDK | 同步资源 |
|---|---|---|---|
| 阿里云 | `ALIYUN` | `provider/aliyun` | ECS（主机）、RDS |
| 腾讯云 | `TENCENT` | `provider/txyun` | CVM（主机）、CDB（RDS）、账单 |
| 华为云 | `HUAWEI` | `provider/huawei` | ECS（主机）、RDS、账单 |
| VMware | `VSPHERE` | `provider/vsphere` | 虚拟机（主机） |
| Amazon | `AMAZON` | — | 预留枚举 |

资源类型枚举（`apps/resource`）：`HOST`、`RDS`、`REDIS`、`BUCKET`、`DISK`、`LB`、`DOMAIN`、`EIP`、`MONGODB`、`BILL` 等；目前完成独立模块实现的有 `HOST`（主机）、`RDS`（数据库）、`DISK`（云盘）、`DOMAIN`（域名）、`EIP`（弹性公网 IP）、`BUCKET`（OSS 对象存储）、`LB`（SLB 负载均衡）与 `BILL`（账单）。其中 `HOST`、`RDS`、`BILL` 已接入云厂商 SDK 自动同步，`DISK`、`DOMAIN`、`EIP`、`OSS`、`SLB` 已提供完整的保存/查询/详情/删除接口与独立描述表（云厂商同步适配待后续接入，也可通过 REST/gRPC 直接写入）。

## 功能特性

- **统一资源模型**：`resource.Resource` 由 `Meta`（元数据/审计/同步信息）、`Spec`（厂商/类型/规格/标签）、`Cost`（付费方式与费用）、`Status`（状态与地址）组成；主机、RDS、云盘、域名、EIP、OSS、SLB 等模块共享同一套模型与存储（`resource_meta/spec/cost/status/tag` 五表），并各自维护描述信息表（`resource_host`、`resource_rds`、`resource_disk`、`resource_domain`、`resource_eip`、`resource_oss`、`resource_slb`）。
- **资源检索与标签裁剪**：支持按域/空间/环境/厂商/资源类型/使用方式/状态/标签/关键字检索；`with_tags` 默认为 `false`（响应中裁剪资源标签），传 `with_tags=true` 返回完整标签；标签过滤不受 `with_tags` 影响。
- **凭证管理**：`api_secret` 使用 `[app].encrypt_key` 加密落库，查询接口一律脱敏为 `******`；提供 `/credential_types` 枚举字典。
- **异步同步任务**：按凭证 + 区域 + 资源类型创建同步任务，后台异步拉取云上资源并写入统一资源表；内置全局与单凭证并发限制、排队超时（超额返回 `429`）、任务超时控制，逐条同步结果写入 `task_record` 可通过接口查看。
- **账单管理**：账单原始数据同步、按资源聚合、账单确认（回填资源域信息）、按月查询与按任务删除；`vendor`、`tags` 等多条件过滤。
- **查询缓存**：`Search` / `LoadResources` 结果支持结果缓存，写入时失效；支持进程内 `memory` 后端与多实例共享的 `redis` 后端（通过版本号 key 实现跨实例失效），Redis 不可达时自动降级为关闭缓存。
- **审计与软删除**：`create_at/create_by` 首次写入后保持不变，`update_at/update_by` 每次保存更新，删除仅写 `detete_at/detete_by`，再次保存同 ID 资源可自动恢复；审计字段已进入 proto 并随接口返回。
- **可观测性**：`/healthz` 健康检查、`/metrics` Prometheus 指标（HTTP、资源缓存、任务、数据库连接池）、结构化访问日志与 `X-Request-Id`、任务执行日志。
- **鉴权与权限**：基于 mcenter 的 Token 校验与 RBAC 校验，服务启动时自动注册路由 endpoint。
- **双协议接入**：同一份业务实现同时暴露 RESTful 与 gRPC，`/apidocs.json` 输出 OpenAPI 定义；提供 Go 客户端 SDK。

## 目录结构

```
main.go / cmd/         进程入口与启动流程（HTTP/gRPC 并行启动、优雅关闭、缓存初始化）
apps/                  业务模块
  resource/            统一资源模型、检索接口、存储层（store/：MySQL 读写、软删除、缓存）
  host/                主机管理（RESTful + gRPC + impl 同步/更新逻辑）
  rds/                 RDS 管理（保存/查询）
  disk/                云盘管理（保存/查询/详情/删除）
  domain/              域名管理（含解析记录）
  eip/                 弹性公网 IP 管理
  oss/                 对象存储 Bucket 管理
  slb/                 负载均衡管理
  secret/              云凭证管理（加密、脱敏）
  task/                资源同步任务与同步执行器（host/rds/bill）
  bill/                账单同步、聚合、确认与查询
client/                客户端 SDK（rpc/ 与 rest/）
provider/              各云厂商 API 适配（ecs/cvm/vm/rds/cdb/bss/billing/region/connectivity）
protocol/              HTTP（go-restful + OpenAPI）与 gRPC 服务框架、拦截器
conf/                  配置定义与加载（TOML / 环境变量）
docs/                  开发文档、变更说明（docs/changelog.md）、建表 SQL（docs/schema/tables.sql）
etc/                   配置模板（config.example.toml）与本地配置
metrics/               Prometheus 指标定义
utils/                 分页、Hash、字符串等工具
```

## 快速开始

### 1. 环境要求

- Go 1.20+
- MySQL 5.7+/8.0 或 MariaDB 10.6+
- 可选：mcenter（认证鉴权服务；未部署时服务仍可启动，受保护接口返回 `401`）
- 可选：Redis（`cache_backend = "redis"` 时用于多实例共享资源缓存）

### 2. 初始化数据库

```bash
mysql -h127.0.0.1 -uroot -p -e "CREATE DATABASE cmdb DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_general_ci;"
mysql -h127.0.0.1 -uroot -p cmdb < docs/schema/tables.sql
```

更多本地数据库（含免安装 MariaDB）说明见 [docs/dev.md](docs/dev.md)。

### 3. 准备配置

```bash
cp etc/config.example.toml etc/cmdb-api.local.toml
```

按实际环境修改 `[mysql]` 账号密码；`[app].encrypt_key` 用于加密云凭证，生产环境务必替换为强随机值；`[mcenter]` 填写 mcenter 地址与客户端凭证。完整配置项见下文“配置说明”。

### 4. 启动服务

```bash
# 直接运行
go run main.go start -f etc/cmdb-api.local.toml
# 或
make run CONF=etc/cmdb-api.local.toml
# 编译
make build   # 产物 dist/cmdb-api
```

启动后默认地址：

- RESTful API：`http://127.0.0.1:8050/yCmdb/api/v1/...`
- gRPC：`127.0.0.1:18060`
- OpenAPI：`http://127.0.0.1:8050/apidocs.json`
- 健康检查：`GET /healthz`（探测 MySQL，失败返回 `503`，返回 `version` 与 `uptime_seconds`）
- Prometheus 指标：`GET /metrics`（不经过 mcenter 鉴权）
- gRPC 健康检查：`grpc.health.v1.Health/Check`（service 为空字符串）

## 配置说明

配置文件为 TOML（也可通过 `CONF_TYPE=env` 使用环境变量，字段带 `env` 标签）。

| 配置段 | 关键字段 | 说明 |
|---|---|---|
| `[app]` | `name`、`http_host/http_port`、`grpc_host/grpc_port`、`encrypt_key` | 服务名、HTTP/gRPC 监听地址、凭证加密密钥 |
| `[mysql]` | `host/port/username/password/database`、`max_open_conn`、`max_idle_conn`、`max_life_time`、`max_idle_time` | 数据库连接与连接池 |
| `[mcenter]` | `address`、`client_id`、`client_secret`、`timeout_second` | mcenter 客户端，用于 Token 校验、RBAC 与 endpoint 注册 |
| `[log]` | `level`、`dir`、`format`(`text`/`json`)、`to`(`stdout`/`file`) | 日志输出，生产建议 `json` |
| `[resource]` | `cache_enabled`、`cache_backend`(`memory`/`redis`)、`cache_ttl_second`、`cache_max_entries` | 资源查询缓存 |
| `[resource.redis]` | `addr`、`password`、`db`、`prefix`、`dial_timeout_second`、`read_timeout_second`、`write_timeout_second`、`pool_size` | Redis 共享缓存配置，仅 `cache_backend = "redis"` 时生效 |
| `[task]` | `max_concurrent`、`max_concurrent_per_secret`、`queue_timeout_second`、`sync_timeout_second` | 同步任务并发限制、排队等待时间与默认超时 |

示例：

```toml
[resource]
cache_enabled = true
cache_backend = "redis"       # 单实例可用 memory；多实例建议 redis 以共享失效
cache_ttl_second = 10
cache_max_entries = 512

[resource.redis]
addr = "127.0.0.1:6379"
password = ""
db = 0
prefix = "ycmdb:resource:"
pool_size = 16
```

## 接口使用

所有业务接口统一挂载在 `/yCmdb/api/v1/{module}` 下；除 `/healthz`、`/metrics` 外均需携带 `Authorization: Bearer <mcenter access token>`。写接口（`POST`/`PUT`/`PATCH`）必须带 `Content-Type: application/json`，否则返回 `415`。列表分页统一 `page_size`（默认 20、最大 200）与 `page_number`（从 1 开始）。

### 接口一览

| 模块 | 前缀 | 接口 |
|---|---|---|
| resource | `/yCmdb/api/v1/resource` | `GET /search` 检索资源；`GET /discovery/prometheus` Prometheus 服务发现 |
| host | `/yCmdb/api/v1/host` | `POST /hosts`、`GET /hosts`、`GET /hosts/{id}`、`PUT /hosts/{id}`、`PATCH /hosts/{id}`、`DELETE /hosts/{id}` |
| secret | `/yCmdb/api/v1/secret` | `POST /secrets`、`GET /secrets`、`GET /secrets/{id}`、`DELETE /secrets/{id}`、`GET /credential_types` |
| task | `/yCmdb/api/v1/task` | `POST /tasks`、`GET /tasks`、`GET /tasks/{id}`、`GET /tasks/{id}/records` |
| rds | `/yCmdb/api/v1/rds` | `POST /rds`、`GET /rds` |
| disk | `/yCmdb/api/v1/disk` | `POST /disks`、`GET /disks`、`GET /disks/{id}`、`DELETE /disks/{id}` |
| domain | `/yCmdb/api/v1/domain` | `POST /domains`、`GET /domains`、`GET /domains/{id}`、`DELETE /domains/{id}` |
| eip | `/yCmdb/api/v1/eip` | `POST /eips`、`GET /eips`、`GET /eips/{id}`、`DELETE /eips/{id}` |
| oss | `/yCmdb/api/v1/oss` | `POST /oss`、`GET /oss`、`GET /oss/{id}`、`DELETE /oss/{id}` |
| slb | `/yCmdb/api/v1/slb` | `POST /slbs`、`GET /slbs`、`GET /slbs/{id}`、`DELETE /slbs/{id}` |
| bill | `/yCmdb/api/v1/bill` | `GET /bills`、`POST /bills/confirm`、`DELETE /bills?task_id=` |

查询参数说明：

- 资源检索 `/resource/search`：`keywords`、`domain`、`namespace`、`env`、`vendor`、`resource_type`（兼容 `type`）、`usage_mode`、`status`、`owner`、`tag`（支持 `=`/`!=`/`=~`/`!~` 与 `.*` 通配，多个条件用 `&` 连接）、`with_tags`（默认 `false` 不返回标签，传 `true` 返回）、`page_size`、`page_number`。
- host/rds/disk/domain/eip/oss/slb 列表接口均支持 `keywords`（匹配资源名称/ID/公网私网 IP）、`vendor`、`page_size`、`page_number`；非法 `vendor` 返回 `400`。
- Prometheus 服务发现：为资源打上 `prometheus.io/<name>/enabled=true` 标签（可选 `prometheus.io/<name>/port`、`prometheus.io/<name>/path`，默认 HOST 端口 9100、RDS 端口 6221），`GET /resource/discovery/prometheus` 返回 Prometheus `file_sd_configs` 目标格式 `[{"targets":["ip:port"],"labels":{...}}]`。

权限说明：`host`、`secret`（除 `credential_types`）、`task`、`rds`、`disk`、`domain`、`eip`、`oss`、`slb`、`bill` 接口同时开启 Token 校验与 RBAC 校验；`resource/search`、`resource/discovery/prometheus`、`secret/credential_types` 仅校验 Token。非超级管理员需在 mcenter 中为角色授予对应 endpoint 权限。完整路由与参数定义可通过 `GET /apidocs.json` 获取。

### 典型调用示例

```bash
TOKEN='<mcenter access token>'
BASE='http://127.0.0.1:8050/yCmdb/api/v1'

# 1. 创建云凭证（api_secret 加密落库，查询时脱敏为 ******）
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "description": "腾讯云生产账号",
    "vendor": "TENCENT",
    "allow_regions": ["ap-guangzhou"],
    "crendential_type": "API_KEY",
    "api_key": "AKIDxxx",
    "api_secret": "secret-xxx"
  }' "$BASE/secret/secrets"

# 2. 创建同步任务（异步执行；请求可带 timeout 覆盖默认超时）
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"secret_id":"<secret_id>","region":"ap-guangzhou","resource_type":"HOST","timeout":600}' \
  "$BASE/task/tasks"

# 3. 查看任务与逐条同步记录
curl -H "Authorization: Bearer $TOKEN" "$BASE/task/tasks?page_size=20&page_number=1&resource_type=HOST"
curl -H "Authorization: Bearer $TOKEN" "$BASE/task/tasks/<task_id>/records"

# 4. 检索资源（支持 vendor/resource_type/tag/keywords 等过滤；with_tags=true 才返回标签）
curl -H "Authorization: Bearer $TOKEN" \
  "$BASE/resource/search?page_size=20&page_number=1&vendor=TENCENT&resource_type=HOST&keywords=web&with_tags=true"

# 4.1 Prometheus 服务发现（资源需带 prometheus.io/<name>/enabled=true 标签）
curl -H "Authorization: Bearer $TOKEN" "$BASE/resource/discovery/prometheus"

# 5. 保存 / 查询 / 更新主机
#    请求体中 resource 按 meta/spec/cost/status 结构化传入；响应中 resource 字段为扁平序列化
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "resource": {
      "meta": {"id": "ins-xxx", "domain": "default", "namespace": "default"},
      "spec": {"vendor": "TENCENT", "resource_type": "HOST", "region": "ap-guangzhou", "name": "web-01"}
    },
    "describe": {"cpu": 4, "memory": 8, "os_type": "Linux", "os_name": "CentOS 7.9"}
  }' "$BASE/host/hosts"

curl -H "Authorization: Bearer $TOKEN" "$BASE/host/hosts?page_size=20&page_number=1"
curl -H "Authorization: Bearer $TOKEN" "$BASE/host/hosts/<host_id>"
# PUT 全量替换可编辑字段；PATCH 仅更新请求体中出现的字段
curl -X PATCH -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"spec":{"name":"web-01-renamed"},"describe":{"cpu":8}}' \
  "$BASE/host/hosts/<host_id>"

# 5.1 保存 / 查询 / 删除云盘、域名、EIP、OSS、SLB（请求体均为 resource + 类型专属 describe）
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "resource": {
      "meta": {"id": "d-xxx"},
      "spec": {"vendor": "TENCENT", "resource_type": "DISK", "region": "ap-guangzhou", "name": "data-disk-1"}
    },
    "describe": {"type": "data", "instance_id": "ins-xxx", "size": 100, "device": "/dev/vdb", "portable": true}
  }' "$BASE/disk/disks"

curl -H "Authorization: Bearer $TOKEN" "$BASE/disk/disks?keywords=data-disk&vendor=TENCENT"
curl -H "Authorization: Bearer $TOKEN" "$BASE/disk/disks/d-xxx"
curl -X DELETE -H "Authorization: Bearer $TOKEN" "$BASE/disk/disks/d-xxx"

# 域名：describe 之外还可带 records(解析记录)
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{
    "resource": {"meta":{"id":"dm-xxx"},"spec":{"name":"example.com","vendor":"ALIYUN"}},
    "describe": {"grade":"normal","ttl":600},
    "records": {"total":1,"items":[{"id":"r-1","name":"www","type":"A","value":"1.2.3.4","ttl":600,"enabled":true}]}
  }' "$BASE/domain/domains"

# 其余模块路径: eip -> /eips, oss -> /oss, slb -> /slbs，用法一致
curl -H "Authorization: Bearer $TOKEN" "$BASE/eip/eips?page_size=20&page_number=1"
curl -H "Authorization: Bearer $TOKEN" "$BASE/oss/oss?page_size=20&page_number=1"
curl -H "Authorization: Bearer $TOKEN" "$BASE/slb/slbs?page_size=20&page_number=1"

# 6. 账单查询与确认
curl -H "Authorization: Bearer $TOKEN" \
  "$BASE/bill/bills?month=2026-12&vendor=ALIYUN&page_size=20&page_number=1&tags=env=prod"
curl -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"task_id":"<task_id>"}' "$BASE/bill/bills/confirm"

# 7. 健康检查与指标
curl http://127.0.0.1:8050/healthz
curl http://127.0.0.1:8050/metrics
```

账单查询参数：`month=YYYY-MM`、`vendor`（`ALIYUN/TENCENT/HUAWEI/VSPHERE/AMAZON`，大小写不敏感，`ALIYUN` 也可正常过滤）、`domain`、`namespace`、`env`、`account_id`、`region_code`、`product_code`、`instance_id`、`tags=key=value[,key=value]`、`page_size`、`page_number`。

任务查询参数：`page_size`、`page_number`、`keywords`（匹配任务 ID/失败信息/凭证描述）、`resource_type`（如 `HOST`/`RDS`/`BILL`，非法值返回 `400`；与 `keywords` 为 AND 组合过滤）。

RDS 管理：`POST /rds` 保存（存在则更新）实例，请求体包含 `resource`、`describe`；`GET /rds` 分页查询，支持 `keywords`、`vendor` 过滤。

资源模块（disk/domain/eip/oss/slb）通用约定：

- `POST /<path>` 保存（存在则更新）资源，请求体为 `{"resource":{...},"describe":{...}}`（domain 额外支持 `records`），响应中 `resource` 为扁平序列化；`GET /<path>` 分页查询；`GET /<path>/{id}` 查询详情；`DELETE /<path>/{id}` 删除资源（资源软删除并删除描述记录）。
- 各模块路径：disk `/disks`、domain `/domains`、eip `/eips`、oss `/oss`、slb `/slbs`，路由前缀分别为 `/yCmdb/api/v1/disk`、`/domain`、`/eip`、`/oss`、`/slb`；均开启 Token + RBAC 校验。
- 描述信息存储表：`resource_disk`、`resource_domain`、`resource_eip`、`resource_oss`、`resource_slb`；云盘容量（`size`）、EIP 带宽（`band_width`）、域名等通用规格会同步写入 `resource_spec`，便于统一检索。

## 客户端 SDK

### gRPC

```go
package main

import (
	"context"
	"fmt"

	ycmdb "github.com/ahwhy/yCmdb/client/rpc"
	"github.com/ahwhy/yCmdb/apps/resource"
	mcenter "github.com/infraboard/mcenter/client/rpc"
)

func main() {
	// mcenter 客户端凭证用于 gRPC 调用鉴权
	conf := mcenter.NewDefaultConfig()
	conf.Address = "127.0.0.1:18010"
	conf.WithCredentials("client_id", "client_secret")

	cs, err := ycmdb.NewClientSet(conf)
	if err != nil {
		panic(err)
	}
	// 服务调用：cs.Resource() / cs.Host() / cs.Secret() / cs.Bill() / cs.Health()
	rs, err := cs.Resource().Search(context.Background(), resource.NewSearchRequest())
	if err != nil {
		panic(err)
	}
	fmt.Println(rs)
}
```

### REST

```go
package main

import (
	"context"
	"fmt"

	ycmdb "github.com/ahwhy/yCmdb/client/rest"
	"github.com/ahwhy/yCmdb/apps/resource"
)

func main() {
	conf := ycmdb.NewDefaultConfig()
	conf.Address = "http://127.0.0.1:8050"
	conf.Token = "<mcenter access token>"

	c := ycmdb.NewClient(conf)
	rs, err := c.Resource().Search(context.Background(), resource.NewSearchRequest())
	if err != nil {
		panic(err)
	}
	fmt.Println(rs)
}
```

## 缓存、审计与软删除

- **查询缓存**：`Search` / `LoadResources` 结果按请求/ID 缓存，任何 `SaveResource` / `DeleteResources` 都会失效缓存，缓存 key 内嵌版本号避免并发写入把过期结果回填进新版本。
  - `cache_backend = "memory"`：进程内缓存，单实例立即失效；多实例部署时其他实例最多在 TTL 内不可见。
  - `cache_backend = "redis"`：多实例共享缓存，失效通过 `INCR <prefix>version` 提升全局版本号，所有实例立即生效；Redis 连接失败时打印告警并降级为关闭缓存（服务仍可正常启动）；缓存读写失败按未命中处理，不影响主流程。
  - 缓存命中/未命中/条目数暴露在 `/metrics`（`ycmdb_resource_cache_*`）。
- **审计字段**（`resource_meta`）：`create_at/create_by` 首次插入写入、之后保持不变；`update_at/update_by` 每次保存更新；`detete_at/detete_by` 记录软删除。操作人来源：REST 接口取 mcenter token 的 `username`，同步任务记为 `task:<task_id>`，其他默认 `system`。`Resource.Meta` 的 `update_at/create_by/update_by` 已定义在 proto 中并随接口返回。
- **软删除**：删除仅更新 `detete_at/detete_by`，`resource_spec/cost/status/tag` 保留用于审计与恢复；检索自动过滤已删除记录；对同一 `id` 再次保存会自动恢复。

## 可观测性

- **健康检查**：`GET/HEAD /healthz` 探测 MySQL；其他方法返回 `405`；收到信号时 HTTP 与 gRPC 并行优雅关闭。
- **HTTP 指标**：`ycmdb_http_requests_total{method,route,code}`、`ycmdb_http_request_duration_seconds{method,route}`（`route` 为路由模板，未匹配路由归类为 `unmatched`）。
- **业务指标**：资源缓存命中/未命中/条目数；任务创建、拒绝原因、运行中数量、同步耗时、排队等待时间；数据库连接池状态。
- **访问日志**：每个 RESTful 请求输出一条结构化 `http request` 日志（`request_id`、`method`、`route`、`path`、`status`、`duration_ms`、`client_ip`、`user`），响应头返回 `X-Request-Id`。
- **任务日志**：任务开始/结束输出结构化日志（`task_id`、`resource_type`、`secret_id`、`status`、`total_succeed`、`total_failed`、`duration_ms`）。

## 开发与测试

```bash
# 格式化与静态检查
gofmt -l apps client cmd conf protocol provider utils
go build ./...
go vet ./apps/... ./client/... ./cmd/... ./conf/... ./protocol/... ./utils/... ./metrics/...

# 单元测试
go test -short ./...
# 或
make test

# 实库集成测试（需要本地 MySQL/MariaDB 并导入 docs/schema/tables.sql）
export CMDB_IT_DSN='root:root123456@tcp(127.0.0.1:3306)/cmdb?charset=utf8mb4&parseTime=True&loc=Local'
go test -count=1 -run IT ./apps/...
# 或
make test-it CMDB_IT_DSN="$CMDB_IT_DSN"
```

单元测试覆盖各模块请求解析、业务逻辑与 REST 接口（含鉴权元数据、请求体编解码、错误码、Prometheus 服务发现与通配标签、disk/domain/eip/oss/slb 的模型转换与接口）；集成测试覆盖资源五表存取与检索、`with_tags` 标签裁剪、缓存失效/共享失效、审计字段、软删除与恢复、host/rds/disk/domain/eip/oss/slb 生命周期与关键字+厂商过滤、secret 加密脱敏、task 与记录（含组合过滤）、账单同步/确认/查询/删除。注意 `provider/*` 与 `client/rpc` 下的部分测试依赖真实云账号或运行中的 mcenter，默认环境会跳过或 panic。

Proto 代码生成：`make gen` 需要本地安装 `protoc`、`protoc-gen-go` 与 `protoc-gen-go-grpc`，生成命令示例见各 `apps/*/pb/*.proto` 文件末尾注释。注意 `apps/domain` 的 proto 文件命名为 `domain_resource.proto`，避免与 mcenter 内置的 `apps/domain/pb/domain.proto` 在全局 proto 注册表中冲突。

## 相关文档

- [docs/dev.md](docs/dev.md)：本地开发、配置项、REST 接口与鉴权、可观测性、测试与已知问题
- [docs/changelog.md](docs/changelog.md)：变更说明（资源模型统一、共享缓存、查询修复等）
- [docs/schema/tables.sql](docs/schema/tables.sql)：数据库表结构
- [docs/README.md](docs/README.md)：数据库（MariaDB）安装参考
- `GET /apidocs.json`：运行时 OpenAPI 文档

## 已知问题与注意事项

- 认证与鉴权依赖 mcenter；本地未部署 mcenter 时服务可启动但受保护接口返回 `401`，启动过程可能打印 registry 失败 warn 日志。
- `/metrics` 与 `/healthz` 不经过 mcenter 鉴权，生产环境需通过反向代理/防火墙限制 `/metrics` 仅监控系统访问。
- 软删除数据不会自动物理清理，长期运行需定期归档/清理已软删除的资源及其子表数据。
- `/healthz` 每次探测会 ping 数据库；数据库故障期间探测可能等待最长数秒，需合理设置探针超时。
- `disk`/`domain`/`eip`/`oss`/`slb` 目前提供完整 CRUD 接口与描述表落库，云厂商 SDK 自动同步尚未接入（同步任务仅支持 `HOST`/`RDS`/`BILL`）。
- 资源检索默认不返回标签（`with_tags=false` 裁剪 `spec.tags`），需要标签时请显式传 `with_tags=true`；各业务模块（host/rds/disk/domain/eip/oss/slb）列表接口固定返回标签。
