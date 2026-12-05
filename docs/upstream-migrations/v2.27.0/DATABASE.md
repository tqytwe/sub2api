# v2.27.0 数据库迁移记录

## 404 AI 运维应急

- 上游版本：Sub2API v2.27.0
- 上游基线：`00e00796080c632188cf9df7912050b144a1a44f`
- 上游目标：`e51db71ff7dceea1b343ad39bf48e84c0fb1ce95`
- 文件：`backend/migrations/404_ai_ops_emergency.sql`
- 来源：目标上游同路径文件，内容原样纳入；未改动任何生产基线已有 SQL。
- 原始文件 SHA-256（含末尾换行）：`03962b8dfa778fd30539664816fd6b7fd874a3a61df5a8fdf4d480b21ee0ba65`
- `schema_migrations.checksum` SHA-256：`1e23944aaec1c2fb999a071089dbef7927aec88c11128688f8c86574bd0cac65`。迁移执行器先对文件内容执行 `strings.TrimSpace`，再计算 SHA-256；数据库记录值因此与原始文件哈希可能不同。

### 变更与依赖

迁移创建两张表：

- `ai_ops_fallback_policies`：按 `(group_id, model)` 唯一保存策略版本和 JSONB 配置。
- `ai_ops_capacity_incidents`：保存关联策略的 UUID 事件及 JSONB 证据。

并创建两个索引：

- `ai_ops_capacity_incident_active`：对五种活动/待判定状态按 `policy_id` 建唯一部分索引，保证同一策略最多有一个活动事件。
- `ai_ops_capacity_incident_recent`：按 `updated_at DESC` 支持近期事件查询。

外键依赖 `groups(id)`；生产基线的 `001_init.sql` 已先创建 `groups`，按文件名排序时本迁移在其后执行。策略、事件两表在同一迁移中按引用顺序创建。迁移只做 `CREATE TABLE/INDEX IF NOT EXISTS`，无删表、删列、数据回填或生产数据删除操作。文件名 `404_ai_ops_emergency.sql` 在生产 SHA `6706682ea1c908466c35dc705495ca5f12fa0337` 中不存在，因而不会与生产已有的同名迁移记录冲突。

### 验证

从仓库根目录运行：

```sh
sha256sum backend/migrations/404_ai_ops_emergency.sql
python3 -c 'from pathlib import Path; import hashlib; p=Path("backend/migrations/404_ai_ops_emergency.sql"); print(hashlib.sha256(p.read_text().strip().encode()).hexdigest())'
cd backend && go test ./migrations
cd backend && go test -tags=integration ./internal/repository -run '^TestMigrationsRunner_IsIdempotent_AndSchemaIsUpToDate$' -count=1
```

第二条哈希命令复现迁移执行器实际记录的 checksum。PostgreSQL 集成测试通过仓库 integration harness 启动隔离 PostgreSQL（及 Redis），在其临时数据库执行完整迁移链，然后再次运行迁移以验证可重复应用；不连接线上数据库。若 Docker 不可用且未配置独立测试服务，集成测试会跳过，因此需结合测试输出标明是否完成 PostgreSQL 实测。

2026 年 12 月 4 日，使用候选的实际迁移执行器及隔离 PostgreSQL 16 复现了 `402_free_service_tier_statistics.sql` 引用缺失的 `usage_logs.customer_cost_details`。补入锁定版本中的 `379_usage_customer_cost_details.sql` 后，相同测试通过。379 的原始 SHA-256 为 `7309096944647b71ac44c698ed808b31bf2b36484786338e13b247ad0a23e1c9`，新增字段可空且沿用上游逻辑，历史行不回填。

隔离测试以 `6706682ea1c908466c35dc705495ca5f12fa0337` 的 SQL 在空库应用 496 条迁移，再用当前候选升级至 516 条。第二次运行仍为 516 条，四张 Fork 流量和诊断表均保留，迁移 404 的记录 checksum 及两个索引核对通过。测试只使用源代码基线，并未读取生产数据。主候选的全量迁移包测试仍受服务包编译阻断。

复跑时，从锁定的生产源代码 SHA 导出 `backend/migrations/*.sql` 到隔离目录。在独立的空测试库准备 `V2270_TEST_DSN`，将 `V2270_TEST_BASE` 设为导出的 SQL 目录，然后从 `backend` 运行以下测试。

```bash
go test -tags=integration -v internal/repository/migrations_runner.go internal/repository/migrations_v2270_upgrade_integration_test.go -count=1
```

测试结果位于 `/tmp/v2270-db-upgrade-checked-in-test.log`。

## 上游删除迁移的 Fork 依赖审查

2026-12-04 对照生产代码基线、目标上游和 Fork 代码完成只读审查。两条删表迁移**有意不纳入本 Fork**：

| 上游迁移 | 判定 | Fork 依赖与理由 |
|---|---|---|
| `398_drop_user_traffic.sql` | `not_applicable` | 不纳入删除 `user_traffic_events`、`user_traffic_hourly` 的操作。Fork 仍通过 `backend/internal/repository/user_traffic.go` 写入和查询这些表，并在 `/usage/traffic`、`/admin/usage/traffic` 提供流量数据；删除会丢失历史记录并破坏现有报表。生产迁移历史包含 `381_user_traffic.sql`。 |
| `400_drop_request_diagnostics.sql` | `not_applicable` | 不纳入删除 `request_timing_details`、`request_connection_traces` 的操作。Fork 的延迟观测仓库仍依赖这些表，生产迁移历史包含 `361_request_timing_details.sql`、`362_request_connection_traces.sql`；删除会丢失诊断历史并破坏当前查询与观测。 |
| `379_usage_customer_cost_details.sql` | `migrated` | 保留上游的可空展示快照列，是统计迁移 402 的依赖。隔离升级通过，应用写入链路仍待接入和验证。 |
| `404_ai_ops_emergency.sql` | `migrated` | 保留与锁定上游完全相同的新增迁移。仅增加表和索引；生产库的实际执行记录和 checksum 尚待部署时核对。 |

这里的生产依赖结论以生产代码 SHA `6706682ea1c908466c35dc705495ca5f12fa0337` 和随附迁移文件为依据；本次没有读取生产数据库，因此不代表已核实线上 `schema_migrations`、checksum 或实际表数据。不得用空 SQL 迁移伪造已执行上游删表迁移。若将来退役这些 Fork 功能，须先移除全部读写和页面依赖，并另行制定历史数据处置方案。

审查依据：`backend/internal/repository/user_traffic.go`、`backend/migrations/381_user_traffic.sql`、`backend/internal/repository/latency_observability.go`、`backend/migrations/361_request_timing_details.sql`、`backend/migrations/362_request_connection_traces.sql`。隔离 PostgreSQL 迁移验证见上文，生产数据库对账仍待完成。
