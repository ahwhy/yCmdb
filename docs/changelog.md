# 变更说明（2026-12-28）

本次变更包含两个提交：`dda0aeb`（统一资源模型收尾与共享缓存）与 `94e83ae`（服务发现、查询过滤与 SQL 优先级修复）。

## 一、统一资源模型收尾与共享缓存（`dda0aeb`）

### 1. `resource.Meta` 审计字段接入 proto

- `resource.Meta` 新增 `update_at`(16)、`create_by`(17)、`update_by`(18)。
- 存储层 `ToRecords`/`FromRecords` 与 `SaveResource` 读写并回写审计字段，资源保存后接口响应可直接看到最新审计信息。
- 兼容策略：`create_at`/`create_by` 仅首次插入写入，后续保存保持不变；`update_at`/`update_by` 每次保存刷新。

### 2. bill / task 枚举迁移，过滤条件补全

- 全部模块统一使用新版 `resource.VENDOR_*`、`resource.TYPE_*`、`resource.PAY_MODE_*` 枚举，移除旧枚举名。
- `QueryBillRequest.vendor`、`QueryTaskRequest.resource_type` 改为 proto3 `optional`：
  - `GET /bill/bills?vendor=ALIYUN` 可正常按阿里云过滤（此前 `ALIYUN=0` 与未指定无法区分）；
  - `GET /task/tasks?resource_type=HOST` 可正常按 `HOST=0` 过滤，任务查询新增 `resource_type` 过滤支持；
  - task 模块新增 `NewQueryTaskRequestFromHTTP`，非法 `resource_type` 返回 `400`。
- 其他枚举 HTTP 解析兼容数值字符串（如 `vendor=0`）。

### 3. 清理遗留 `legacy.go`

- 删除 `apps/resource/legacy.go`、`legacy_convert.go`、`legacy_convert_test.go`。
- host、rds、secret、task 以及 aliyun / huawei / txyun / vsphere 的云厂商适配统一迁移到 `resource.Resource`（`Meta`/`Spec`/`Cost`/`Status`）。
- 主机接口调整：
  - `PUT /host/hosts/{id}` 全量替换可编辑的 Spec 字段与 Describe，身份字段（Id/Vendor/ResourceType/Region/Zone/Owner）保持不变；
  - `PATCH /host/hosts/{id}` 仅更新请求体中出现的字段；
  - 主机删除改为软删除（`resource_meta.detete_at/detete_by`），再次保存同 ID 自动恢复；
  - 主机/RDS 请求体统一为 `{"resource":{...},"describe":{...}}`，响应中 `resource` 为扁平 JSON。
- 主机/RDS 保存后同步规格字段（如 CPU、内存、磁盘容量）到 `resource_spec`，便于统一检索。

### 4. 多实例共享资源缓存

- 缓存抽象为可插拔 `cacheBackend`，内置两种后端：
  - `memory`（默认）：进程内缓存，写入时清空并递增版本号；
  - `redis`：基于 go-redis 的共享缓存，缓存 key 带全局版本号（`search:v<n>:<hash>` / `load:v<n>:<hex>`），写入时通过 `INCR <prefix>version` 提升版本号，所有实例立即失效，旧 key 依靠 TTL 过期。
- 配置项：
  - `[resource].cache_backend`：`memory`（默认）或 `redis`；
  - `[resource.redis]`：`addr`、`password`、`db`、`prefix`、超时与连接池配置。
- 容错：启动时 Redis 不可达会打印告警并降级为关闭缓存，服务仍能启动；运行期读写失败按缓存未命中/忽略处理，告警日志限频；服务退出时关闭缓存连接。
- 新增测试：`cache_shared_test.go`（模拟两实例共享失效）、`cache_redis_test.go`（参数校验与不可达降级）。

### 5. 文档与客户端

- 重写 `README.md`，补充 `docs/dev.md`、`etc/config.example.toml`。
- Go REST 客户端补充 `ClientSet.Resource()` 访问方法。
- 新增/更新 host、rds、secret、task、bill、resource、store 的单元与集成测试。

## 二、Prometheus 发现、查询过滤与 SQL 优先级修复（`94e83ae`）

### 1. 修复 Prometheus 服务发现不可用

- 原实现把标签 key 写成字面量 `prometheus.io/%s/enabled`，永远匹配不到真实标签。
- 现约定为 `prometheus.io/<name>/enabled|port|path`（`<name>` 为自定义标识），检索时用 `.*` 通配并转换为 SQL `LIKE`。
- 新增 `GetPrometheusTagValue`、`IsPrometheusScrapeEnabled` 等辅助方法；未配置端口时 HOST 默认 `9100`、RDS 默认 `6221`；标签 `account` 修正原拼写错误。

### 2. 修复任务/凭证关键字搜索的 SQL 优先级问题

- `WHERE resource_type = ? AND id LIKE ? OR message LIKE ? ...` 中 `OR` 未加括号，会绕过 `resource_type` 等过滤条件。
- 已为 task、secret 模糊查询的 `OR` 条件加括号，并补充组合过滤集成测试。

### 3. 资源检索 HTTP 支持厂商过滤

- `GET /resource/search` 新增 `vendor` 过滤与 `resource_type` 的别名 `type`，非法值返回 `400`。
- 修复 OpenAPI 查询参数误挂到 `WebService` 导致重复的问题（改为挂在 `RouteBuilder` 上），补全 `/search`、`/discovery/prometheus` 的参数文档。
- 新增 `apps/resource/api/resource_test.go`、`apps/resource/discovery_test.go`。

### 4. 主机 / RDS 查询过滤增强

- `QueryHostRequest`、`QueryRDSRequest` 新增可选 `vendor`；`QueryRDSRequest` 新增 `keywords`。
- HTTP 解析支持上述参数，非法 `vendor` 返回 `400`，并通过 proto3 `optional` 支持 `ALIYUN(0)`。
- OpenAPI 参数文档同步补充。

### 5. 其他

- 修复 `Makefile` 的 `gen`（`apps/*/pb/*.proto`）与 `push`（`git push origin master`）目标。
- 补充 host/rds 查询过滤与 Prometheus 通配标签检索的集成测试。
- 更新 `README.md`、`docs/dev.md`、`apps/resource/README.md`。

## 升级与兼容性注意

1. **HTTP 请求体格式变化**：host/rds 使用 `{"resource":{"meta":...,"spec":...,"cost":...,"status":...},"describe":{...}}`；旧字段（如 `information` 等）不再支持。
2. **枚举值**：HTTP 查询参数同时接受枚举名与数值字符串；Go 代码请使用新版 `resource.VENDOR_*` / `TYPE_*` / `PAY_MODE_*`。
3. **主机删除语义**：`DELETE /host/hosts/{id}` 为软删除，记录仍在 `resource_*` 表中（`detete_at != 0`），再次保存同 ID 可恢复。
4. **缓存默认行为**：默认 `memory` 后端且开启；多实例部署请配置 `cache_backend = "redis"`，否则其他实例最多在 `cache_ttl_second` 内可见旧数据。
5. **资源检索 `with_tags`**：默认 `false` 时裁剪返回资源的标签，传 `true` 才返回完整标签（见第三节）；各业务模块列表接口固定返回标签。

## 三、补齐资源模块与 `with_tags` 标签裁剪（2026-12-29）

### 1. 补齐 disk / domain / eip / oss / slb 占位模块

- 五个模块均由占位 proto 升级为完整模块（RESTful + gRPC + 存储实现）：
  - proto 增加 `Query<X>Request` 的 `optional vendor` 与 `keywords`，以及 `Describe<X>` / `Delete<X>` 方法；OSS 的 `Describe` 补充 `acl/storage_class/endpoint/versioning_enabled/extra` 字段。
  - 新增独立描述表与模型：`resource_disk`、`resource_domain`（解析记录以 JSON 存于 `records` 列）、`resource_eip`、`resource_oss`、`resource_slb`，更新 `docs/schema/tables.sql`。
  - 新增 REST 接口（均开启 Token + RBAC 校验且支持 `page_size/page_number/keywords/vendor` 查询）：
    - `disk`：`POST/GET/DELETE /yCmdb/api/v1/disk/disks`、`GET /disks/{id}`
    - `domain`：`POST/GET/DELETE /yCmdb/api/v1/domain/domains`、`GET /domains/{id}`
    - `eip`：`POST/GET/DELETE /yCmdb/api/v1/eip/eips`、`GET /eips/{id}`
    - `oss`：`POST/GET/DELETE /yCmdb/api/v1/oss/oss`、`GET /oss/{id}`
    - `slb`：`POST/GET/DELETE /yCmdb/api/v1/slb/slbs`、`GET /slbs/{id}`
  - 资源类型映射：disk→`DISK`、domain→`DOMAIN`、eip→`EIP`、oss→`BUCKET`、slb→`LB`；通用规格同步写入 `resource_spec`（云盘 `size`→`storage`、EIP `band_width`→`band_width`）。
  - 注册到 gRPC/REST 应用清单（`apps/all`），删除与更新描述逻辑保持一致。
- 修复 `apps/domain` proto 与 mcenter 内置 `apps/domain/pb/domain.proto` 的全局注册冲突：文件重命名为 `apps/domain/pb/domain_resource.proto`（生成文件 `domain_resource.pb.go` / `domain_resource_grpc.pb.go`）。
- 新增各模块 `model_test.go`、`api/*_test.go`、`impl/integration_test.go` 测试。

### 2. `with_tags` 标签裁剪

- `store.Search` 在 `with_tags=false`（默认）时裁剪返回资源的 `spec.tags`，`with_tags=true` 返回完整标签；标签过滤（`tag=...`）始终生效。
- 缓存 key 包含完整 `SearchRequest`（含 `with_tags`），带标签与不带标签的查询缓存互不干扰；Prometheus 服务发现仍强制 `with_tags=true`。
- host/rds 以及新增 disk/domain/eip/oss/slb 的领域列表接口内部固定设置 `with_tags=true`，保持返回标签。
- 新增 `TestITStoreSearchWithTags` 集成测试验证裁剪、标签过滤与缓存互不污染。

### 3. 文档与测试

- 更新 `README.md`、`docs/dev.md`、`docs/schema/tables.sql`，补充新模块接口、查询参数、`with_tags` 语义与已知问题。
- 验证：`go build ./...`、`go vet`、全量单元测试（`go test -short ./apps/... ./utils/... ./protocol/... ./metrics/...`）与实库集成测试（`CMDB_IT_DSN`）全部通过；服务冒烟验证 `/healthz`、新路由鉴权（无 Token 返回 401）与 `/apidocs.json`（新增模块路径及查询参数）正常。

## 验证记录

- 格式化、`go build ./...`、`go vet` 通过。
- 全量单元测试与本地 MariaDB 集成测试（`CMDB_IT_DSN`）通过。
- 启动服务冒烟：`/healthz`、`/metrics`、`/apidocs.json` 正常，受保护接口未带 Token 返回 `401`，查询参数在 OpenAPI 中无重复。
