# 极速蹬工程接手

## 上手路线

1. 确认当前分支、提交和未提交改动。交付以 `origin/play/main` 为目标分支。上游版本和目标源码 SHA 从来源锁读取，再打开其中的 `status_snapshot`。该账本记录已处置差异、发布证据以及验收缺口。 [来源锁](./upstream-migrations/source-lock.json) · [工作区与交付规范](./DELIVERY_WORKFLOW.md)
2. 选择下表最接近当前任务的一行，沿页面或 API 入口追到权限、关键副作用和一个现有测试。后端从 `backend/cmd/server/main.go` 启动，`wire.go` 定义依赖，`wire_gen.go` 是生成结果。API 在 `backend/internal/server/router.go` 汇合，前端路由与侧栏分别维护。 [依赖装配](../backend/cmd/server/wire.go) · [路由汇合点](../backend/internal/server/router.go) · [前端路由](../frontend/src/router/index.ts) · [侧栏](../frontend/src/components/layout/AppSidebar.vue)
3. 先用下方命令跑一条定向检查。用 `backend/go.mod` 和当前 PR 所走 Workflow 确定工具版本。带 `unit` 构建标签的 Go 测试要显式运行。有 UI 改动时先读前端约束，同步确认直达路由、权限、功能开关和唯一常用入口。 [Go 模块](../backend/go.mod) · [交付门禁](../Makefile) · [前端约束](../frontend/AGENTS.md)

| 要定位什么 | 沿这条路径查 |
| --- | --- |
| 模型请求和费用 | [网关注册](../backend/internal/server/routes/gateway.go) → [Key 鉴权和分组](../backend/internal/server/middleware/api_key_auth.go) → [OpenAI Responses handler](../backend/internal/handler/openai_gateway_handler.go) → [OpenAI 记录用量](../backend/internal/service/openai_gateway_usage.go) → [共用结算入口 `applyUsageBilling`](../backend/internal/service/gateway_usage_billing.go) → [结算仓储](../backend/internal/repository/usage_billing_repo.go)。其他协议从各自 handler 追踪。 |
| 用户／管理员使用记录 | [用户路由](../backend/internal/server/routes/user.go) 与 [管理员路由](../backend/internal/server/routes/admin.go) → [用户 handler](../backend/internal/handler/usage_handler.go) 与 [管理员 handler](../backend/internal/handler/admin/usage_handler.go) → [两套 DTO 映射](../backend/internal/handler/dto/mappers.go)。页面分别位于 [用户用量](../frontend/src/views/user/UsageView.vue) 与 [管理员用量](../frontend/src/views/admin/UsageView.vue)。Key 鉴权网关提供 `GET /v1/usage` 汇总和 `GET /v1/usage/records` 明细，明细读取当前 Key/用户归属。v2.27.0 候选的明细接线与端到端验证状态以版本账本为准。 |
| 账号运维与上游账户管理 | `/admin/account-ops` 负责告警、阈值和通知，`/admin/accounts` 管理上游凭证、账号与调度状态。权限要同时检查管理员注册和受限管理密钥分派。 [运维页](../frontend/src/views/admin/AccountOpsView.vue) · [运维 handler](../backend/internal/handler/admin/account_ops_handler.go) · [账户页](../frontend/src/views/admin/AccountsView.vue) · [受限密钥处理](../backend/internal/handler/admin/custom_admin_key_accounts.go) |
| 管理员版本与发布 | `GET /api/v1/admin/system/version` → `GetVersion` → `CheckUpdate`。分别检查 Fork 构建号、上游正式发布、锁定源码和完整迁移状态。生产运行版本查发布记录中的 Zeabur SHA。 [系统 API](../backend/internal/handler/admin/system_handler.go) · [版本服务](../backend/internal/service/update_service.go) · [同步手册](./UPSTREAM_SYNC_PLAYBOOK.md) |
| 登录、注册与账户身份 | 页面从 `/login`、`/register` 和 `/auth/*/callback` 进入。管理台身份由 [认证路由](../backend/internal/server/routes/auth.go) 建立，模型请求由 [Key 鉴权](../backend/internal/server/middleware/api_key_auth.go) 建立。 |
| 钱包、支付、订阅与增长 | 从 `/wallet` 或 `/play` 开始。支付路由分别注册用户下单、供应商回调和管理入口，增长从自己的路由进入。 [支付](../backend/internal/server/routes/payment.go) · [增长](../backend/internal/server/routes/play.go) · [管理员结算入口](../backend/internal/server/routes/admin.go) |
| 模型目录与图像工作室 | 前端常用入口在路由定义中。公开模型目录和用户图像工作室分别注册，模型调用协议则从网关注册进入。 [路由汇合点](../backend/internal/server/router.go) · [图像工作室](../backend/internal/server/routes/image_studio.go) · [网关](../backend/internal/server/routes/gateway.go) |
| 数据库迁移与 Fork 定制 | 先查定制登记，再核对 SQL 迁移完整文件名、已应用校验和和依赖顺序。 [定制登记](./FORK_CUSTOMIZATIONS.md) · [迁移执行器](../backend/internal/repository/migrations_runner.go) · [生产数据库手册](./ZEABUR_POSTGRES_RUNBOOK.md) |

在工作树根目录运行以下定向检查。

```bash
git status --short --branch
git rev-parse HEAD origin/play/main
python3 scripts/check_project_handoff.py
(cd backend && go test ./internal/pkg/requesttiming)
(cd backend && go test -tags=unit ./internal/service ./internal/server/routes -run '^(TestUpdateSourcePolicyComparesUpstreamPinNotForkVersion|TestAccountOpsRoutesRejectGuestAndOrdinaryUser)$')
```

在共享服务器上可以使用已有的 Go 模块缓存。`check_project_handoff.py` 对当前 Markdown 账本检查来源锁指针、文件和索引。功能、部署与线上验收分别查对应证据。 [检查器](../scripts/check_project_handoff.py)

## 任务交接

在现有 PR 或目标版本账本更新任务记录。还没有 PR 时，把记录放在任务工作树里的一份 Markdown 文件，并在交接消息给出可打开的路径。状态、验证或负责人变化时更新原记录。发布时从该记录继续补齐合并 SHA、部署 SHA 和生产验收。 [已有项目维护规则](./PROJECT_HYGIENE.md)

```text
任务与负责人 | 目标行为 / 工作包 / 接手人或待分配
基线与工作区 | base SHA / head SHA / 分支或 PR / 工作树 / 未提交改动的位置和归属
范围与入口 | 唯一常用页面入口 / 路由 / API / 角色与开关 / 关键表或副作用
实现与验证 | 已完成行为 / 验证命令、结果、对应 SHA 和证据 / 未跑或失败项
发布与验收 | CI、合并 SHA、Zeabur SHA、健康、数据对账、三身份证据各自状态
下一步 | 接手后第一条可执行命令或操作 / 预期结果 / 当前阻断、所需输入和负责人
```

交接演练用一个真实任务。新维护者只读本页和任务记录，30 分钟内找出准确的工作区和下一步，并指出该任务的页面入口、权限边界、状态写入和回归命令。验证项缺失时补回原任务记录。 [认知成本审查及简化方案](./ENGINEERING_ONBOARDING_REVIEW_2026-12-04.md)

## 当前交接（2026 年 12 月 4 日）

当前工作树为 `/data/projects/sub2api-v2270-clean`，分支 `sync/upstream-v2270-clean`，基线与远端 `play/main` 同为 `6706682ea1c908466c35dc705495ca5f12fa0337`。候选工作树有未提交改动。目标版本、合并门禁、验证记录、下一条命令以及部署证据统一维护在 [v2.27.0 同步账本](./upstream-migrations/v2.27.0/README.md)。

已投产的上次同步仍查 [v2.23.1 状态账本](./upstream-migrations/v2.23.1/README.md)。v2.27.0 的 PR、合并、Zeabur 实际部署与生产验收仍待完成。
