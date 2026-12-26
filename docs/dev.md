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
- `apps/host/http`、`apps/secret/http`、`apps/task/http`、`apps/bill/api` 使用的是旧版 mcube httprouter，目前未挂载到 `protocol/http.go`，需要统一到 RESTful 层并接入鉴权。
- `[mcenter]` 未配置时服务启动会打印 registry 失败日志，但不影响本地进程运行。
