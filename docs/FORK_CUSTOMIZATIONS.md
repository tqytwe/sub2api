# 极速蹬 Fork 定制登记

> 状态：active
> 固定迁移分析基线：`7508cb0cd8a9c38a33805795922ec13662d7753e`（PR #337）；后续生产/候选状态见带核查时间的 [交接快照](./upstream-migrations/v2.10.3/handoff.json)。
> 当前功能迁移目标：ranxi2001/sub2api 正式 release `v2.10.3`；尚未整版迁完，详见下方迁移账本。
> 历史核验记录（2026-10-07，不代表当前状态）：当时生产基线 `450148f00ab5c0bddde214c1d83a845b169c56f0`，候选 `upstream/main@3f1a2ea0a`（`v0.2.14`，相对 `v0.2.7`），分支 `sync/upstream-20261007`。当时前端检查、后端构建及四种构建标签编译通过；因服务器不可用和内存限制，按用户决定以 PR CI 替代后端测试；当时 integrity、PR、合并、部署待完成。这项历史例外不适用于本次交付。

本文档是 `play/main` 相对上游的定制权威登记表。只有已经落地的行为进入受保护条目；视频工作室等未实现方案只能作为 `proposal` 独立保存，不能登记成已上线能力。

## 当前直接功能上游（2026-10-09）

后续仅跟进 `ranxi2001/sub2api` 正式发布；目标 v2.10.3 / `fd1b5ee4eeb20961fbb783fa6f136a1704271e90`。
这是迁移分析目标，不是整版已同步声明。实际批次、生产基线、差异、迁移冲突和
个性化保留证据见 [迁移账本](./upstream-migrations/v2.10.3/README.md) 与
[来源锁定](./upstream-migrations/source-lock.json)。历史 Wei-Shaw 来源记录保留。
生产只部署通过测试的 tqytwe 构建，不使用 ranxi 原版二进制覆盖个性化。

## 登记摘要

| ID | 领域 | 状态 | 自动保护 |
|----|------|------|----------|
| `FORK-BRAND-001` | 品牌、首页、登录布局和主题 | active | branding 脚本 + 前端测试 |
| `FORK-NAV-002` | 用户侧栏和 Growth 导航 | active | integrity 脚本 + AppSidebar 测试 |
| `FORK-PLAY-003` | Growth / Play 系统 | active | integrity 脚本 + Go/Vitest 测试 |
| `FORK-IMAGE-004` | 图像工作室 | active | integrity 脚本 + Go/Vitest 测试 |
| `FORK-PRICING-005` | 模型广场展示价和计费隔离 | active | integrity 脚本 + Go 测试 |
| `FORK-DEPLOY-006` | 分支与 Zeabur 部署 | active | integrity 脚本 |
| `FORK-OAUTH-007` | OAuth Cookie 域共享 | active | Go 测试 |
| `FORK-PUBLIC-008` | 公共页面与可见性 | active | integrity 脚本 + Go 测试 |
| `FORK-MIGRATION-009` | 自定义数据库迁移 | active | 完整文件名清单检查 |
| `FORK-BILLING-010` | 计费归属与充值联动 | active | integrity 脚本 + Go 测试 |
| `FORK-IMAGE-011` | Images API、Gateway async 与 Batch 运行时 | active | integrity 脚本 + Go/Vitest/集成测试 |
| `FORK-UI-012` | 前端设计系统与视觉治理 | active | design governance 脚本 + lint/typecheck/视觉检查 |
| `FORK-MARKETPLACE-013` | AI 模型商城关闭态基础 | active | integrity 脚本 + Go/Vitest 测试 |
| `FORK-RISK-013` | IP 风险检测与批量注册发现 | active | integrity 脚本 + Go/PostgreSQL 集成测试 |
| `FORK-ADMIN-014` | 管理员用户批量处置 | active | Go/Vitest/API contract 测试 |
| `FORK-REWARDS-015` | 优惠券、日卡与支付结算 | active | integrity 脚本 + Go/Vitest 测试 |
| `FORK-MEMBERSHIP-016` | 会员资格与 VIP 配置 | active | integrity 脚本 + Go/PostgreSQL 集成测试 |
| `FORK-MOBILE-017` | NextChat 移动协议与归因反馈 | active | integrity 脚本 + Go 测试 |
| `FORK-LIVE-SETTLEMENT-018` | 实时用量结算 outbox | active | integrity 脚本 + Go/PostgreSQL 集成测试 |
| `FORK-SETTINGS-019` | 管理系统设置完整性 | active | integrity 静态检查 + SettingsView/Vitest 测试 |
| `FORK-BPS-021` | BPS/Excel 独立授权的 Responses 运行时 | active | integrity 静态检查 + Go/Vitest 测试 |
| `FORK-AUDIO-022` | 阿里云语音协议适配 | active | Go 语音、上传、Realtime 与采样率回归 |

所有条目的上游冲突都必须逐段审查，禁止对整个文件直接使用 `ours` 或 `theirs`。

## FORK-BRAND-001 品牌、首页、登录布局和主题

- 产品目的：公开首页、认证页和控制台保持极速蹬 ink 黑白品牌，不回退到上游 teal 视觉。
- 不变量：`AuthLayout` 保留 `auth-page`、`asideMode` 和定制 CSS；首页保留极速蹬内容与资源，正文和导航不等待 intro、字体或地理资源即可显示且不锁滚动；`HeroSphere` 在桌面只做一次性、低帧率增强，移动、reduced-motion、Save-Data 和低配置设备保持静态海报且不请求地理资源；折叠线以下演示按接近视口异步加载并保留稳定占位；首页状态入口只使用第一方 `/status` 与 `/en/status`，不加载 LMSpeed 徽章、图片或跳转；Tailwind `primary` 为 ink；版本号只对管理员展示。
- 关键位置：`frontend/src/views/HomeView.vue`、`frontend/src/components/home/HeroSphere.vue`、`frontend/src/views/public/PublicStatusView.vue`、`frontend/index.html`、`frontend/src/components/layout/AuthLayout.vue`、`frontend/src/styles/home-view.css`、`frontend/src/styles/auth-layout-jisudeng.css`、`frontend/tailwind.config.js`。
- 冲突策略：吸收上游可访问性和业务修复，视觉结构、品牌资源及色板保留 Fork 语义。
- 验证：`scripts/check-jisudeng-branding.sh`、`HeroSphere.spec.ts`、`HomeView.spec.ts`、`homePerformance.spec.ts`、`frontend/src/components/layout/__tests__/AppSidebar.spec.ts` 和 `docs/visual-reviews/2026-08-25-upstream-v0182-performance.md`；线上检查首页、登录、注册、浅色和深色主题。

- 2026-11-09 统计卡片可读性：后台 StatCard 数字和标签使用独立类名，避免首页同名艺术样式造成字号污染及裁切；回归 `StatCard.styleIsolation.spec.ts`，详见[交付记录](./archive/completed-tasks/2026-11-09-stat-card-readability/README.md)。

## FORK-UI-012 前端设计系统与视觉治理

- 产品目的：让公共页、认证页、用户控制台和管理员后台使用稳定的页面框架、功能图标、视觉 token、圆角、间距、交互状态与可访问性规则，防止新增页面继续复制平行组件和局部风格。
- 不变量：任何 `frontend/` 可见改动必须先读取 `frontend/AGENTS.md` 和 [前端设计系统与视觉开发规范](./FRONTEND_DESIGN_SYSTEM.md)，查看当前画面和同类型实现，先提交原型设计图片并明确改动边界，优先复用共享组件；功能图标统一走 `Icon.vue`；业务页面不得新增任意页面宽度、手写功能 SVG、散落色值、`transition-all`、超大圆角或无替代的焦点清除。艺术页和品牌场景例外必须带具体原因并接受单独审查。认证后页面按路由元数据合并加载 i18n 片段，不能覆盖其他已加载作用域；重型管理页只能按链接意图预取，Save-Data 禁止预取；账号弹窗关闭时不得下载或挂载对应 chunk。
- 关键位置：`frontend/AGENTS.md`、`docs/FRONTEND_DESIGN_SYSTEM.md`、`docs/FRONTEND_EXPERIENCE_REMEDIATION_PLAN.md`、`docs/frontend-design-governance.json`、`docs/visual-reviews/`、`frontend/src/components/icons/Icon.vue`、`scripts/check-frontend-design-governance.mjs`、`scripts/check-frontend-design-governance.test.mjs`、`frontend/package.json`。
- 冲突策略：吸收上游业务和可访问性修复，但新视觉实现必须映射到极速蹬语义规则；不得以“上游原样”或“历史页面已有”为理由继续扩散不一致。
- 验证：`cd frontend && pnpm design:check`、`pnpm lint:check`、`pnpm typecheck`、相关 Vitest、production build，以及 `docs/visual-reviews/` 中可复核的原型设计图片、Playwright 前后截图、浅深色、中英文、响应式和 reduced-motion 记录。

## FORK-NAV-002 用户侧栏和 Growth 导航

- 产品目的：普通用户直接看到“模型与价格”、图像工具和“玩法福利”，并在渠道监控启用时查看经脱敏的渠道状态；渠道运维配置仍只在管理区。
- 不变量：用户侧栏包含 `/catalog`、`/image-studio`、`/batch-image` 和 `/growth-group`；Growth 子项由功能开关过滤；普通用户侧栏不得出现 `/available-channels`，但必须在 `channel_monitor_enabled=true` 时显示 `/monitor`，且该入口不受 `available_channels_enabled` 影响；管理员渠道监控配置保留在管理区。路由不得在 `afterEach` 自动预取管理页面；只有侧栏链接的 hover、focus 或 pointerdown 才触发去重预取，Save-Data 下完全禁用。
- 关键位置：`frontend/src/components/layout/AppSidebar.vue`、`frontend/src/utils/featureFlags.ts`、`frontend/src/router/index.ts`。
- 冲突策略：上游新增导航项先判断面向用户还是管理员，再合入对应分组，不能恢复上游默认用户渠道入口。
- 验证：integrity 脚本和 AppSidebar 测试；线上分别使用普通用户与管理员账号检查。

## FORK-PLAY-003 Growth / Play 系统

- 2026-11-09 签到额外能量取消（用户明确选择）：[交付记录](./archive/completed-tasks/2026-11-09-checkin-participation/README.md)。未达资格仅记录签到与连续天数，不写成长能量或资金奖励；达标后的签到继续走现有奖池。资格快照和历史能量保留，管理员按实际流水区分；不改变答题、盲盒及农场配置。

- 2026-11-09 增长福利治理空白修复：[调查与交付记录](./archive/completed-tasks/2026-11-09-growth-governance/README.md)。奖励就绪接口无阻断时返回空数组；页面兼容旧 null 响应，统计暂无数据时仍显示独立奖池诊断。签到资格降级的成长能量是既有独立规则，本修复不改发奖政策或历史数据。

- 2026-11-09 邀请统计回归：[生产对账与修复记录](./archive/completed-tasks/2026-11-09-affiliate-reconciliation/README.md)。注册日期与确认绑定日期分开；仅以唯一首单返利、同邀请人与受邀人及金额匹配的付款审计恢复历史首付资格，不猜算绑定日期、不改资金。退款、风险、停用和历史证据缺失继续独立过滤；前十与脱敏规则保留。PostgreSQL 回归在 Fork Integrity 的邀请对账契约中执行。

- 2026-11-08 邀请返利运营增强：[实施与验收记录](./archive/completed-tasks/2026-11-08-affiliate-operations/README.md)。月榜独立首付事实，邮箱前缀及域名均脱敏；用户邀请/活动/农场榜仅前十，本人名次独立，展示限制不得截断实际奖励结算。既有邀请返利导航与玩法运营活动分工保留；历史证据不足不得猜算归属或静默改返利余额。

- 2026-11-06 限定修复：[签到、农场与管理闭环](./archive/completed-tasks/2026-11-06-play-ops/README.md)。签到按业务日期防重复里程碑、连续天数按实际日序列重建；运营修复沿用原签到 Tab、冻结资格规则、step-up、全事务和独立审计。农场新周期四项 Token、旧周期预览确认切换、日榜规则冻结、全事务结算；管理与用户共享能量计算，管理查询不写任务进度。

- 产品目的：以签到、Arena、盲盒、答题、Agent Team、任务、活动和 Hub 提升激活与留存，并为管理员提供受控、可审计的战队成员关系修复能力。
- 不变量：`/api/v1/play/*`、`/play`、`/check-in`、`/arena`、`/blindbox`、`/quiz-quest`、`/agent-team` 路由存在；功能按 `play_*` 设置 fail-closed；Hub 聚合待办、余额、活动和图像工作室状态。管理员战队修复必须通过 `/api/v1/admin/play/teams/:id/member-candidates` 预检、`/members` 幂等写入和 `/events` 追踪；移动或显式历史生效时间必须使用 JWT 管理员 TOTP step-up，管理员 API Key 禁止；写入在同一事务锁定用户、来源/目标战队和成员关系，并与结算快照共用战队锁；移动的旧 `left_at` 与新 `joined_at` 完全一致；源/目标事件和审计动作不得保存邀请码或令牌。Token 农场日榜公开汇总必须从已结算日榜 period 和 `play_reward_ledger` 读取，最近发放不暴露邮箱，历史缺失的 rank/token 标记证据不足，不以实时用量推算已结算名次，不能改写旧奖励流水；当前预估不能把昨日已结算榜标为今日排名。签到、答题和盲盒奖励由服务端统一评估邮箱验证、账号年龄、真实调用/充值/订阅信号；未达资格的签到只记录参与、答题和盲盒仍按既有规则产生不可变成长能量，符合条件的奖励由既有功能开关、已发布奖池、次数/余额约束及事务发放控制，不再要求额外 cohort 审批、灰度或预算预留。历史审批数据保留只读追溯，不作为当前发放门槛。中文和英文运行时资源必须保持 key 对称，中文 Play Ops 和 Token 农场不显示英文操作状态或标签。
- 关键位置：`backend/internal/server/routes/play.go`、`backend/internal/server/routes/admin.go`、`backend/internal/service/setting_play_runtime.go`、`backend/internal/service/play_hub.go`、`backend/internal/service/play_admin_team_repair.go`、`backend/internal/service/play_growth_eligibility.go`、`backend/internal/service/play_growth_governance.go`、`backend/internal/repository/play_repo_admin_team_repair.go`、`backend/internal/repository/play_repo_growth_eligibility.go`、`backend/internal/repository/play_repo_growth_governance.go`、`frontend/src/views/user/PlayHubView.vue`、`frontend/src/views/admin/PlayOpsView.vue`、`frontend/src/content/play-features.ts`。
- 冲突策略：保留上游共享支付、用户与用量修复；Play 表、路由、设置和奖励账本不得被移除或绕过。
- 验证：Play service tests、`play_admin_team_repair_test.go`、真实 PostgreSQL `play_repo_team_integration_test.go`、`play_handler_team_repair_test.go`、`play_admin_routes_test.go`、`PlayOpsView.spec.ts`、`admin.play.teamRepair.spec.ts`、`adminPlayOpsParity.spec.ts`、`public_growth_teaser_test.go` 和相关前端 utils tests；线上逐项检查开关关闭和开启状态，并由本地管理员浏览器完成中英文、浅色和深色战队修复验收。
- 签到读取与中枢刷新：真实 Axios 区分 GET 服务/权限/网络失败及关闭，单请求加载与离开后旧响应保护；里程碑绝对目标转换为剩余天数。[P1 状态证据](./archive/completed-tasks/2026-10-checkin-status/README.md)，不改后端规则。
- 签到错误契约验证：`./scripts/test-checkin-contract.sh`（真实 PostgreSQL→HTTP→Axios/Vue）、`CheckInView.errors.spec.ts`（真实 HTTP 错误与超时）；[P1 证据](./archive/completed-tasks/2026-10-checkin-errors/README.md)。UI 按归一化 `reason` 识别重复/资格错误，补签拒绝后刷新；不恢复历史审批门禁、不改奖励规则。
- 答题/盲盒福利合同：`./scripts/test-welfare-contract.sh` 验证真实 PG→HTTP→Axios/Pinia/Vue，包含同 key/并发防重、事务回滚、未知结果重试与按账号隔离；盲盒 DTO 区分未公开与已发布 0 概率。[P1 证据](./archive/completed-tasks/2026-10-welfare-games/README.md)，不改成本、奖种或资格规则。
- 原生自动续期同步：同文档及同会话跨页令牌旋转后更新 Pinia，待提交凭据不供旧页面借用；旧会话请求禁止借新会话重试，正常续期保留答题选择；[P1 独立合同与审查](./archive/completed-tasks/2026-10-auth-refresh/README.md)，不改令牌期限或福利规则。

## FORK-IMAGE-004 图像工作室

- 产品目的：登录用户在控制台内完成模板选图、描述、规格、参考图编辑、估价、持久异步生成、预览、分页和下载。
- 不变量：描述必填且后端返回 `IMAGE_STUDIO_PROMPT_REQUIRED`；生成要求稳定 `Idempotency-Key`；不保存明文 Prompt，只保存 SHA-256 和加密 worker payload；每用户最多 2 个活动任务，支持 partial/cancelled、lease/heartbeat/restart recovery；余额按用户专属有效倍率和参考图输入成本先 hold，已确认 provider 成本的实际收费不超过创建时的每 item hold 快照，再 capture/release；Grok 编辑缺少权威图片输入 token 时按真实参考图尺寸保守结算；引用图和资产写入私有持久卷，所有读取按用户鉴权；任务清理先在同一事务写对象删除 outbox 并删除 metadata，对象失败由 outbox 重试；默认保留 7 天，可关闭自动清理；移动端隐藏客服浮窗。
- 接口与数据：`/api/v1/image-studio/*`；表 `image_studio_jobs`、`image_studio_items`、`image_studio_assets`、`image_studio_references`、`image_studio_job_references`、`image_studio_billing_reconciliations`、`image_studio_object_deletions`、`image_studio_upload_slots`；设置 `image_studio_enabled`。
- 关键位置：`backend/internal/server/routes/image_studio.go`、`backend/internal/service/image_studio*.go`、`frontend/src/views/user/ImageStudioView.vue`、`frontend/src/composables/useImageStudioWorkspace.ts`。
- 冲突策略：网关和计费可吸收上游修复；Prompt 隐私、幂等、任务所有权、持久 job/item、checkpoint、余额预占、引用图私有化、capability 路由、模板字段、规范比例和工作台 UI 不得回退。
- 验证：image studio Go unit/integration tests、真实 PostgreSQL recovery/billing/reference/outbox tests 和前端 gallery/size/workspace tests；线上完成双任务生成、刷新与重启恢复、部分成功、取消、编辑、高级设置、缩略图、分页、ZIP、删除和失败重试。

## FORK-IMAGE-011 Images API、Gateway async 与 Batch 运行时

- 产品目的：为开发者提供行为可预测的同步 Images、单请求异步 Gateway 和多 prompt 持久 Batch，并让管理员直接看到三套图片运行时是否真正就绪。
- 不变量：JSON 接受可选 UTF-8 BOM，空 prompt 在账号选择和上游调用前返回 `400 IMAGE_PROMPT_REQUIRED`；同步 `n=1..10`，不兼容多图字段的通道拆成多个 `n=1` 子请求并按实际成功图片结算，流式只允许 `n=1`；`response_format=url` 必须写入私有结果存储并返回同 API Key 鉴权临时 URL，流式 partial 只返回 Base64 预览、completed 返回临时 URL，存储不可用时返回 `503 IMAGE_RESULT_STORAGE_UNAVAILABLE`；响应公开请求模型、上游模型、请求尺寸和解码后的实际尺寸，不拉伸或伪造 usage。
- Gateway async 不变量：加密请求信封进入 Redis ready/active 队列，由有界 worker 执行；固定加密密钥、owner 范围幂等、queued/processing/terminal Redis CAS、lease/lock 心跳、租约丢失取消上游、终态清除请求信封；worker 使用 task ID 作为稳定请求/计费 ID，订阅上下文恢复失败必须 fail-closed，不能回退余额计费；重启只恢复 queued，无法证明安全的 processing 明确失败。
- Batch 不变量：`BATCH_IMAGE_ENABLED=true` 只有在 PostgreSQL、Redis、队列和 worker 同时就绪时才接受新提交；允许 API 关闭但 queue 继续排空和结算；列表在关闭时仍可读，models 预检区分全局关闭、运行时异常、分组、账号、模型和价格；`Idempotency-Key` 可选，提供时按 owner 唯一并检测请求冲突，提交返回 `202`、`Location`、`Retry-After`；单 item 最多 4、单任务最多 200，5/10 张使用独立 items；Vertex 开关关闭时不得进入 provider registry。
- 运行与文档：`GET /api/v1/admin/ops/image-runtimes/health` 返回 Gateway async、Batch、Image Studio 的存储、数据库、Redis、worker、backlog、最老任务和最近错误；公开 `/docs`、Batch 控制台说明、维护文档和首页 CTA 必须与真实路由及认证边界一致。
- 关键位置：`backend/internal/service/openai_images*.go`、`backend/internal/service/image_task*.go`、`backend/internal/repository/image_task_*.go`、`backend/internal/service/batch_image*.go`、`backend/internal/service/image_runtimes_health.go`、`frontend/src/content/public-docs-data.zh.ts`、`frontend/src/views/user/BatchImageGuideView.vue`。
- 冲突策略：可吸收上游 Images 和队列实现改进，但不得恢复 data URL 伪装、无界 goroutine、半开启运行时、非原子终态、错误订阅计费或文档与生产能力不一致。
- 验证：同步 Images、URL 所有权/过期、流式 URL、Gateway async CAS/lease/recovery、Batch readiness/provider/idempotency 的单元与真实 PostgreSQL/Redis 集成测试，公开文档/首页/Batch 前端测试；生产按 queue 先开、API 后开的两阶段流程提交真实 5 张和 10 张 Gemini Batch。

## FORK-PRICING-005 模型目录展示价和计费隔离

- 产品目的：区分外部官方参考价、本站参考价和真实扣费价，并让模型绑定明确的业务分组。
- 不变量：官方价和本站价只用于目录展示/对比，不参与真实扣费解析；真实扣费来源仍是渠道价、LiteLLM/官方 billing catalog 和 legacy fallback；分组或用户倍率只应用在真实基础价上；`group_ids=NULL` 才允许按平台兼容匹配，非空数组只能进入指定分组；刷新官方价不得覆盖手工本站展示价或渠道价。浏览器目录的唯一规范路径为 `/catalog` 与 `/en/catalog`；根 `GET /models` 保留 OpenAI 兼容 API，未带凭据的 HTML 导航 308 到 `/catalog`，且 API 变体响应必须携带 `Vary: Accept, Authorization`。
- 接口与数据：`site_model_catalog`、`group_ids`、`official_*`、`media_capabilities`、`GET /model-plaza`、NextChat 内部展示元数据和 Admin model catalog APIs；字段级人工锁定迁移为 `251_model_catalog_official_field_sources.sql`，媒体能力迁移为 `260_model_catalog_media_capabilities.sql`。
- 关键位置：`backend/internal/service/model_catalog*`、`backend/internal/service/model_pricing_resolver.go`、`backend/internal/repository/model_catalog_repo.go`、`frontend/src/views/public/ModelsView.vue`、`frontend/src/views/admin/ModelCatalogView.vue`。
- 冲突策略：上游模型能力可合入，但不得将公开参考价重新接入扣费，也不得用 platform 猜测覆盖显式分组绑定。
- 验证：`model_catalog_service_test.go`、`model_pricing_resolver_test.go`、`model_pricing_sync_test.go` 及真实调用抽样对账。

## FORK-DEPLOY-006 分支与 Zeabur 部署

- 上游版本差异以固定范围逐提交登记。PR CI 校验清单覆盖、处置证据与后台同步状态。整版关闭要求精确生产 SHA、CI、健康、关键 API、适用对账与三身份验收。见 [上游同步与发布手册](./UPSTREAM_SYNC_PLAYBOOK.md#版本差异与完成门禁)。

- 产品目的：极速蹬在服务器完成可复现开发与验证，从 `origin/play/main` 触发 Zeabur 构建，并由用户本地电脑完成生产验收。
- 不变量：服务器使用隔离 Git worktree，业务行为执行 TDD 和逐任务规格/代码质量审查；测试、完整构建和 Fork integrity 全通过后才提交并先推送审查分支；完整 GitHub CI 只在目标为 `play/main` 的 PR 上执行一次，普通分支 push 和生产 push 不重复完整测试；确认后以非 rebase、非强推方式进入 `play/main`；只有 `origin/play/main` 触发 Zeabur；官方 Web 与 Android APK 必须能从 `jisudeng.com`、`www.jisudeng.com`、Android WebView 的 `https://localhost` / `capacitor://localhost` 安全访问 `api.jisudeng.com`，不能要求用户手填后端地址；部署 commit 和健康状态确认后，由用户本地电脑浏览器访问 `https://www.jisudeng.com/`，以游客、普通用户和管理员三种身份验收；禁止用本地服务、localhost 或服务器浏览器作为最终验收结论。
- 关键位置：`AGENTS.md`、[服务器开发与生产验收流程](./DELIVERY_WORKFLOW.md)、`scripts/push-github-and-deploy.sh`、`deploy/zeabur.template.yaml`、`deploy/config.example.yaml`、`backend/internal/server/middleware/cors.go`、`.cursor/rules/sub2api-server-only-verify.mdc`、[上游同步手册](./UPSTREAM_SYNC_PLAYBOOK.md)。
- 冲突策略：上游 Docker 文档只作为参考，不能改变极速蹬生产分支和验收入口。
- 验证：服务器完整闸门、PR 单次 GitHub CI、Zeabur 部署 commit/健康状态、官方 Web/Android 来源的 CORS preflight，以及用户本地电脑的游客、普通用户、管理员生产浏览器验收；按风险补充浅色/深色和 API/数据库对账。

## FORK-OAUTH-007 OAuth Cookie 域共享

- 产品目的：`jisudeng.com`、`www.jisudeng.com` 和 API 子域之间的 LinuxDo OAuth 流程共享临时状态 Cookie。
- 不变量：极速蹬域名返回 `.jisudeng.com`；localhost、IP 和未知域名使用 host-only Cookie；安全、HttpOnly 和 SameSite 约束继续沿用认证实现。
- 关键位置：`backend/internal/handler/auth_linuxdo_oauth.go`、`backend/internal/handler/auth_linuxdo_oauth_test.go`。
- 冲突策略：可以吸收上游 OAuth 安全修复，但必须保留域共享函数及测试。
- 验证：`TestOAuthCookieDomain`，线上分别从 apex 与 `www` 发起/完成 OAuth。

## FORK-BPS-021 BPS/Excel 独立授权的 Responses 运行时

- 产品目的：复用已绑定的独立 Excel OAuth，为启用 BPS 的 OpenAI OAuth 账号转发所选模型的 Responses 请求。
- 不变量：只发送选中的 Excel 授权，模型须通过该授权版本的能力目录。网关验证文本、声明的客户端工具和原生图片引用，拒绝不支持的文件、音频、视频及无效历史。本地不执行 OfficeJS。图片上传使用同一授权，附件和续轮状态按会话及授权范围隔离。未启用 BPS 的模型继续使用原路由。
- 关键位置：`backend/internal/service/basispoints/`、`backend/internal/service/openai_excel_bps.go`、`backend/internal/service/openai_excel_oauth_credentials.go`、`frontend/src/components/account/EditAccountModal.vue`。
- 服务层级：BPS 转换前仍执行管理员 Fast 策略；合法兼容值 `auto`、`default`、`priority`、`fast` 不发送给拒绝该字段的 BPS 端点。分组或全局强制规则也不能令 BPS 请求携带该字段。计费不得因请求或上游声明而把未发送的层级记成 Fast；原生 OpenAI 路由不变。
- 验证：BPS 输入验证、工具续轮、图片上传、授权边界、模型准入和流式/非流式缓存计费测试。上线后使用独立 Excel 授权的测试账号核对返回和用量。

## FORK-RISK-013 IP 风险检测与批量注册发现

- 产品目的：在现有 IP 管理域内，以注册 IP 为主信号，结合登录/API IP、UA 摘要、邮箱模板、邀请码/返利码和注册后行为，主动发现批量注册与异常账号簇，并保留可解释证据供管理员复核。
- 工作台不变量：`/admin/proxies` 默认仍进入 IP 资源，并通过 `/admin/proxies/risk` 和 `/admin/proxies/actions` 提供风险检测、证据、关联账号、扫描、策略、处置预览、TOTP、部分结果和安全回滚。所有状态修改必须先生成五分钟 preview token；案件版本或处置输入变化后返回 `risk_action_preview_stale`。单次最多 500 个账号，管理员账号永远受保护，可信老账号、充值账号、历史推断账号和已禁用账号不得默认批量选择。
- 自动化不变量：迁移默认 `auto_block_enabled=false`，上线后先以 Shadow Mode 校准；启用后只允许满足精确证据、多信号族和最少注册数条件的严重案件自动创建 30 分钟注册阻止。自动动作只能针对精确 IP，IPv6 为 `/128`，只阻止继续注册，不阻止登录或正常 API 调用，不自动禁用已有账号、不停用 Key、不永久封禁。人工创建的显式注册阻止策略不依赖自动化开关，风险仓储失败时注册门控 fail-open。
- 人工处置不变量：支持观察、共享网络、白名单、临时/永久阻止注册、停用 API Key、禁用账号、解决、忽略和回滚；启用自动阻止、永久阻止、禁用账号和回滚必须使用管理员 JWT TOTP step-up。案件动作默认只处理精确 IP；IPv6 `/64` 或其他 CIDR 必须由管理员在策略管理中明确创建。回滚只恢复仍保持本次操作写入状态的用户、Key、案件或 IP 策略，不覆盖后续管理员修改。
- 检测不变量：IPv4 按 `/32`、IPv6 按 `/64` 聚合发现；未来自动资格的 IPv6 目标只能是精确 `/128`，且目标 IP 自身至少有 5 个精确注册。注册和 UA 分档各自只取最高分；历史推断、白名单、已知共享网络以及单一注册聚集信号均不能获得自动资格。共享 API IP 只统计先在候选网络注册、随后从该网络调用 API 的关联新账号。
- 隐私与保留：IP 使用 PostgreSQL `inet/cidr`；UA 保存规范化摘要和 HMAC；邮箱模板、邀请码、返利码只保存 HMAC 关联值，不保存原文。空 UA、空邀请码和空返利码不得产生可聚集 HMAC。原始事件默认保留 90 天，案件/扫描/处置审计结构默认保留 365 天。
- 历史证据：只从成功的邮箱注册审计路径 `/api/v1/auth/register` 与 `/api/v1/auth/mobile/register` 推断，并与邮箱和用户创建时间匹配；OAuth 历史不回填。推断证据只供人工查看，不得进入自动动作资格或账号默认选择。
- 告警不变量：严重风险使用现有通知邮件基础设施；同一案件只在首次达到严重等级或等级升级时发送，发送失败恢复通知 claim，避免永久漏报或重复轰炸。
- 关键位置：`backend/internal/service/ip_risk.go`、`backend/internal/service/ip_risk_service.go`、`backend/internal/service/ip_risk_admin.go`、`backend/internal/repository/ip_risk_repo.go`、`backend/internal/repository/ip_risk_repo_admin.go`、`backend/internal/handler/admin/ip_risk_handler.go`、`backend/internal/server/routes/admin.go`、`backend/migrations/214_ip_risk_foundation.sql`、`backend/migrations/215_ip_risk_management.sql`、`frontend/src/features/ip-risk/`、`frontend/src/views/admin/ProxiesView.vue`。
- 冲突策略：可吸收上游认证、审计、IP 解析和后台任务改进，但不得丢失精确注册事件、证据置信度隔离、迁移默认关闭自动化、隐私 HMAC、共享网络/白名单保护、preview/TOTP/管理员保护、安全回滚或 `/admin/proxies` 默认资源页。
- 验证：IP 风险 service/repository/middleware/auth/handler/route/migration 单元测试，真实 PostgreSQL 滑动窗口、`inet/cidr`、共享 API 新账号限定、原子案件写入和历史邮箱注册推断测试；前端路由、筛选、默认选择、扫描轮询、preview、stale、TOTP、部分结果和回滚测试。生产启用自动阻止前仍必须完成至少 24 小时 Shadow 校准。

## FORK-ADMIN-014 管理员用户批量处置

- 产品目的：让管理员在用户管理页对明确选择的账号执行批量禁用或批量软删除，同时保留逐账号结果、误操作保护和可追溯审计。
- 不变量：批量操作只接受最多 500 个明确用户 ID，并支持跨页选择；执行前必须填写原因并生成五分钟有效的服务端影响预览，预览令牌使用域隔离 HMAC 签名，用户状态或待删除 API Key 发生变化后必须返回 `USER_BATCH_ACTION_PREVIEW_STALE`。批量禁用和批量删除都必须通过管理员 JWT TOTP step-up；管理员账号永远受保护，已禁用或不存在的账号安全跳过。删除复用现有用户与 API Key 软删除事务，API Key 先去密钥化，操作完成后清理认证缓存。单个账号失败不得中断其余账号，前端必须展示完成、部分成功和失败结果，并保留失败账号选择以便重试。
- 关键位置：`backend/internal/service/admin_user_batch_actions.go`、`backend/internal/handler/admin/user_handler.go`、`backend/internal/server/routes/admin.go`、`frontend/src/components/admin/user/BulkUserActionDialog.vue`、`frontend/src/views/admin/UsersView.vue`。
- 冲突策略：可吸收上游用户管理和批量编辑改进，但不得绕过预览、TOTP、管理员保护、软删除、认证缓存失效、逐账号结果或审计原因。
- 验证：`admin_user_batch_actions_test.go`、`user_handler_batch_actions_test.go`、`api_contract_test.go`、`admin.users.spec.ts`、`BulkUserActionDialog.spec.ts`、`UsersView.spec.ts`，以及前端 typecheck、lint、design governance、完整测试和 production build。

## FORK-PUBLIC-008 公共页面与可见性

- 产品目的：游客可浏览极速蹬首页、文档、模型价格和 Play 展示，登录用户看到与账号分组匹配的内容。
- 不变量：`/`、`/catalog`、`/en/catalog`、`/docs`、`/en/docs` 和公开 Play 页面存在；`public_models_enabled` 控制游客目录；`available_channels_enabled` 控制登录价目数据而不是恢复用户侧栏“可用渠道”入口；公开接口不泄露渠道密钥、账号或内部定价配置。公开内容页才允许生成 canonical、hreflang、JSON-LD 和 sitemap；控制台、订阅、监控、管理、支付、创作空间及状态页必须显式 `noindex,nofollow`。
- 关键位置：`frontend/src/views/public/`、`frontend/src/content/public-docs-data.zh.ts`、`backend/internal/service/public_model_catalog.go`、`backend/internal/service/setting_public.go`。
- 冲突策略：上游公共设置字段变更需要合并到 DTO 和前端类型，但极速蹬可见性语义优先。
- 首页和状态页共用 `/api/v1/public/status-summary`。累计调用数从持久化 UTC 小时计数生成，日志清理不扣减，已发布快照保持不可修改。计数范围和历史初始化口径见 [首页与公开状态契约](./V182_P1_HOME_STATUS_CONTRACT.md)。
- 验证：public model/catalog、public settings 和 teaser tests，公开状态累计调用数 PostgreSQL 回归测试，以及游客、登录用户、管理员三种身份线上检查。

## FORK-MARKETPLACE-013 AI 模型商城关闭态基础

- 产品目的：为后续多商家模型商城建立默认关闭、可审计演进的控制面基础，同时保持现有网关、钱包、角色和公开页面行为不变。
- 不变量：`marketplace_enabled` 只通过既有 DB settings 读取；独立 Marketplace runtime 在缺失、非法、读取失败或 service 未装配时一律关闭；公开 settings 使用包含该键的单次批量查询，缺失或非法值映射为 `false`，批量 repository error 直接向 API/SSR 传播，不伪造成功响应；API 与 SSR 注入在成功读取时传递同一个布尔值；前端 `FeatureFlags.marketplace` 必须是 opt-in；中文和英文 `marketplace` 资源树递归对称且叶子非空；关闭态使用 404 `MARKETPLACE_FEATURE_DISABLED`；CP1A 不向通用管理员 settings 写入口暴露该字段，不增加第三个全局用户角色，不注册 Marketplace 业务路由，不触碰网关、钱包或计费。
- 关键位置：`backend/internal/service/marketplace_runtime.go`、`backend/internal/service/marketplace_errors.go`、`backend/internal/service/setting_public.go`、`backend/internal/handler/setting_handler.go`、`frontend/src/utils/featureFlags.ts`、`frontend/src/i18n/locales/zh.ts`、`frontend/src/i18n/locales/en.ts`。
- 冲突策略：上游 public settings 结构变化必须同步吸收，但不得把缺值解释为启用、把前端隐藏当作安全边界，或通过全局 `users.role` 表达商家身份。
- 验证：Marketplace runtime、public settings/API/SSR、稳定错误码、FeatureFlags、双语资源测试和 Fork Integrity；CP1A 无可见页面，不需要视觉验收。

## FORK-MIGRATION-009 自定义数据库迁移

- PR #396 已部署向前迁移 `338_api_key_groups.sql` 仅增加额外绑定表/索引，保留旧 `api_keys.group_id` 和全部历史迁移。独立 PostgreSQL 18.1 空库迁移、仓库及并发替换实测36项通过；生产338/schema/checksum已核验。

- 产品目的：保留 Play、品牌默认值、图像工作室、提示词库和模型目录的数据库结构与数据修复。
- 不变量：下列文件名完整存在且已应用文件不可改写；上游出现同数字前缀时允许并存，不能按编号覆盖，例如上游 `181_prompt_audit.sql` / `182_prompt_audit_full_prompt.sql` 与 Fork `181_jisudeng_public_model_pricing.sql` / `182_image_studio_asset_storage.sql` 必须同时保留。上游 `229_plugins.sql`、`230_plugin_artifacts.sql` 与 Fork 同编号迁移按完整文件名并存，插件管理和绑定默认关闭。`259_mobile_video_jobs.sql` 只新增私有视频任务状态，`260_model_catalog_media_capabilities.sql` 只新增可空媒体合同与经过审查的精确模型声明，绝不改写分组、价格、白名单或账号映射。runner 在固定的同一 PostgreSQL session 上获取 advisory lock、执行迁移并校验解锁结果；192/194 的表变更按 runner 白名单分成可恢复短事务阶段，长 backfill/constraint validation 不携带前置 `ALTER TABLE` 强锁；对应 `_notx.sql` 索引继续使用 `CONCURRENTLY`。
- 冲突策略：新增迁移使用新的完整文件名；禁止修改已部署 SQL 的内容来解决冲突。
- 验证：integrity 脚本逐文件检查，部署后检查 `schema_migrations`。

```text
170_play_foundation.sql
171_play_extended.sql
172_play_retention.sql
173_play_vip.sql
174_play_team_affiliate.sql
175_play_campaigns.sql
176_play_campaign_name_i18n.sql
177_marketing_fixes.sql
177_play_quiz_i18n_and_pool.sql
178_phase1_growth_world.sql
179_play_sidebar_defaults.sql
180_site_subtitle_jisudeng.sql
181_jisudeng_public_model_pricing.sql
182_image_studio_asset_storage.sql
183_model_catalog.sql
184_image_studio_asset_url_nullable.sql
185_model_catalog_official_prices.sql
186_model_catalog_billing_lookup.sql
186_model_sync_jobs_repair.sql
187_model_catalog_group_scope.sql
189_restore_growth_rollback_defaults.sql
192_image_studio_persistent_jobs.sql
192_image_studio_persistent_jobs_indexes_notx.sql
193_image_studio_references.sql
194_image_studio_asset_derivatives.sql
194_image_studio_asset_derivatives_indexes_notx.sql
195_image_studio_billing_reconciliation.sql
196_image_studio_job_references.sql
197_image_studio_object_deletions.sql
198_image_studio_upload_slots.sql
199_prompt_library.sql
200_prompt_library_seed.sql
201_prompt_library_public_seed.sql
202_prompt_library_generic_cover_cleanup.sql
203_batch_image_owner_idempotency.sql
205_vip_recharge_bonus_snapshot.sql
206_vip_recharge_legacy_tiers_backfill.sql
207_balance_transactions.sql
207_subscription_plan_product_display.sql
208_image_studio_asset_lifecycle.sql
208_image_studio_asset_lifecycle_indexes_notx.sql
209_play_arena_daily_reward_summary.sql
210_subscription_plan_storefront.sql
210_withdrawable_entitlements.sql
211_withdrawals.sql
212_withdrawals_integer_amounts.sql
213_fund_management_batches.sql
214_ip_risk_foundation.sql
215_ip_risk_management.sql
216_mobile_feedback.sql
217_billing_surcharge_layer.sql
234_play_membership_accounting_and_campaign_audience.sql
235_mobile_feedback_context_and_admin_audit.sql
236_referral_campaign_core.sql
237_mobile_attribution.sql
238_play_membership_operations.sql
239_membership_financial_fk_guard.sql
240_mobile_attribution_referral_campaign_fk.sql
241_play_daily_arena_budget.sql
241_play_growth_competition.sql
241_referral_campaign_single_admin_review.sql
243_play_team_competition.sql
244_play_arena_period_integrity.sql
245_referral_campaign_closure.sql
246_new_user_growth_campaign.sql
248_restore_upstream_daily_subscription_usage.sql
248_usage_logs_audio_token_breakdown.sql
249_live_usage_settlement_outbox.sql
250_model_catalog_tool_capabilities.sql
251_vip_membership_qualification_review.sql
252_bepusdt_payment_contract.sql
253_mobile_app_releases.sql
255_payment_order_coupon_release_processed.sql
256_payment_order_coupon_release_processed_index_notx.sql
259_mobile_video_jobs.sql
260_model_catalog_media_capabilities.sql
262_play_growth_qualification.sql
263_public_status_snapshots.sql
264_public_status_ttft_window_index_notx.sql
265_play_growth_eligibility_orders_index_notx.sql
266_play_growth_reward_snapshot_links.sql
267_public_status_ops_aggregation_watermark.sql
268_play_growth_governance.sql
269_play_membership_manual_contributions.sql
280_subscription_inflight_admission.sql
441_public_status_recorded_requests.sql
```

## FORK-BILLING-010 计费归属与充值联动

- PR #396 多分组候选保持旧单组语义；新请求按当前权限/订阅/模型/端点与倍率选择，WS 在首帧后固定组，Live sideband 从既有 call 的 Key/用户身份恢复并重验原组。所选 GroupID 与订阅沿现有账务路径，不在预留后换组；单位计费不进入文本利润门。回归见 `api_key_groups_selection_test.go`、`gateway_api_key_groups_test.go`、`api_key_groups_test.go`、`openai_gateway_ws_api_key_groups_test.go` 和 `openai_live_multigroup_test.go`；尚待累计候选发布验收。

- 审查中的在途订阅结算（未部署）：OpenAI 入站 Responses HTTP 文本逐次发送复核原订阅/套餐，已准入且已观测用量按原对象与冻结价结算；outbox 保存原命令，恢复不重发、不重定价。自然到期与并发耗尽不豁免，无透支/预约或历史补扣。迁移 280 与完整 PG/race 证据见[限定交付记录](./archive/completed-tasks/2026-10-11-p1-subscription-inflight/README.md)，自动保护为 `Subscription counter acceptance` CI。
- 产品目的：防止 API Key、订阅或批量任务被错误归属到其他用户，保留可独立配置的分组内部手续费，同时让成功充值触发可选 Play boost。
- WS 异常结算：ctx_pool/passthrough 在断流、客户端写失败、取消、容量租约丢失和会话抢占后保留当前未完成轮的已观测用量及归属；已完成轮不重复结算，已计量生成不得重放。缺少上游 response ID 时使用稳定的逐轮私有计费 ID；有输出但无 aggregate usage 不估算 token 或扣款。沿用 observed usage mandatory 队列和同步回退。行为测试：`openai_ws_observed_usage_test.go`、`openai_ws_v2/observed_usage_test.go`、`ws_observed_usage_integration_test.go`。
- 不变量：分组创建和编辑必须显示、回填并提交手续费覆盖、启用、模式和数值四个字段；关闭分组覆盖时沿用全局配置，不能删除或清空已保存的分组值；实际扣款使用 `billed_cost = actual_cost + billing_surcharge_cost`，用户展示的原始用量成本不得被手续费污染。扣费前验证 API Key 与用户归属；订阅扣费验证订阅所有者；余额冻结同样验证归属；NextChat Web 和 Android 只能通过登录用户 JWT 换取该用户名下的受管 API Key，并按用户允许分组返回模型/余额/API Key 权限，不能暴露其他用户密钥；粘性会话种子按 API Key 隔离；模型目录参考价不能覆盖真实渠道计费；支付订单完成后再授予 recharge boost，boost 失败不得回滚已完成充值；`frozen_balance` 只代表图片/任务预留，提现冻结必须写入独立 `withdrawal_frozen_balance`；可提现权益通过 `withdrawable_entitlements` 和 immutable allocation 流水对账；用户提现默认关闭，只有 ready 用户可启用；提现申请必须锁定成熟权益批次，取消、拒绝和退款必须恢复原批次；提现金额和提现规则金额必须为整数；充值退回必须走独立 `balance_fund_batches` / `fund_refund_requests` 批次和审核流程，真实线上/线下充值可退未消费整数部分，赠送/首 30/兑换码赠送默认不可提现也不可退；管理员审批、读取完整收款资料和线下打款登记必须使用 JWT 管理员 TOTP step-up，管理员 API Key 禁止。
- 关键位置：`backend/internal/repository/usage_billing_repo.go`、`backend/internal/service/gateway_usage_billing.go`、`backend/internal/service/billing_surcharge.go`、`backend/internal/service/gateway_service.go`、`backend/internal/server/routes/nextchat.go`、`backend/internal/service/payment_fulfillment.go`、`backend/internal/service/play_recharge_boost.go`、`backend/internal/service/withdrawable_ledger.go`、`backend/internal/service/withdrawal.go`、`backend/internal/service/fund_management.go`、`backend/internal/service/fund_batches.go`、`frontend/src/views/admin/GroupsView.vue`、`frontend/src/views/user/WalletView.vue`、`frontend/src/views/admin/AdminWithdrawalsView.vue`、`frontend/src/views/admin/AdminFundsView.vue`。
- 冲突策略：上游支付状态机和安全修复必须合入；归属校验、真实计费优先级与充值后 Play 联动必须保留。
- 验证：`GroupsView.surcharge.spec.ts`、usage billing unit/integration tests、session hash tests、model pricing tests、payment lifecycle tests、NextChat mobile bootstrap/group switch route tests；线上以管理员中英文分组页面核对回显/保存，并以测试订单检查余额到账和 boost 状态。

- OpenAI 额度读取边界：普通 OAuth 用量、force、batch 和渠道 quota 监测复用只读 `/wham/usage`，不得发起 Responses 生成探针或通知自动消耗 reset credits；失败不回退生成，缺窗口保持未知。spendable credits 余额、5h/7d 使用率、reset 次数分别保存；后台读取不伪造用户收费 usage。显式手动模型测试仍是主动生成操作。
- 额度并发边界：force 绕过已完成缓存，并在在途普通读取完成后启动共享后继刷新；同账号读取串行至持久化结束。等待者取消相互隔离，共享只读调用独立限时 20 秒（含准备/持久化）；调用方取消不负缓存，真实上游错误仍缓存 1 分钟，成功仍缓存 10 分钟。父/影子账号以各自 ID 隔离。`account_usage_concurrency_test.go` 以无网络 fake transport 和确定性并发验证。
- 额度读取验证：`account_usage_readonly_test.go` 的隔离 fake upstream 覆盖入口、缓存、失败和零生成/重置请求；`openai_quota_readonly_contract_test.go` 防止查询 handler 重新通知 reset；`AccountUsageCell.spec.ts`、`AccountsView.lite.spec.ts` 防止被动快照强制刷新循环和本地缓存陈旧。`OpenAIQuotaResetCell.spark_shadow.spec.ts` 覆盖同 ID 点数快照同步、含未知值的新鲜度排序、切号/卸载迟到响应及零额外查询/重置。

模型/分组倍率通过专用管理员设置合同 `model_billing_config_v1` 适配上游 #570，默认关闭。匹配计费 API Key 的分组，token 用户费用、余额/订阅及 Key 配额采用同一冻结倍率；发布价格、账号成本、非 Token 媒体/搜索附加费和历史账务保持各自原有合同。设置保存使用 revision CAS；旧客户端省略分组范围不得静默改成全局。对应覆盖见 `model_billing_*test.go`；开发候选不代表已部署。

## FORK-REWARDS-015 优惠券、日卡与支付结算

- 产品目的：让 Play 奖励可安全发放优惠券，并让日卡保持一次性日额度语义，不因支付回调、重试或跨日重置重复发奖或重复扣费。
- 不变量：优惠券钱包、奖池和模板按用户隔离；订单创建在同一事务锁定优惠券并固化结算快照；重复支付回调最多消费一次，晚到的取消/失败回调不能逆转已完成订单；旧的未支付终态优惠券订单只按最旧优先分批对账一次，订单条件认领、优惠券释放和 `coupon_lock_release_processed_at` 标记在同一事务提交并保留原 `updated_at`；lock mismatch、已使用和优惠券不存在只标记旧订单，不改变优惠券当前状态，也不计入实际释放数；其他错误回滚并保留下轮重试资格；日卡在有效期内只拥有一次日额度，跨零点、手动窗口逻辑和请求重放都不得再发放额度。
- 关键位置：`backend/internal/service/coupon_service.go`、`backend/internal/service/payment_coupon.go`、`backend/internal/service/payment_order_lifecycle.go`、`backend/internal/service/play_coupon_rewards.go`、`backend/internal/service/user_subscription.go`、`backend/internal/service/subscription_service.go`、`backend/migrations/255_payment_order_coupon_release_processed.sql`、`backend/migrations/256_payment_order_coupon_release_processed_index_notx.sql`、`frontend/src/components/coupon/`。
- 优惠码扩展：模板自动生成默认关闭的共享领取码；人工与领码共用每人上限，玩法奖励保持独立规则。管理员按固定预览名单事务发放，重复确认返回原批次；用户领取和单券查询只使用登录主体。旧模板回填不改已有券/订单，关闭领取不作废券，退款统计复用支付币种舍入且优惠不退现金。实现与回归见 `coupon_campaign.go`、`coupon_campaign_integration_test.go`、`coupon_campaign_routes_test.go` 和现有券包/结算组件；开发候选不表示已上线。
- 界面合同：模板总发放上限覆盖全部来源，优惠码上限仅统计领码且仍受模板库存约束；用户券包及结算冷启动须独立加载五种券状态文案，不依赖管理员语言包。回归：`frontend/src/i18n/__tests__/couponColdLocale.spec.ts`。
- 冲突策略：可吸收上游支付状态机、订阅和用量修复，但不得绕过优惠券锁、结算快照、支付幂等或日卡一次性额度判断。
- 验证：coupon wallet/reward/payment lifecycle tests、`payment_order_coupon_release_processed_migration_test.go`、`user_subscription_daily_quota_test.go`，以及用户支付页、钱包、盲盒和答题的本地浏览器验收。

## FORK-MEMBERSHIP-016 会员资格与 VIP 配置

- 产品目的：以成功实付的 CNY 订单形成可审计会员资格，并允许管理员通过受控预览和 TOTP 发布 VIP 配置。
- 不变量：资格金额从支付结算快照读取，退款或非 CNY/不完整快照不能伪造贡献；会员投影失败不能回滚已完成订单；VIP 配置先预览再发布，发布和涉及资金/资格的管理员操作保持 JWT TOTP step-up 边界。
- 关键位置：`backend/internal/service/membership_reconciliation.go`、`backend/internal/service/payment_membership_qualification.go`、`backend/internal/service/play_vip.go`、`backend/internal/repository/play_repo_membership.go`、`backend/internal/server/routes/admin.go`、`frontend/src/components/admin/play/AdminMembershipOperations.vue`。
- 冲突策略：保留上游订阅、退款与支付安全修复，同时保护本地会员资格来源、历史账务和 VIP 发布审查链。
- 验证：membership reconciliation、payment qualification、VIP tier 和 PostgreSQL migration tests；线上以测试订单、退款和管理员预览/发布分别对账。

## FORK-MOBILE-017 NextChat 移动协议与归因反馈

- 产品目的：移动端只使用登录用户 JWT 获取受管会话与可用分组，反馈和归因信息保持最小化、可审计和不可伪造。
- 不变量：NextChat mobile bootstrap/group switch 必须校验 JWT，绝不向前端返回受管 API Key 明文；聊天、图片与视频受管会话相互隔离，视频任务只能使用已固定的 video-purpose 执行身份，绝不回退到聊天或图片 Key；`/api/v1/mobile/video/*` 复用权威可调度模型、分组授权、映射、价格和适配器检查，缺条件时返回诊断而不是静默空分组；归因 token 必须服务端验签并只保存摘要，反馈诊断只保存白名单字段。
- 关键位置：`backend/internal/server/routes/nextchat.go`、`backend/internal/server/router.go`、`backend/internal/server/routes/auth.go`、`backend/internal/service/mobile_attribution.go`、`backend/internal/service/mobile_feedback.go`、`backend/internal/service/mobile_video_*.go`、`backend/internal/server/routes/play.go`。
- 冲突策略：可合并上游认证与网关兼容修复，但不能降级 JWT 边界、泄露 API Key、混合聊天/图片/视频会话、让目录声明绕过调度或价格检查，或放宽诊断隐私。
- 验证：NextChat mobile route、视频 bootstrap/分组隔离/执行身份测试、mobile attribution 和 feedback service tests；Android/WebView 端的最终验收仍由用户设备完成。

## FORK-LIVE-SETTLEMENT-018 实时用量结算 outbox

- 产品目的：实时会话终止后的用量结算可恢复、可重试且不保存敏感请求载荷。
- 不变量：结算任务经数据库 outbox 入队，claim/retry 必须持有正确 lease；重启后可恢复，成功后释放 lease；迁移和数据表不得保存 prompt、API Key 或响应正文。
- 关键位置：`backend/internal/repository/live_settlement_outbox_repo.go`、`backend/internal/service/openai_live_settlement_outbox.go`、`backend/migrations/249_live_usage_settlement_outbox.sql`。
- 冲突策略：吸收上游用量审计和网关恢复修复时，保留 outbox 的幂等、lease 所有权与隐私边界。
- 验证：live settlement repository/unit/integration tests，以及真实会话终止后的余额与 usage log 对账。

## FORK-SETTINGS-019 管理系统设置完整性

- 产品目的：保持 `/admin/settings` 的前端控件、设置 DTO、保存载荷和中英文 locale 同步，避免上游同步在没有文本冲突时静默丢失现有设置面。
- 不变量：注册域名额度、五个平台账号自动停调阈值、Codex 手填版本/自动同步/只读同步版本，以及腾讯和阿里云验证码的安全配置状态必须一起存在。Codex 同步版本只读，不能进入更新载荷；验证码密钥只允许密码输入和“已配置/留空保留原值”状态，不能回显或因空值覆盖。阈值必须归一化为 `1-100`，`100` 表示关闭全局自动停调，单账号覆盖优先级保持不变。
- 关键位置：`frontend/src/views/admin/SettingsView.vue`、`frontend/src/api/admin/settings.ts`、`frontend/src/views/admin/__tests__/SettingsView.spec.ts`、`frontend/src/i18n/locales/zh/admin/settings.ts`、`frontend/src/i18n/locales/en/admin/settings.ts`、`scripts/check-fork-integrity.sh`。
- 冲突策略：后续上游同步若触及 `SettingsView.vue`、设置 DTO 或设置 API，必须在 PR 中给出上游新增/删除控件与最终合并树的对照表；任何未保留控件必须放入显式允许清单并说明理由，不能只以无冲突合并作为依据。
- 验证：`SettingsView.spec.ts` 覆盖加载、保存、阈值边界、只读 Codex 同步值和密钥遮蔽；route locale 冷访问和管理员权限测试保持通过；生产一致隔离环境再做 GET/PUT、重启持久化与中英文界面验证。

## v0.2.13 同步决策（`sync/upstream-20261003`）

原则：Fork 功能优先；上游 bug/安全修复吸收；功能重叠保留 Fork；上游纯新增功能吸收。

| 领域 | 上游变化 | 决定 | 影响条目 |
| --- | --- | --- | --- |
| 充值赠送 | 新增按金额阶梯赠送（`payment_recharge_bonus_*` 设置、`RechargeBonusTierEditor`、订单金额剔除赠送） | 保留 Fork VIP/活动报价，不启用上游阶梯赠送 UI；`bonus_amount` 列由 Fork 报价 `SetBonusAmount(rechargeQuote.BonusAmount())` 填充；不合入 `paymentOrderAmountWithoutBonus`。设置 API 类型保留上游可选字段以兼容后端 DTO，但管理端不渲染、不提交 | FORK-REWARDS-015、FORK-MEMBERSHIP-016 |
| 图片/Gemini | 新增参数校验错误码、驱动模型改为 `gpt-5.6-luna` | 吸收校验错误码；保留 Image Studio 托管计费分支 `CheckImageStudioManagedEligibility`、`IMAGE_RESULT_STORAGE_UNAVAILABLE` 503 与驱动模型 `gpt-5.4-mini` | FORK-IMAGE-004、FORK-IMAGE-011 |
| CC Switch 导入 | 端点拼接调整 | 保留 Fork：主页使用归一化根地址，Codex 端点为 `${root}/v1`；antigravity 规格按此调整 | FORK-ADMIN-014 |
| 日期范围选择器 | 预设需二次确认 | 保留 Fork：预设点击立即生效 | FORK-UI-012 |
| 批量操作 | 用户 API Key 页新增批量选择；管理员用户页新增批量删除 | 用户 KeysView 不引入批量选择；管理员 UsersView 批量删除并入 Fork `BulkUserActionDialog` | FORK-ADMIN-014 |
| 平台 | 新增 `typesafe` 平台 | 吸收（共 6 个平台），自动停调阈值与平台额度表随之覆盖 | FORK-SETTINGS-019 |
| 仓库卫生 | `.gitignore` 调整、发布工具 | 保留 Fork `.gitignore` 白名单并吸收上游新增条目；保留 `docs/ANTIGRAVITY_ATTRIBUTION_429.md`；吸收 `.github/release-tools` | — |
| Composite 兼容图片 | 新增 composite 分组经 OpenAI 兼容 API Key 账号出图的端到端测试，假定 Gemini 图片模型原样透传 `/v1/images/*` | 保留 Fork：OpenAI 兼容账号上的 Gemini 图片模型转译为原生 `generateContent`；上游测试桩改为按 Gemini `inlineData` 应答，并改用 data URL 避免测试外网抓取，路由、能力围栏与用量计费断言保持不变 | FORK-IMAGE-004 |
| 测试 | `apiKeyQuotaUpdaterStub` 仅在 `unit` 标签文件中定义 | 移至无标签的 `gateway_usage_billing_simple_mode_test.go`，保证所有标签组合可编译 | — |
| 设置 DTO | — | 修正冲突解决时误写的 JSON 字段 `openai_advanced_scheduler_effective_weight_error_rate`（API 契约测试覆盖） | FORK-SETTINGS-019 |

`/admin/settings` 对照（FORK-SETTINGS-019）：

| 控件/字段 | 来源 | 最终合并树 |
| --- | --- | --- |
| 注册域名额度、五平台自动停调阈值、Codex 版本三件套、腾讯/阿里云验证码密钥状态 | Fork | 全部保留；阈值表扩展到 `typesafe` |
| OpenCode Go 用量全局设置（`opencode-go-usage-global-*`） | 上游新增 | 吸收 |
| Claude Code 客户端版本/自动同步、Cyber Policy 用户白名单 | 上游新增 | 吸收 |
| OpenAI OAuth 调度倍率可为空（去掉 `required`，`null` 表示使用账号自身倍率） | 上游修复 | 吸收 |
| 充值阶梯赠送编辑器 | 上游新增 | 显式不保留（见上表充值赠送） |

## FORK-REQUEST-LEDGER-020 持久请求台账

- 产品目的：受管请求从入口就有可审计证据，拒绝、取消、断流和崩溃后未知消费可被查到并归因。
- 不变量：私有请求 UUID 在鉴权前提交；发送前提交 attempt；执行/用量/结算为独立状态轴；身份与调度/凭据母账号可追溯；未知用量不是零费用；不更改原计费策略和幂等键，不补造历史或补扣。只存必需元数据与安全枚举，不存 key、正文或任意上游错误文本；用户 SQL 只能读自己的记录。
- 关键位置：`backend/internal/requestledger/`、`backend/migrations/275_gateway_request_ledger.sql`、`backend/migrations/276_gateway_request_correlation.sql`、`backend/internal/handler/request_ledger_handler.go`、`frontend/src/views/shared/RequestLedgerView.vue`。
- 冲突策略：保持持久入口早于 auth/限流/读取 body，保持实际发送前的门禁；WS 合并复用逻辑 turn 和计费上下文，不重做 settlement。旧版本不写新表，回滚期间新请求覆盖会中止，已有记录不删除。
- 计费目标绑定：Prepare/Verify 对冻结的 subscription/entitlement ID 使用 NULL-safe 精确匹配；旧 fingerprint 与 live/archive 精确重放保持不变。旧 NULL 不作通配，已有 dedup 却缺 link 时不得据新输入补造目标归属；不回填历史或补扣。完整迁移回归与兼容边界见[冻结绑定修复记录](./archive/completed-tasks/2026-10-11-frozen-billing-binding/README.md)。
- P0 精确关联：服务端 attempt UUID 与进程内不可伪造 Receipt 关联原 Ops ID；上游标识仅有界证据，禁止作为计费去重键。旧 attempt 没有证据时保持为空；诊断表/锁失败不能阻断已观察真实 usage 的原结算。管理员双向跳转，用户仅本人 UUID。迁移 276 只增表/索引，不改历史 checksum 或回填。
- 标识冲突诊断（本分支候选）：每namespace仅保留首值与首次不同值的受控来源/字段/event/time和精确attempt UUID，复用原异步有界写入，不增加请求同步DB往返。快照完整性始终unknown，旧flag不清、缺失不等于无冲突；独立管理员128项seek子资源不影响原详情。图片failed/incomplete的response.id只进入response namespace，公开错误/重试不变。迁移281仅增默认空JSONB与4096字节约束，NOWAIT/短时限，旧writer兼容，无历史回填。保护见identifier_diagnostics/identifier_process/identifier_http/identifier_migration及identifier_namespace测试与CI必需用例；[证据与未完成范围](./archive/completed-tasks/2026-10-11-identifier-diagnostics/README.md)。
- Batch 精确钻取（关联 `FORK-IMAGE-011`）：原 capture 成功后，以单语句只读核验任务归属及全部冷热指纹，再认证新 usage 的指纹与已结算金额；真实金额和图片数始终保留。核验限时 1 秒，缺失 reader、查询失败或冲突仅留下审计缺口，不阻断 usage、不重复 capture，completed 重试也不猜补。task、owner/key、capture request 与 dedup/archive 指纹一致才关联 usage。共享批次结算不代表每次入口/worker 再次扣款；缺失 usage/旧指纹不补猜，不改冻结价格、capture/release 或公开提交规则。迁移 `277_batch_image_ledger_reconcile_index_notx.sql` 仅新增并发部分索引，按索引先选最多 1000 候选再验证证据；中断建索引复用既有恢复机制。
- HTTP 文本选路证据（候选分支，未部署）：`openai_compatible_http_text_v1` 记录实际首个 veto，selection 与 attempt 分号；128条/32KiB有界异步明细，丢证据显示 incomplete，源已预过滤始终保留标记。独立管理员只读子资源，不修改调度或结算；迁移279只增量，旧 writer 保持 not_recorded。验证及范围见[路由证据记录](./archive/completed-tasks/2026-10-11-routing-evidence/README.md)，UI/非HTTP文本协议未覆盖。
- Batch 验证：真实 HTTP/PG 的 capture→usage→详情、失败重试、断连、并发/幂等、归属隔离、归档凭据与无 task 扫描上限，以及用户/管理员实际构建资源；见[本批证据](./archive/completed-tasks/batch-image-ledger/README.md)。合法零 capture 凭据测试不证明既有公开零价格跳过 hold 路径已修复；生产验收状态仅见交接快照。
- 详情分页：摘要与 attempts/billing/wallet/管理员 diagnostics 独立读取，先限制来源候选再复用原证明；每页最多100个认证候选，额外1个来源候选只判断后续页；wallet每个有界task最多展开3个操作，空中间页继续携带游标。游标绑定请求/用户/角色/集合，不代替鉴权。固定成员遍历不漏不重，实时新增、迟到证明与状态变化需刷新；不声称固定快照。旧详情只有在有界预算内确认完整才成功，否则409/PAGINATION_REQUIRED。迁移278仅新增task来源seek并发索引及既有中断恢复；无计费或历史数据修改。行为保护见 `detail_pagination_integration_test.go`、`detail_page_index_integration_test.go`、`migrations_runner_detail_page_integration_test.go` 与前端分页交互/API测试；完成证据见[分页记录](./archive/completed-tasks/ledger-detail-pagination/README.md)，开发/生产状态仍以交接快照为准。
- 详情会话隔离：使用共享auth的稳定身份，退出/换号/同账号重登同步清除私有内容并取消旧读取；正常续期保留页面与游标。同身份publishing有界等待5秒，ready恢复原操作，超时可重试；不同区域与关闭重开使用独立序号守卫。保护见真实HTTP会话测试及分页归档中的实际构建浏览器证据。
- 管理员选路详情接线（#359已正式合入，UI草稿待审）：独立只读routing区域使用既有详情会话守卫；六种完整性状态、候选范围/覆盖版本/省略数均保留，首个已记录veto只按已知版本白名单和返回顺序识别，观察事件不升级为拒绝。0候选不证明分组无账号，selected不证明forward；20事件本地分页不冒充API游标，失败不拖垮账单/用量。普通用户不挂载或调用此管理员资源；无计费/迁移/历史回填。保护见 `RequestLedgerView.routing.http.spec.ts`、`requestRouting.spec.ts`；依赖状态与验证边界见[接线记录](./archive/completed-tasks/admin-routing-detail/README.md)。
- 验证：`requestledger` 真实 PG/进程终止测试、真实注册路由拒绝矩阵、HTTP API 角色/分页测试、Responses 多轮 WS、billing rollback/dedup、前端未知消费/刷新测试；范围和未覆盖协议见归档规格。补充 `correlation_integration_test.go`、`request_ledger_ops_integration_test.go` 与 WS late/drain/重试隔离测试。保留策略仅新增、不自动删除。

## FORK-AUDIO-022 阿里云语音协议适配

- 产品目的：阿里云 API Key 账号使用既有 OpenAI 语音入口服务用户；填写兼容模式地址即可按官方域名识别适配，不依赖账号显示名称。
- 不变量：保留鉴权、分组模型限制、账号调度、并发与分组语音计费；非阿里云上游继续原样转发。`qwen-audio-3.1-tts-plus/next` 转换到 SpeechSynthesizer，返回音频字节；Filetrans 支持文件上传或 `file_url`，提交、限时轮询并转换最终结果；Realtime 转到 `/api-ws/v1/realtime`，适配 Agents 会话/事件、工具与 24→16kHz 输入 PCM。
- 安全边界：上传与下载不携带账号密钥；签名上传禁止重定向，结果下载逐跳拒绝私网；原生 API 禁止携密钥重定向。已受理的识别任务不因轮询/下载失败再次提交，客户端断线后继续有界收集用量。沿用分组语音价格，不把官方 Token 定价直接作为平台售价。
- 关键位置：`backend/internal/service/aliyun_audio.go`、`aliyun_realtime.go`、`openai_audio.go`；保护：`aliyun_audio_test.go` 和既有 OpenAI 音频回归。
- 边界：同步适配最长等待 5 分钟，结果文件最大 64 MiB；不提供完整 DashScope 原生任务 API、WebRTC/AOQ 或 OpenAI 所有可选音频格式。`tts-next` 是声音生成模型，使用文本描述，不支持系统音色 ID。
- 发布与用户真实 Agents 验收状态见[本次交付记录](./archive/completed-tasks/2026-11-09-aliyun-audio/README.md)，不得据实现或上游探测宣布用户链路已完成。

## 更新规则

1. 新增或改变 Fork 行为时，先更新对应条目；没有对应条目时创建新的稳定 ID。
2. 条目必须至少绑定一项静态检查或行为测试；高风险计费、认证和权限行为必须有测试。
3. 上游同步完成并验证后，更新受影响条目日期；生产/候选状态只更新交接快照，不改写固定分析基线。
4. 定制弃用/移除遵循 [工程交接规范](./PROJECT_HYGIENE.md)：先记录原因、版本、调用方/数据与替代路径，
   明确批准移除后同步登记和失效保护；保留历史决策及必要回归/升级测试，不为绿删失败测试。
