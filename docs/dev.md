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

> 若之前已按旧版 `tables.sql` 建过表，需要重新导入或手动补齐 `resource_meta`、`resource_status` 的列，并把时间字段改为 `bigint(13)`。

## 2. 本地配置

```bash
cp etc/config.example.toml etc/cmdb-api.local.toml
```

按实际数据库账号修改 `[mysql]`，`[app].encrypt_key` 用于加密 `secret.api_secret`。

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

说明：HTTP/gRPC 的认证与鉴权依赖 mcenter(`[mcenter]` 配置)。本地未部署 mcenter 时，服务可以正常启动、查询数据库，但受保护接口会返回 `401`。

### 3.1 RESTful 接口一览

所有业务接口统一挂载在 `/yCmdb/api/v1/{module}` 下（`{module}` 为小写应用名，由 `apps.LoadRESTfulApp` 按路由前缀自动拼接）：

| 模块 | 路由前缀 | 接口 | 说明 | 鉴权 |
|---|---|---|---|---|
| resource | `/yCmdb/api/v1/resource` | `GET /search` | 检索资源 | Token |
| | | `GET /discovery/prometheus` | Prometheus 服务发现 | Token |
| host | `/yCmdb/api/v1/host` | `POST /hosts`、`GET /hosts`、`GET /hosts/{id}`、`PUT /hosts/{id}`、`PATCH /hosts/{id}`、`DELETE /hosts/{id}` | 主机管理；`PUT` 全量替换、`PATCH` 局部更新，请求体为 `{"information":{...},"describe":{...}}` | Token + RBAC |
| secret | `/yCmdb/api/v1/secret` | `POST /secrets`、`GET /secrets`、`GET /secrets/{id}`、`DELETE /secrets/{id}` | 凭证管理；响应的 `api_secret` 一律脱敏为 `******` | Token + RBAC |
| | | `GET /credential_types` | 凭证类型枚举（下拉框字典） | Token |
| task | `/yCmdb/api/v1/task` | `POST /tasks`、`GET /tasks`、`GET /tasks/{id}`、`GET /tasks/{id}/records` | 资源同步任务（创建后异步执行，用 records 查看逐条结果） | Token + RBAC |
| rds | `/yCmdb/api/v1/rds` | `POST /rds`、`GET /rds` | RDS 实例保存与查询 | Token + RBAC |
| bill | `/yCmdb/api/v1/bill` | `GET /bills`、`POST /bills/confirm`、`DELETE /bills?task_id=` | 账单查询 / 确认聚合 / 按任务删除 | Token + RBAC |

账单查询参数：`month=YYYY-MM`、`vendor`（如 `TENCENT`/`HUAWEI`）、`domain`、`namespace`、`env`、`account_id`、`region_code`、`product_code`、`instance_id`、`tags=key=value[,key=value]`、`page_size`、`page_number`。
`POST /bills/confirm` 请求体为 `{"task_id":"..."}`；`SyncBill` 仅由 task 模块内部通过 gRPC 调用，不暴露 HTTP 接口。
写接口（`POST`/`PUT`/`PATCH`）的请求必须带 `Content-Type: application/json`，否则 go-restful 无法按 `Consumes` 匹配路由，会返回 `415`。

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

覆盖范围：资源五表(meta/spec/cost/status/tag)存取与检索、host/rds 生命周期、secret 加密落库与脱敏查询、task 与 task_record、账单同步/确认/查询/删除。

## 5. 已知问题(后续处理)

- 认证依赖 mcenter；本地没有 mcenter 时只能通过单测/集成测试验证核心逻辑。
- `[mcenter]` 未配置时服务启动会打印 registry 失败日志，但不影响本地进程运行。
- host/secret/task/rds/bill 接口开启了 RBAC（`Permission`）：非超级管理员需要在 mcenter 中为其角色授予对应 endpoint 权限，否则返回 403；`resource/search`、`resource/discovery/prometheus`、`secret/credential_types` 仅校验 Token。
- `GET /resource/discovery/prometheus` 现在也要求携带 Token（原实现未开启认证），Prometheus 抓取需配置 `authorization.credentials`。
- `GET /bill/bills` 的 `vendor` 过滤受 proto 枚举限制：`ALIYUN` 即枚举 0，与“未指定”无法区分，传入时等价于不过滤；后续需把 proto 字段改为 optional 或 wrapper 后再放开。
