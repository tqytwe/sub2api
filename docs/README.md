# 项目文档索引

> 状态：active
> 最后索引/本地链接核验：2026-12-04（接手入口与本地链接）
> 维护规则：当前实现以代码和测试为准；未登记在本索引中的 `docs/` 文档不得作为项目依据。

## 状态定义

| 状态 | 含义 |
|------|------|
| `active` | 当前行为或当前操作流程，功能变化时必须同步更新 |
| `reference` | 上游能力或外部对接参考，不代表极速蹬生产流程 |
| `historical` | 只用于追溯历史决策，不得作为当前实现依据 |
| `superseded` | 已被其他文档替代，只在归档索引中保留说明 |

本轮 U03 实现与验证记录：[质量模型隔离与释放](./archive/completed-tasks/2026-11-07-quality-model-release/README.md)，[视觉记录](./visual-reviews/2026-11-07-quality-model-release.md)。

## 当前文档

- [使用记录缓存率与平均 TPS](./visual-reviews/2026-11-17-usage-cache-rate.md)：Token 列、管理员/用户展示开关与导出；实现与视觉验证记录，部署及本机验收见关联 PR。

- [单密钥模型与上下文策略视觉记录](./visual-reviews/2026-11-14-key-model-policy.md)：`review`，既有管理员入口、真实组件开发截图、权限与冷启动文案测试；维护责任为本批提交者，整批门禁和生产验收待完成。

- [支付供应商费率与 Stripe 子方式视觉记录](./visual-reviews/2026-11-14-payment-provider-fees.md)：`review`，真实组件开发截图、支付领域测试；维护责任为本批提交者，完整路由与生产验收待集成后完成。

本次渠道监控修复：[样本颜色与权限核对视觉记录](./visual-reviews/2026-11-10-monitor-user-visibility.md)。

维护者从 [工程接手](./ENGINEERING_HANDOFF.md) 开始。上游同步状态以 [来源锁](./upstream-migrations/source-lock.json) 的 `status_snapshot` 指向的版本账本为准。各历史批次记录保留原语境。

| 文档 | 状态 | 用途 | 维护责任 | 最后核验 |
|------|------|------|----------|----------|
| [工程状态与交接入口](./PROJECT_HYGIENE.md) | `active` | 单一交接入口、协作/弃用流程与有限检查 | 当前任务提交者；长期维护人待分配 | 2026-10-10 |
| [工程接手](./ENGINEERING_HANDOFF.md) | `active` | 工作区、状态依据、模块入口、定向验证和任务交接 | 当前任务提交者 | 2026-12-04 |
| [接手认知成本审查](./ENGINEERING_ONBOARDING_REVIEW_2026-12-04.md) | `reference` | 冷启动估算、代码问题与渐进简化方案 | 当前任务提交者 | 2026-12-04 |
| [2026-10-28 项目基线](./PROJECT_REBASELINE_2026-10-28.md) | `historical` | v2.17.7 批次计划和历史执行记录 | 主线程协调；工作包负责人待分配 | 2026-10-28 |
| [服务器开发与生产验收流程](./DELIVERY_WORKFLOW.md) | `active` | 隔离开发、TDD、双审查、部署和本地浏览器验收 | 发布负责人 | 2026-07-16 |
| [前端设计系统与视觉开发规范](./FRONTEND_DESIGN_SYSTEM.md) | `active` | 页面框架、图标、视觉 token、交互状态和截图门禁 | 前端维护者 | 2026-07-21 |
| [前端体验统一整改计划](./FRONTEND_EXPERIENCE_REMEDIATION_PLAN.md) | `reviewed` | 全站布局、交互、公告、导航、客服和 NextChat 分阶段整改 | 产品与前端维护者 | 2026-07-21 |
| [前端全链路体验与性能基线报告](./PERFORMANCE_BASELINE_20260723.md) | `active` | 首页、登录、钱包、Play、支付和管理员入口的加载性能基线与优化优先级 | 前端维护者 | 2026-07-23 |
| [Fork 定制登记](./FORK_CUSTOMIZATIONS.md) | `active` | 极速蹬定制的唯一权威登记表 | Fork 维护者 | 2026-07-20 |
| [上游同步手册](./UPSTREAM_SYNC_PLAYBOOK.md) | `active` | ranxi 正式版源码核验、单批次集成、Fork 部署和回滚 | 发布负责人 | 2026-10-28 |
| [v2.23.1 上游同步账本](./upstream-migrations/v2.23.1/README.md) | `active` | 固定来源、逐提交处置与当前交付状态 | 主线程协调；工作包负责人待分配 | 2026-11-25 |
| [工程接手](./ENGINEERING_HANDOFF.md) | `active` | 当前工作树、上游状态、模块入口和交接步骤 | 当前同步负责人 | 2026-12-04 |
| [接手认知成本审查](./ENGINEERING_ONBOARDING_REVIEW_2026-12-04.md) | `reference` | 工程接手成本、定位发现和简化方案 | 当前同步负责人 | 2026-12-04 |
| [v2.27.0 上游同步账本](./upstream-migrations/v2.27.0/README.md) | `active` | 正式版差异逐项处置、实现、部署和生产验收状态 | 当前同步负责人 | 2026-12-04 |
| [v2.23.1 项目清单](./upstream-migrations/v2.23.1/DEVELOPMENT_CHECKLIST.md) | `active` | v2.23.1 工作包、责任分工与放行门禁，现行状态以同批版本账本为准 | 同步负责人；领域负责人待分配 | 2026-11-26 |
| [OpenAI 旧版兼容模式](./openai-legacy-compatibility.md) | `active` | startup-only 兼容开关、安全边界与回滚流程 | 网关维护者 | 2026-11-25 |
| [HTTP 400 加密历史有损恢复（中文）](./encrypted-history-400-beta.zh.md) | `active` | 管理员开关、恢复边界和验证说明 | 网关维护者 | 2026-11-26 |
| [Lossy encrypted history recovery on HTTP 400](./encrypted-history-400-beta.md) | `active` | Administrator setting, recovery boundaries, and verification | Gateway maintainer | 2026-11-26 |
| [v2.17.7 同步批次账本](./upstream-migrations/v2.17.7/README.md) | `historical` | v2.17.7 批次的来源、功能验收合同及发布记录 | 主线程协调；工作包负责人待分配 | 2026-11-01 |
| [v2.17.7 功能域矩阵](./upstream-migrations/v2.17.7/feature-matrix.md) | `active` | 按功能域区分已等价、已部署、未完成和隐私阻断 | 主线程协调 | 2026-11-01 |
| [v2.17.7 开发清单指南](./upstream-migrations/v2.17.7/DEVELOPMENT_CHECKLIST.md) | `active` | 逐 merge 审计范围、功能工作包、验收和发布门禁；生产账务复核见首段 | 主线程协调 | 2026-11-01 |
| [凭证运营](./account-token-guard-v2.md) | `active` | 凭证运营页面、巡检和重登运行时的当前行为及限制 | 凭证运营维护者 | 2026-10-29 |
| [凭证运营异常识别](./credential-operation-errors.md) | `active` | 凭证巡检与重登异常的安全分类、兼容及记录边界 | 凭证运营维护者 | 2026-10-29 |
| [Zeabur PostgreSQL 生产只读核验手册](./ZEABUR_POSTGRES_RUNBOOK.md) | `reference` | 生产数据库、日志和部署后证据的只读操作边界 | 发布负责人 | 2026-10-28 |
| [v2.10.3 核心迁移账本](./upstream-migrations/v2.10.3/README.md) | `historical` | 固定在 v2.10.3 的历史差异比较记录；B2-B5 不再是当前独立任务队列，按当前项目基线纳入上游同步批次重判 | Fork 维护者 | 2026-10-28 |
| [Ranxi 核心迁移范围与验收](./CORE_MIGRATION_RANXI.md) | `active` | 限定核心迁移契约、技术证据与剩余范围；部署/验收见交接快照 | 网关与计费维护者 | 2026-10-09 |
| [用量日志结算恢复](./BILLING_LOG_RECONCILIATION.md) | `active` | 指纹绑定的日志恢复、排除路径与不可追溯扣费边界；部署/验收见交接快照 | 计费维护者 | 2026-10-09 |
| [复合路由组](./COMPOSITE_GROUPS.md) | `active` | 复合组路由、优先级与管理配置 | 平台维护者 | 2026-07-26 |
| [Channel Monitor V2 安全默认值与渐进回填](./channel-monitor-v2-safe-defaults.md) | `active` | V2 模式默认值、渐进回填和错误去重约束 | 平台维护者 | 2026-08-15 |
| [渠道监控与站点存活接口](./CHANNEL_MONITOR_API.md) | `active` | 站点存活、V1/V2 渠道监控接口、认证边界与外部机器人安全限制 | 平台维护者 | 2026-08-28 |
| [v0.1.182 P0 文档与订阅契约](./V182_P0_DOCS_SUBSCRIPTIONS_CONTRACT.md) | `proposal` | 原生文档路由、嵌入安全、语言切换、订阅进度与生产验收边界 | 平台维护者 | 2026-08-31 |
| [图像工作室](./IMAGE_STUDIO.md) | `active` | 当前产品行为、接口和运维不变量 | 图像工作室维护者 | 2026-07-18 |
| [GPT / Grok 图片生成 API](./IMAGE_GENERATION_API.md) | `active` | 同步生成/编辑、`n=1-10`、实际尺寸和私有临时 URL | API 维护者 | 2026-07-18 |
| [Batch Image 持久批任务](./BATCH_IMAGE_API.md) | `active` | Gemini 多 prompt 预检、提交、恢复、结算和下载 | API 维护者 | 2026-07-18 |
| [异步图片任务](./ASYNC_IMAGE_TASKS.md) | `active` | 单请求异步队列、轮询、恢复边界和结果存储 | API 维护者 | 2026-07-20 |
| [Growth / Play](./GROWTH_PLAY.md) | `active` | 当前功能、开关、路由和短期 backlog | Growth 维护者 | 2026-07-15 |
| [增长埋点](./growth-analytics.md) | `active` | 当前埋点和指标口径 | Growth 维护者 | 2026-07-15 |
| [模型与价格](./MODEL_PRICING_CN.md) | `active` | 模型目录、参考价和实际计费关系 | 计费维护者 | 2026-07-15 |
| [公开路由与 SEO 策略](./SEO_ROUTE_POLICY.md) | `active` | 双语公开路由、canonical/hreflang、SSR SEO 契约与 sitemap/llms 边界 | 平台与内容维护者 | 2026-08-31 |
| [余额账本治理](./BALANCE_LEDGER_ROLLOUT.md) | `active` | 统一资金流水、回填和剩余直写迁移边界 | 计费维护者 | 2026-07-20 |
| [Play、钱包与提现交付检查点](./PLAY_WALLET_WITHDRAWAL_ROLLOUT.md) | `active` | 分阶段门禁、验证证据、部署和本地浏览器验收状态 | Growth 与计费维护者 | 2026-07-20 |
| [批量图像 MVP](./BATCH_IMAGE_MVP.md) | `reference` | Batch provider、内部生命周期与运维参考 | API 维护者 | 2026-07-18 |
| [支付配置（中文）](./PAYMENT_CN.md) | `reference` | 上游内置支付配置 | 支付维护者 | 2026-07-15 |
| [Payment configuration](./PAYMENT.md) | `reference` | Upstream payment configuration | 支付维护者 | 2026-07-15 |
| [插件开发指南](./PLUGIN_DEVELOPMENT.md) | `reference` | 上游插件包、运行时和 UI bridge 开发约束 | 插件维护者 | 2026-08-25 |
| [State Kit 插件集成边界](./STATE_KIT_PLUGIN_INTEGRATION.md) | `reference` | v0.2.7 官方插件协议、宿主边界和双语验收要求 | 插件维护者 | 2026-09-19 |
| [Antigravity 429 归因](./ANTIGRAVITY_ATTRIBUTION_429.md) | `reference` | Antigravity 429 归因和重试边界 | 网关维护者 | 2026-09-19 |
| [Seedance API](./seedance-api.md) | `reference` | Seedance API 路由和请求契约 | 网关维护者 | 2026-09-19 |
| [Android Google Play Billing 接入手册](./ANDROID_PLAY_BILLING_RUNBOOK.md) | `active` | Play 版数字权益内购、服务端验单、后台商品映射和国内/Play 支付分流 | 移动端与支付维护者 | 2026-08-12 |
| [StarFrame Video Gateway](./STARFRAME_VIDEO_GATEWAY.md) | `proposal` | Opt-in video protocol, owner bindings, exact billing and retention limits; not deployed | API maintainers | 2026-10-05 |
| [外部支付 Admin API](./ADMIN_PAYMENT_INTEGRATION_API.md) | `reference` | 外部支付系统对接 | 支付维护者 | 2026-07-15 |
| [BEpusdt 上线前检查清单](./BEPUSDT_PREDEPLOY_CHECKLIST.md) | `proposal` | CNY 结算、数据库契约、回调和真实支付验收门禁 | 支付维护者 | 2026-08-08 |
| [管理员合规说明（中文）](./legal/admin-compliance.zh.md) | `active` | 管理员合规内容 | 合规维护者 | 2026-07-15 |
| [Admin compliance](./legal/admin-compliance.en.md) | `active` | English admin compliance content | 合规维护者 | 2026-07-15 |
| [v182 数据库与部署只读基线](./V182_DATABASE_PREFLIGHT_2026-08-29.md) | `active` | 0.1.182 生产部署身份、迁移谱系与数据库只读核对结果 | 发布负责人 | 2026-08-29 |
| [v182 生产 Schema 基线](./V182_MIGRATION_BASELINE.md) | `active` | 生产迁移计数、退休历史与待部署 forward-only 迁移边界 | 发布负责人 | 2026-08-29 |
| [v182 P0 文档与订阅契约](./V182_P0_DOCS_SUBSCRIPTIONS_CONTRACT.md) | `proposal` | 同源文档路由、CSP/XFO、语言竞态与订阅 API 边界 | 平台与前端维护者 | 2026-08-29 |
| [v182 P1 首页与公开状态契约](./V182_P1_HOME_STATUS_CONTRACT.md) | `proposal` | 首页首屏、公开状态 API、指标水位与 freshness 口径 | 产品与前端维护者 | 2026-08-29 |
| [v182 Growth Qualification Contract](./V182_GROWTH_QUALIFICATION_CONTRACT.md) | `proposal` | 签到答题资格、成长能量、奖励账本与 cohort 观测规则 | Growth 维护者 | 2026-08-29 |
| [批量图片台账精确钻取](./archive/completed-tasks/batch-image-ledger/README.md) | `active` | capture/usage/task 精确凭据、冻结价格与验证范围；部署另行协调 | 计费维护者 | 2026-10-10 |
| [批量图片台账视觉证据](./visual-reviews/2026-10-10-batch-image-ledger.md) | `historical` | 隔离环境实际构建资源及原型/响应式证据 | 本批提交者 | 2026-10-10 |
| [上游标识冲突诊断](./archive/completed-tasks/2026-10-11-identifier-diagnostics/README.md) | `active` | 精确Receipt白名单快照、图片namespace修复与281兼容；草稿验证中、未部署 | 本批提交者 | 2026-10-11 |
| [请求详情有界分页](./archive/completed-tasks/ledger-detail-pagination/README.md) | `active` | 实时游标与兼容合同、增量索引及验证范围；安全只读补证独立后续 | 本批提交者 | 2026-10-11 |
| [请求详情分页视觉证据](./visual-reviews/2026-10-11-ledger-detail-pagination.md) | `historical` | 隔离HTTP/PG与实际构建资源，不替代生产验收 | 本批提交者 | 2026-10-11 |
| [管理员请求台账访问视觉检查](./visual-reviews/2026-10-27-admin-request-ledger-access.md) | `historical` | 普通用户入口移除、管理员入口保留；复用既有组件证据，不替代生产验收 | 本任务提交者 | 2026-10-27 |
| [凭证运营运行时视觉审查](./visual-reviews/2026-10-29-credential-operations-runtime.md) | `active` | 凭证运营运行时控件、安全失败展示、双语和无连续动画；不替代生产验收 | 本任务提交者 | 2026-10-29 |
| [2026-10-27 交接收口](./archive/completed-tasks/2026-10-27-handoff-closeout/README.md) | `historical` | 当前主线、用户确认健康状态与待平台部署证据的文档快照 | 本任务提交者 | 2026-10-27 |

## 仓库入口与上游参考

| 文档 | 状态 | 说明 |
|------|------|------|
| [开发指南](../DEV_GUIDE.md) | `active` | 本 Fork 的日常开发入口 |
| [README 中文](../README_CN.md) | `reference` | 上游项目总体说明，不替代本索引和同步手册 |
| [README English](../README.md) | `reference` | Upstream project overview |
| [README 日本語](../README_JA.md) | `reference` | Upstream project overview |
| [通用部署说明](../deploy/README.md) | `reference` | 上游部署方式；极速蹬生产仅使用 Zeabur |

## P0 请求台账关联审查记录

- [精确关联规格](./archive/completed-tasks/2026-10-10-p0-ledger-correlation-spec.md)：`active`，本分支合同与边界；维护责任为本任务提交者。
- [验证与独立审查记录](./archive/completed-tasks/2026-10-10-p0-ledger-correlation-validation.md)：`historical`，隔离环境技术证据，不代表生产部署；维护责任为本任务提交者。
- [前端视觉检查](./visual-reviews/2026-10-10-p0-ledger-correlation.md)：`historical`，原型、基线、实际构建资源与状态矩阵；维护责任为本任务提交者。

## 历史归档

| 文档 | 状态 | 替代文档 |
|------|------|----------|
| [2026-07 增长世界 PRD](./archive/2026-07-growth-world-prd.md) | `historical` | [Growth / Play](./GROWTH_PLAY.md)、[图像工作室](./IMAGE_STUDIO.md) |
| [2026-07 Play 路线图](./archive/2026-07-growth-play-roadmap.md) | `superseded` | [Growth / Play](./GROWTH_PLAY.md) |
| [2026-10 P1 签到读取状态](./archive/completed-tasks/2026-10-checkin-status/README.md) | `historical` | GET 失败/重试与中枢刷新、里程碑剩余天数；独立 PG 和构建资源证据，生产验收未执行 |
| [2026-10 P1 签到错误契约](./archive/completed-tasks/2026-10-checkin-errors/README.md) | `historical` | 限定范围的 RED/GREEN、PG 与构建资源回归；最终 SHA/CI 见该批 PR，生产验收待协调 |

已完成且重复的 `IMAGE_STUDIO_COMPLETION_PLAN.md`、`MODEL_PRICING_PLAN.md` 已删除；需要追溯时使用 Git 历史。

## 维护要求

1. 新增 `docs/` 文档时必须在本索引登记状态、用途和维护责任。
2. 新增极速蹬特有行为时，必须更新 [Fork 定制登记](./FORK_CUSTOMIZATIONS.md) 和至少一项自动保护。
3. 方案类文档未上线前使用 `proposal` 标识，不得写入已生效的定制登记条目。
4. 每次上游同步后更新受影响文档的核验日期和上游 commit。
5. 交付流程以 [服务器开发与生产验收流程](./DELIVERY_WORKFLOW.md) 为准；旧的“仅服务器线上验收”表述不得继续作为完成标准。

- [答题与盲盒福利闭环技术记录](./archive/completed-tasks/2026-10-welfare-games/README.md) — `in-progress`，隔离 HTTP/PG/Vue 证据，未部署。
- [答题与盲盒视觉记录](./visual-reviews/2026-10-11-welfare-games.md) — `in-progress`，既有风格内的状态与恢复。
- [冻结计费目标绑定修复](./archive/completed-tasks/2026-10-11-frozen-billing-binding/README.md) — `review`，Prepare/Verify 的 NULL 与历史证明兼容；完整 PG 回归与本地全门禁通过，待 PR CI/主线程审查，未部署。
- [订阅撤销中的在途结算](./archive/completed-tasks/2026-10-11-p1-subscription-inflight/README.md) — `review`，文本请求逐次准入、冻结价格与持久恢复的隔离验收；本批提交者维护，未部署。

- [HTTP 文本路由证据后端记录](./archive/completed-tasks/2026-10-11-routing-evidence/README.md) — `in-progress`，限定 coverage、279兼容与真实HTTP/PG验证；维护责任为本任务提交者，UI与发布另行协调。
- [交互登录响应归属修复](./archive/completed-tasks/2026-10-interactive-auth/README.md) — `in-progress`，真实 HTTP 登录竞态回归，独立草稿交付。
- [原生自动续期与福利登录态同步](./archive/completed-tasks/2026-10-auth-refresh/README.md) — `in-progress`，隔离 HTTP、构建资源与 PG 回归；草稿交付，不代表部署。
- [答题续期保留选择视觉记录](./visual-reviews/2026-10-11-auth-refresh.md) — `in-progress`，保留现有控件及样式，实际构建证据。
- [Codex 点数同账号快照同步](./archive/completed-tasks/2026-10-11-codex-credits-snapshot/README.md) — `review`，定向 RED/GREEN、独立双审和隔离组件浏览器证据；完整门禁及部署由主线程协调。
- [Codex 点数快照视觉记录](./visual-reviews/2026-10-11-codex-credits-snapshot.md) — `review`，真实基线/修改后截图、零与未知状态、补证原型时序及继承风险。

- [管理员选路详情接线记录](./archive/completed-tasks/admin-routing-detail/README.md)（2026-10-11，已普通合入正式#359并完成真实JWT/HTTP/PG/实际资源组合；UI仍为草稿）
- [管理员选路详情视觉审查](./visual-reviews/2026-10-11-admin-routing-detail.md)（基线/原型/实际资源、360px既有英文header边界）

- [API Key 多分组与上游渠道声明](./api-key-multi-group.md)：绑定合同、择组计费与 schema v2 声明。

- [质量多模型/重复探测视觉记录](./visual-reviews/2026-11-01-quality-multiprobe.md)：现有质量页面配置、结果标识和真实组件截图；不替代生产验收。
- [质量规则运行时与复用视觉记录](./visual-reviews/2026-11-14-quality-runtime.md)：5xx 触发、复测静置、复制与选字段批量修改；开发证据不替代生产验收。
- [模型与分组倍率设置视觉记录](./visual-reviews/2026-11-01-model-billing-ui.md)：管理员独立配置表单、CAS 冲突保留编辑和现有组件渲染；不替代生产计费验收。
- [BPS 文本 Responses 账号开关视觉审查](./visual-reviews/2026-11-02-bps-text-runtime.md)：复用管理员 OpenAI OAuth 账号编辑项，仅添加文本 Responses 运行时开关；不替代生产验收。

- [2026-11-06 签到、农场与智能运维菜单限定交付](./archive/completed-tasks/2026-11-06-play-ops/README.md)
- [2026-11-06 鹈鹕旧题干增量迁移](./archive/completed-tasks/2026-11-06-pelican-prompt/README.md)：`review`，上游 263 → Fork 349 的专项数据库回归与交付记录；本任务提交者维护。
- [2026-11-07 渠道状态色条修复](./archive/completed-tasks/2026-11-07-monitor-status-bars/README.md)：独立卡片修复、回归与交付证据；[视觉记录](./visual-reviews/2026-11-07-monitor-status-bars.md)。

- [邀请返利运营与农场前十榜交付记录](./archive/completed-tasks/2026-11-08-affiliate-operations/README.md)：实现、检查及发布证据，尚待最终生产验收。

- [Invitation registration/payment reconciliation correction](archive/completed-tasks/2026-11-09-affiliate-reconciliation/README.md)
- [阿里云语音中转适配与验收](./archive/completed-tasks/2026-11-09-aliyun-audio/README.md)：`review`，四模型协议适配、上游实测与发布证据；本任务提交者维护，用户 Agents 验收待完成。

- [统计卡片数字裁切修复](archive/completed-tasks/2026-11-09-stat-card-readability/README.md)：首页样式隔离、回归与[视觉记录](visual-reviews/2026-11-09-stat-card-readability.md)。

- [增长福利治理空白与签到能量调查](./archive/completed-tasks/2026-11-09-growth-governance/README.md)：`verification`，空值契约与独立状态修复；[视觉记录](./visual-reviews/2026-11-09-growth-governance.md)。签到发奖政策待用户选择。

- [签到额外成长能量取消](./archive/completed-tasks/2026-11-09-checkin-participation/README.md)：用户明确选择的仅签到规则、历史兼容及 PostgreSQL/HTTP/Vue 联合对账；[视觉记录](./visual-reviews/2026-11-09-checkin-participation.md)。

- [Coupon claim and batch issuance visual review](visual-reviews/2026-11-11-coupon-closed-loop.md) — existing administration, wallet and checkout surfaces; synthetic browser evidence, production acceptance pending.

- [优惠券状态与上限说明修正](visual-reviews/2026-11-12-coupon-status-limits.md)：冷启动状态回归、两类上限说明及签到/答题定向只读核对；生产验收待补。
- [账号实时并发排序视觉记录](visual-reviews/2026-11-14-account-concurrency.md)：既有容量列排序、持久化与刷新闭环；合成 API 组件证据，最终生产验收待补。
- [账号定时调度视觉记录](visual-reviews/2026-11-14-account-schedule.md)：既有调度列的一次性与每日计划；组件开发检查、权限及迟到请求回归，后端集成和生产验收待完成。

- [单 Key 来源风险与用户确认迁移视觉记录](./visual-reviews/2026-11-14-v2212-key-risk.md)：既有风控页与 Keys 页闭环；组件/隔离数据库检查不替代生产验收。

- [管理员 Usage RPM/TPM](./visual-reviews/2026-11-14-v2212-usage-rate.md)：当前累计候选的实现与开发验证；尚未部署，最终生产验收待完成。

- [模型自动同步与原子更新](./visual-reviews/2026-11-14-v2212-model-sync.md)：当前累计候选的实现与开发验证；尚未部署，最终生产验收待完成。

- [SVG随机题与轮次历史](./visual-reviews/2026-11-14-v2212-svg-round.md)：当前累计候选的实现与开发验证；尚未部署，最终生产验收待完成。
