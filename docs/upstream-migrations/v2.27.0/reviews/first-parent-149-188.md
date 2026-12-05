# v2.27.0 上游差异审计：first-parent 序号 149–188

审计日期：2026-12-05（Asia/Shanghai）

## 审计基准与判定规则

- 范围来自 `docs/upstream-migrations/v2.27.0/v2.21.2-first-parent.tsv` 的物理行号 149–188，恰为 40 个提交。
- 当前分支/HEAD：`sync/upstream-v2270-clean` / `69538c61adc6b5f1e7f3dc9b8aeee95dfd861d6b`。
- 锁定上游目标：`e51db71ff7dceea1b343ad39bf48e84c0fb1ce95`（v2.27.0）。
- 对照了每个 SHA 相对 first parent 的文件清单、目标树与 HEAD 的受影响文件，以及 HEAD 中实现/接线。所有 40 个 SHA 都不是当前 HEAD 的祖先；不能单靠提交祖先关系认定已迁移。
- 终态含义：`migrated` = 可由当前生产实现直接确认该提交的实质改动已存在；`equivalent` = Fork 的不同设计有明确等价行为证据；`approved_exclusion` = 版本标记等历史变更已被目标版本取代；`partial` = 仍有实质差异、接线或验证证据缺口。这里没有仅因“代码看起来相似”而标 `equivalent`。
- 本轮只读静态审查，未执行测试、构建、迁移或运行时验证。列出的测试文件是可复核证据，不代表本轮已通过测试。没有修改代码或 `dispositions.json`。

## 逐项审查

### 149 — `496ee2b193e5d1df060e94605bb473435c042a0e` — #1004 账号使用统计小计驱动渠道利润聚合

**建议终态：`partial`**。利润报表和财务事件/rollup 主体存在，但多个上游改动文件在 HEAD 与目标树间仍不同，尚不能证明聚合边界、渠道利润归属及所有小计查询合同一致。虽然核心 rollup 文件及 migration 与上游字节相同，不能据此覆盖 handler/service/UI 与其他聚合查询差异。

证据：`backend/internal/repository/account_usage_financial.go`、`backend/internal/repository/profit_operations_account_usage.go`、`backend/migrations/393_account_usage_financial_rollups.sql`（与目标树相同）；`backend/internal/handler/admin/profit_operations.go`、`backend/internal/repository/dashboard_aggregation_repo.go`、`backend/internal/repository/profit_operations.go`、`backend/internal/repository/upstream_operations.go`、`backend/internal/repository/usage_log_repo_stats.go`、`backend/internal/service/dashboard_aggregation_service.go`、`backend/internal/service/profit_operations.go`、`backend/internal/service/upstream_operations.go`、`frontend/src/api/admin/profitOperations.ts`、`frontend/src/components/admin/operations/ProfitAnalytics.vue`、`frontend/src/i18n/locales/{en,zh}/profitOps.ts`（与目标树不同）；上游集成证据：`backend/internal/repository/profit_operations_account_usage_integration_test.go`。

### 150 — `c76d8d3de146408e35b79814955088b355c66135` — #1005 业务 Key 倍率探测超时后继续独立查询余额

**建议终态：`partial`**。当前已有独立余额探测及余额/倍率展示能力，但 `upstream_balance_probe.go`、`upstream_billing_probe.go`、Accounts API 与上游实现不同。当前测试中有慢业务 Key 场景，然而仅凭该测试名和不同实现无法静态确认上游变更所要求的独立超时、失败隔离及余额请求继续执行合同完整一致。

证据：`backend/internal/service/upstream_balance_probe.go`、`backend/internal/service/upstream_billing_probe.go`、`frontend/src/api/admin/accounts.ts`；`backend/internal/service/upstream_balance_probe_test.go`（含 `TestUpstreamBalanceProbeSlowBusinessKeyQuota`，应核对具体断言）；上游新增/更新测试：`backend/internal/service/upstream_balance_probe_test.go`、`frontend/src/api/__tests__/admin.accounts.upstreamBillingProbe.spec.ts`。

### 151 — `f88815c26b50c018c06f2de2202b37e78ba4d1ff` — #1008 持久账单恢复扫描越过繁忙前缀

**建议终态：`partial`**。扫描器和投递代码存在，且 `usage_billing_recovery_scan.go`、`usage_billing_delivery.go` 与目标树相同；但 `usage_billing_repo.go` 不同，公平性 PostgreSQL 集成测试缺失。尚未由当前树证实扫描游标、锁竞争、到达新记录及 wrap-around 的整体行为与上游合同一致。

证据：`backend/internal/repository/usage_billing_recovery_scan.go`、`backend/internal/repository/usage_billing_delivery.go`（与目标树相同）；`backend/internal/repository/usage_billing_repo.go`（不同）；目标专测 `backend/internal/repository/usage_billing_recovery_fairness_integration_test.go`（HEAD 缺失）；相关运行路径 `backend/internal/service/usage_billing_recovery.go`（如文件存在，应与目标树及调用链一并复核）。

### 152 — `27cd49712f8715911df01f737c35f994b95912ad` — #1006 网关账号拉取、编辑与保存模型配置

**建议终态：`partial`**。拉取模型 handler、上游模型服务、GatewayModelSettings 组件和编辑入口存在；但后端 handler/service、API 类型、创建/编辑/白名单流程和 Accounts 页面与上游存在差异，且 `platformCatalog.ts` 在 HEAD 缺失。需要逐协议核实模型目录获取、预览/应用、保存和新增账号流程，不能按单组件存在判为等价。

证据：`backend/internal/handler/admin/account_handler.go`（含 `SyncUpstreamModels` 与 preview handler）；`backend/internal/service/upstream_models.go`、`backend/internal/service/gateway_model_catalog.go`；`frontend/src/components/account/GatewayModelSettings.vue`（与目标树相同）；`frontend/src/components/account/{CreateAccountModal.vue,EditAccountModal.vue,ModelWhitelistSelector.vue}`、`frontend/src/composables/useModelWhitelist.ts`、`frontend/src/views/admin/AccountsView.vue`、`frontend/src/api/admin/accounts.ts`；HEAD 缺少 `frontend/src/constants/platformCatalog.ts`；目标契约测试 `backend/internal/handler/admin/account_handler_gateway_models_test.go`、`backend/internal/service/gateway_upstream_models_test.go`、`frontend/src/components/account/__tests__/EditAccountModal.spec.ts`。

### 153 — `a972dba3379bf5dd5d7c22652515facca64f9b05` — #1007 额度拒绝与同账号重试调度合同

**建议终态：`partial`**。`openai_same_account_retry.go` 与目标树相同，表明重试机制主体已存在；但 handler、scheduler、runtime block、gateway 转发及错误处理实现不同，若干上游配额拒绝/重试归属测试缺失。关键是证明 quota failover 与同账号 EOF/会话亲和重试不会冲突，本轮没有此证据。

证据：`backend/internal/service/openai_same_account_retry.go`（与目标树相同）；不同的 `backend/internal/handler/{failover_loop.go,openai_chat_completions.go,openai_gateway_handler.go}`、`backend/internal/service/{gateway_service.go,openai_account_runtime_block_fastpath.go,openai_account_scheduler.go,openai_agent_message_recovery.go,openai_gateway_forward.go,openai_gateway_passthrough.go,openai_gateway_upstream_errors.go}`；HEAD 缺少目标覆盖 `backend/internal/handler/openai_retry_owner_test.go`、`backend/internal/service/openai_agent_quota_failover_test.go`、`backend/internal/service/openai_oauth_eof_affinity_test.go`、`backend/internal/service/openai_same_account_retry_test.go`。

### 154 — `991cd30e2910d5eeb6ab55f6b7fc93e9a494e1a6` — 发布标记 v2.24.2

**建议终态：`approved_exclusion`**。这是被 v2.27.0 取代的历史版本字符串，不需要在目标实现中复现。注意：这只排除该历史 release commit；当前 `backend/cmd/server/VERSION` 为 `0.2.14`，版本展示/发布值与目标 v2.27.0 的一致性仍应由当前版本发布项单独处理。

证据：`backend/cmd/server/VERSION`（HEAD 为 `0.2.14`，目标树为 `2.27.0`）；上游提交仅改此文件。

### 155 — `a91a189f7fc77a9971b1f42890252ecd72ad9b2c` — #1011 修复多协议网关账号连接测试无条件拒绝

**建议终态：`partial`**。多协议 admission 生产逻辑文件与目标树相同，但管理员连接测试 handler/service 与上游不同；上游端到端 timing/diagnostic 测试当前缺失。需证明各协议测试请求按能力准入且不会因通用 admission 被一概拒绝。

证据：`backend/internal/service/gateway_protocol_admission.go`（与目标树相同）；不同的 `backend/internal/handler/admin/account_handler.go`、`backend/internal/service/account_test_gateway.go`、`backend/internal/service/account_test_service.go`；HEAD 缺少 `backend/internal/integration/accountconnectiontiming/gateway_account_connection_test.go`、`backend/internal/integration/accountconnectiontiming/gateway_account_diagnostic_test.go`。

### 156 — `7d84e32316181968c2634b49c4187667b7b5b65c` — #1013 复用 WebSocket 客户端元数据扫描

**建议终态：`partial`**。当前执行作用域函数对 thread、turn metadata、subagent/lane 分别通过 `gjson.GetBytes` 读取 body；上游引入 request-local lookup，允许多个字段复用同一解析/筛查。语义主路径存在，但指定的长请求重复扫描优化未见于当前实现。

证据：`backend/internal/service/openai_ws_execution_scope.go`；上游差异为该文件；相关调用/覆盖 `backend/internal/service/openai_ws_forwarder_ingress.go`、`backend/internal/service/openai_ws_forwarder_ingress_execution_scope_test.go`。

### 157 — `36909316aee2d0b71ac505a986aad62a0707801a` — #1014 Responses 工具 schema Unicode 预扫描

**建议终态：`migrated`**。生产实现 `openai_responses_tool_schema.go` 与锁定上游完全相同，提交的实质扫描范围优化已在当前树中。

证据：`backend/internal/service/openai_responses_tool_schema.go`（HEAD 与目标树相同）；上游边界测试/基准：`backend/internal/service/openai_responses_tool_schema_scan_test.go`、`backend/internal/service/openai_responses_tool_schema_benchmark_test.go`（HEAD 缺失；生产代码可确认，测试证据仍应补跑/补核）。

### 158 — `a03d4a6e10145ffe4ba5c1af113aea8dc95315d6` — #1015 按需校验 Responses Lite 标记所在请求体

**建议终态：`partial`**。当前 `isOpenAIResponsesLiteWebSocketPayload` 先对 JSON 做 `gjson` 标记提取，再进行完整 `gjson.ValidBytes` 校验；上游调整了校验顺序以让无标记的普通负载更快退出，同时有效标记仍必须完整 JSON。当前语义防护存在，指定性能顺序尚未复现。

证据：`backend/internal/service/image_generation_intent.go`；调用/回归测试 `backend/internal/service/openai_lite_mapped_gpt55_test.go`。

### 159 — `05946a9cd81dd04e5d73052a41165fc259e163b7` — #1016 OAuth input array 零拷贝只读视图

**建议终态：`partial`**。当前 OAuth 归一化函数在 `input` 检查处使用 `gjson.Get(openAIWSPayloadStringView(normalized), "input")`，与上游一致地避免复制整个 JSON body 来读取数组；但整个文件与目标树存在后续行为差异，无法从该局部优化推出完整 normalize 合同相同。

证据：`backend/internal/service/openai_gateway_request_body.go`（`normalizeOpenAIResponsesCompatibilityBodyWithOptions` 与 `normalizeOpenAIPassthroughOAuthBody` 的 input 查找）；`backend/internal/service/openai_passthrough_normalization_test.go`。

### 160 — `5f5cd28531ce72584e7e4171c1d90e0a41c858dd` — #1019 Codex metadata JSON view

**建议终态：`migrated`**。当前 identity 重写在读取原始请求对象时使用 `parseRawJSONView(body)`，避免将长历史解码/复制成完整 map；这是该提交的核心生产优化。后续账号身份改写逻辑虽有 Fork 差异，不影响这一读取路径已存在的判断。

证据：`backend/internal/service/openai_codex_account_identity.go`（`applyCodexAccountIdentityClientMetadataRaw`）；回归覆盖 `backend/internal/service/openai_codex_account_identity_test.go`。

### 161 — `7f8eec5a36897c92045e97132abf94030d15a6d6` — #1020 orphan tool output 清理减少分配

**建议终态：`partial`**。当前已采用单个 `contextIDs` map 并按 `len(input)/2` 预分配，分段 append 保留原始区间；这与上游目标一致地减少 map/切片分配。不过生产文件与目标树有 Fork 语义扩展（例如独立命名 function output 保留），且对应性能基准不同，仍需用上游配对/孤儿边界逐项对照，不将局部算法相似直接标成全部等价。

证据：`backend/internal/service/openai_responses_input_compat.go`、`backend/internal/service/openai_responses_input_compat_test.go`、`backend/internal/service/openai_responses_orphan_cleanup_perf_test.go`（HEAD 缺少上游性能基准文件）。

### 162 — `919d111c7f7594de292a32cde53e0785a9fd3bb5` — #1021 连续 JSON 转义字符 ASCII 快速探测

**建议终态：`partial`**。目标提交的 `json_escape_probe.go` 在 HEAD 缺失；未发现可据路径确认的同名 probe 实现。Responses 工具 schema 中的 Unicode 搜索是相邻优化，职责不同，不能作为此项迁移证据。

证据：上游文件 `backend/internal/service/json_escape_probe.go`、`backend/internal/service/json_escape_probe_test.go`；当前相邻但不等同的 `backend/internal/service/openai_responses_tool_schema.go`。

### 163 — `e3a9cc8ded545b2726824a42c12f1b4883db543e` — #1022 WS 转 HTTP 跳过 Grok 专用快照

**建议终态：`partial`**。HTTP bridge 文件在 Fork 中大幅演进且与目标树不同；不能仅由新版本整体含有桥接逻辑证明 Grok 特定长 body 未再复制。上游对应测试文件虽当前存在，但差异审计未证明它覆盖该特定分支。

证据：`backend/internal/service/openai_ws_http_bridge.go`、`backend/internal/service/openai_ws_http_bridge_test.go`、`backend/internal/service/openai_gateway_grok_model_input.go`。

### 164 — `2a65a73f98f000d68b582a1194deaaa571d6e071` — #1023 复用每轮 Responses Lite bridge 判定

**建议终态：`partial`**。`openai_ws_http_bridge.go` 与目标树不同。当前是否将每轮 Lite 判定保存并传入所有后续 bridge 分支，未由文件相同或明确的目标断言证实。

证据：`backend/internal/service/openai_ws_http_bridge.go`、`backend/internal/service/openai_ws_http_bridge_test.go`、`backend/internal/service/image_generation_intent.go`。

### 165 — `4474bb1209b92165cefadd73b840b44e11e4e13f` — #1024 复用 WS 终态输出解析

**建议终态：`partial`**。上游将终态 event 的 output 解析结果复用；Fork bridge 与目标树不同，且新增 `openai_ws_replay_collector_test.go` 本身不足以证明相同的解析复用合同。

证据：`backend/internal/service/openai_ws_http_bridge.go`、`backend/internal/service/openai_ws_replay_collector_test.go`。

### 166 — `20ecc3c21367ce0cae4b05d9a8441bf10e0885e2` — #1025 读取 completed response 避免复制响应体

**建议终态：`partial`**。对应 `openai_agent_message_recovery.go` 在当前树与目标树不同；尚未静态定位可确认替代 `gjson`/只读 view 的终态解析路径。

证据：`backend/internal/service/openai_agent_message_recovery.go`；相关恢复入口 `backend/internal/handler/openai_gateway_handler.go`。

### 167 — `70800992319acfcf755a50e60c623441d33a19fc` — #1026 读取已归一化 bridge tools 而不解码整段会话

**建议终态：`partial`**。Fork 的 `openai_ws_http_bridge.go` 不同；需要确认 bridge 从已归一化的 tools 切片读取，而非再次解码包含全部历史的 body。差异审计未能证明此关键路径等价。

证据：`backend/internal/service/openai_ws_http_bridge.go`、`backend/internal/service/openai_ws_http_bridge_test.go`、`backend/internal/service/openai_gateway_request_body.go`。

### 168 — `5577b785b43551139c7ef75b558198e24a4f9278` — #1027 Grok 无 null 时跳过长请求解码

**建议终态：`partial`**。`openai_gateway_grok.go` 与目标树不同。要确认的具体优化是无待清理 null 时，在解码成通用对象前快速返回；当前服务包含更广的 Grok 请求规范化逻辑，但未能确认该 fast path 保留。

证据：`backend/internal/service/openai_gateway_grok.go`、`backend/internal/service/openai_gateway_grok_test.go`。

### 169 — `220943d85a117d7c80ea029511995f2c02406ca1` — #1028 Grok ModelInput 读取历史避免重复复制

**建议终态：`partial`**。当前 `sanitizeGrokResponsesModelInput` 用 `gjson.Get(openAIWSPayloadStringView(body), "input")` 获取原始 input 片段，避免整份 body 的 []byte->string/历史数组额外拷贝；但随后仍用 decoder 将 input 解码为 `[]any`，且实现与目标树存在变化。建议保留 partial，直到对照基准/大历史路径确认优化意图和分配边界一致。

证据：`backend/internal/service/openai_gateway_grok_model_input.go`、`backend/internal/service/openai_gateway_grok_model_input_test.go`。

### 170 — `c795ca38ba48e8bc1ca5d600f3cf5302884fba5f` — #1029 Grok replay 配对调用只扫描未配对项

**建议终态：`partial`**。当前包含 `pairGrokReplayCallIDs` 和配对逻辑，但文件与目标树不同；本轮没有从完整代码证明队列推进方式与上游对重复 ID、输出先于调用、未匹配输出的行为完全一致。

证据：`backend/internal/service/openai_gateway_grok_model_input.go`（`pairGrokReplayCallIDs`）；`backend/internal/service/openai_gateway_grok_model_input_test.go`（调用/输出乱序及重复配对用例需核验）。

### 171 — `7d8b068da91d7aed6cd589619ab4afc518a79ac4` — #1030 Grok tool intent 扫描不复制请求字段

**建议终态：`migrated`**。核心生产文件 `openai_gateway_grok_cache.go` 与目标树完全相同，目标的工具声明扫描实现已存在。

证据：`backend/internal/service/openai_gateway_grok_cache.go`（HEAD 与目标树相同）；`backend/internal/service/openai_gateway_grok_cache_test.go`。

### 172 — `d15038bf45075e6a094d86170572cf113cae4448` — #1031 多段 Chat Completions 回复单次拼接

**建议终态：`migrated`**。核心 `responses_to_chatcompletions.go` 与目标树完全相同，文本片段拼接优化已存在。

证据：`backend/internal/pkg/apicompat/responses_to_chatcompletions.go`（HEAD 与目标树相同）；`backend/internal/pkg/apicompat/chatcompletions_responses_test.go`。

### 173 — `4e52daede8ba78dbbb7038be2e5ea5c30bfc6cf9` — #1018 API Key 逐条用量查询 API 与「用量 API」页签

**建议终态：`partial`**。用量记录 handler/repository/service、公开 API、前端指南均存在且与目标树相同；但 route/auth/CORS/rate-limit/wire 和用户用量页接线有差异。该功能涉及权限、跨实例游标、导出及公开接口暴露，必须以逐路径鉴权和路由回归证据确认完整，而不能仅按核心文件相同视为全迁移。

证据：相同的 `backend/internal/{handler/usage_records.go,handler/usage_records_csv.go,handler/usage_records_cursor.go,repository/usage_records.go,service/usage_records.go}`、`frontend/src/api/usage.ts`、`frontend/src/components/usage/UsageApiGuide.vue`、`frontend/src/i18n/locales/{en,zh}/usageApi.ts`；不同的 `backend/internal/server/routes/gateway.go`、`backend/internal/server/middleware/{api_key_auth.go,api_key_groups.go,cors.go,regional_api_key_auth.go}`、`backend/internal/middleware/rate_limiter.go`、`backend/internal/handler/{handler.go,wire.go}`、`backend/cmd/server/wire_gen.go`、`backend/internal/service/setting_public.go`、`frontend/src/views/user/UsageView.vue`；上游测试：`backend/internal/server/routes/usage_records_test.go`、`backend/internal/server/routes/usage_records_cross_instance_integration_test.go`、`backend/internal/server/middleware/usage_records_test.go`、`backend/internal/repository/usage_records_integration_test.go`。

### 174 — `cf4e7b5085fa81396ee087282b3913efd88b9595` — #1012 WS retry 首写截止与 SSE quota 类型

**建议终态：`partial`**。`openai_ws_retry_deadline_test.go` 和 retry owner 测试路径在当前树存在，但 handler/runtime block/passthrough/upstream error/ingress 实现与上游不同。必须核实 retry 首写 deadline 和 SSE 类型化 quota 拒绝沿完整调用路径生效。

证据：不同的 `backend/internal/handler/openai_gateway_handler.go`、`backend/internal/service/{openai_account_runtime_block_fastpath.go,openai_gateway_passthrough.go,openai_gateway_upstream_errors.go,openai_ws_forwarder_ingress.go}`；测试/辅助文件 `backend/internal/handler/openai_ws_retry_deadline_test.go`、`backend/internal/service/openai_retry_deadline_test_support.go`、`backend/internal/service/openai_sse_quota_type_test.go`。

### 175 — `519d8ac40a904fd066895abeb12ec2b4a7a2ac57` — #1033 支付回调取消时仍有界完成已验证履约

**建议终态：`partial`**。目标增加 fulfillment 独立 timeout、与回调取消隔离的执行上下文及取消/截止测试。当前 `payment_fulfillment.go` 与目标树不同；静态检索未能证明当前有相同的 `WithoutCancel` + 独立 deadline 语义。

证据：`backend/internal/service/payment_fulfillment.go`、`backend/internal/service/payment_fulfillment_cancellation_test.go`、`backend/internal/service/payment_fulfillment_context_test.go`、`backend/internal/handler/payment_webhook_cancellation_test.go`。

### 176 — `691a36fc39aea4419bc2b114ef76303647dfccd1` — 发布标记 v2.24.3

**建议终态：`approved_exclusion`**。这是历史版本准备发布标记，已被 v2.27.0 目标版本取代，不应作为独立功能回补。当前 VERSION 仍为 `0.2.14`，该事实需要在目标版本/发行一致性条目里另行处理。

证据：`backend/cmd/server/VERSION`（HEAD 为 `0.2.14`，目标树为 `2.27.0`）；上游提交仅改版本文件。

### 177 — `c70b19a302a0640f1cc2e02248d95056e382e6ce` — #1035 业务 Key 分组健康 API 与 Claude Opus thinking 兼容

**建议终态：`partial`**。`channel_monitor_key_health.go` 与核心 handler 与目标树相同，健康服务存在；但路由认证/分组中间件及 Anthropic 转发/响应处理文件不同，无法确认 API 路由暴露、分组权限、regional key 和 Opus thinking 兼容行为完整一致。

证据：`backend/internal/service/channel_monitor_key_health.go`、`backend/internal/handler/channel_monitor_v3_handler.go`（与目标树相同）；不同的 `backend/internal/server/routes/gateway.go`、`backend/internal/server/middleware/{api_key_auth.go,api_key_groups.go,regional_api_key_auth.go}`、`backend/internal/service/{gateway_anthropic_passthrough.go,gateway_forward.go,gateway_upstream_response.go}`；`backend/internal/service/channel_monitor_key_health_test.go`。

### 178 — `06262f699c98b58a53dd872323adbc49f9350b59` — #1036 Claude API Key 转发旧 thinking 模式前校验

**建议终态：`partial`**。`claude55_thinking.go` 与目标树相同，但 count_tokens、gateway forward/request 文件不同；尚无证据说明 API Key 路径先转换 legacy thinking 再校验，并对 400/转发做同样处理。

证据：`backend/internal/service/claude55_thinking.go`（与目标树相同）；不同的 `backend/internal/service/{gateway_count_tokens.go,gateway_forward.go,gateway_request.go}`；`backend/internal/service/claude55_relay_thinking_test.go`。

### 179 — `24cc03b9bb92ff0e03bc9a575c650ce11089fb05` — #1037 编辑账号配置国模线路自动调度测试

**建议终态：`partial`**。repository、service、migration 的自动线路探测主体与目标树相同；但 EditAccountModal、feature notice 和中英文文案不同，用户能否在唯一编辑入口配置/管理自动调度未得到一致性证明。

证据：`backend/internal/repository/domestic_route_probe.go`、`backend/internal/service/domestic_route_probe.go`、`backend/migrations/394_domestic_route_probe.sql`（与目标树相同）；不同的 `frontend/src/components/account/EditAccountModal.vue`、`frontend/src/constants/newFeatureNotices.ts`、`frontend/src/i18n/locales/{en,zh}/admin/accounts.ts`；上游 UI 测试 `frontend/src/components/account/__tests__/EditAccountModal.spec.ts`。

### 180 — `89ef7406ce720b59a03cfef481dffadbbd68bf74` — #1038 官方渠道按采购倍率计算 1× 用量利润

**建议终态：`partial`**。account usage financial / profit repository 与迁移文件相同，但面向管理员的利润 API、页面和文案不同。此提交主要修正成本核算及前端覆盖解释；需确认不同 UI 是否仍呈现官方渠道 1× 成本与缺失覆盖边界。

证据：`backend/internal/repository/{account_usage_financial.go,profit_operations_account_usage.go}`、`backend/migrations/395_account_usage_unit_rate_cost.sql`（与目标树相同）；不同的 `frontend/src/api/admin/profitOperations.ts`、`frontend/src/components/admin/operations/ProfitAnalytics.vue`、`frontend/src/i18n/locales/{en,zh}/profitOps.ts`；上游验证 `backend/internal/repository/profit_operations_account_usage_integration_test.go`。

### 181 — `29aa570ed820808fcaaae42ab75fa1b3e9a6ba67` — #1040 按采购方式核算渠道毛利并标明成本覆盖

**建议终态：`partial`**。采购证据 migration 与 snapshot 主体存在；但 `account_repo.go`、利润查询、成本服务、账号编辑 UI 等不同或缺失。该提交是把采购方式、毛利计算和覆盖范围联动起来的合同，仅有数据库列和 snapshot 文件不够。

证据：`backend/migrations/396_account_profit_cost_evidence.sql`、`backend/internal/service/procurement_cost_snapshot.go`（与目标树相同）；不同/缺失的 `backend/internal/repository/account_repo.go`、`backend/internal/repository/profit_operations.go`、`backend/internal/service/account_cost.go`、`backend/internal/service/account_platform_change.go`、`backend/internal/service/account_update_context.go`、`frontend/src/components/account/EditAccountModal.vue`、`frontend/src/components/admin/operations/ProfitAnalytics.vue`、`frontend/src/api/admin/profitOperations.ts`；集成证据 `backend/internal/repository/profit_operations_account_usage_integration_test.go`。

### 182 — `a2d7226e11a45515cbb809d2f527721edd555aaa` — #1042 按已核实账号采购 Token 基数计算毛利

**建议终态：`partial`**。`397_profit_operations_token_basis.sql`、account usage financial/profit repository 和 procurement snapshot 文件与目标树相同；但 account cost、account repo、采购基数更新路径有差异，且本次上游改动的 `account_platform_change.go`、`account_update_context.go`、`accountPlatformChange.ts` 在 HEAD 缺失。当前无法确认账号编辑、平台切换及历史采购证据回填合同闭合。

证据：`backend/migrations/397_profit_operations_token_basis.sql`、`backend/internal/repository/{account_usage_financial.go,profit_operations_account_usage.go}`、`backend/internal/service/procurement_cost_snapshot.go`（相同）；`backend/internal/service/account_cost.go`、`backend/internal/repository/account_repo.go`（不同）；HEAD 缺少 `backend/internal/service/{account_platform_change.go,account_update_context.go}`、`frontend/src/components/account/accountPlatformChange.ts`；`docs/token-procurement-basis.md`。

### 183 — `d7feb61edabc2858800c78dc0ef963ddb989e9f8` — #1041 恢复告警分组满额账号列表并消除轮询弹窗

**建议终态：`partial`**。Fork 有账号运维视图和规则清单，但上游修改的配置持久化与手动分组服务、AccountOpsView/RuleList 和对应测试均不同。需验证满额组可列出全部账号、轮询不会造成弹窗/重复请求，且保存语义保持一致。

证据：`backend/internal/service/{account_ops_config.go,account_ops_group_manual.go}`、`frontend/src/components/admin/operations/AccountOpsRuleList.vue`、`frontend/src/views/admin/AccountOpsView.vue`、`frontend/src/views/admin/__tests__/AccountOpsView.spec.ts`；上游 CI/evidence `backend/internal/service/account_ops_group_persistence_test.go`、`.github/workflows/account-alert-data-ux.yml`。

### 184 — `d4df77d4553e363ccbac78673f629e49cbeebbc7` — #1043 普通账号编辑保留 API 更新的采购基数

**建议终态：`partial`**。目标修复在普通账号编辑提交时保留已由 API 更新的采购基数，并补 repository intent 与 UI 回归测试。当前 `EditAccountModal.vue` 与目标不同；HEAD 也缺少 `account_extra_intent_integration_test.go`。没有根据工作区当前未提交内容推断实现，按 HEAD 判断仍有缺口。

证据：`frontend/src/components/account/EditAccountModal.vue`、`frontend/src/components/account/__tests__/EditAccountModal.spec.ts`；HEAD 缺少 `backend/internal/repository/account_extra_intent_integration_test.go`；目标联调夹具 `.github/fixtures/pelican-question-e2e/navigation.test.mjs`、`.github/scripts/pelican-question-e2e.mjs`。

### 185 — `baec6982d750de0e956d0af30039b599606a80a8` — #1044 默认启用 API Key 历史 thinking 签名整流

**建议终态：`partial`**。默认服务配置结构声明 API Key 签名整流字段，但 UI 默认值为 false，且 SettingsView 与目标不同；提交还新增历史签名重试测试。当前默认行为与上游标题所述“默认启用”不一致，需核对 settings normalization、默认值落库及 UI 提交。

证据：`backend/internal/service/settings_view.go`（`RectifierSettings` 与 `DefaultRectifierSettings`）；`frontend/src/views/admin/SettingsView.vue`（`apikey_signature_enabled` 初值）；HEAD 缺少 `backend/internal/service/claude_apikey_signature_retry_test.go`；相关重试生产路径 `backend/internal/service/gateway_request.go`。

### 186 — `6caf0da2a19fbdc43ca59b13d54be59d005b0ca5` — #1046 修正非 1× Token 请求采购成本低估

**建议终态：`partial`**。profit repository 和 migration 与目标树相同，但 `account_cost.go` 不同；而该提交正是把非 1× 请求按经核实采购基数换算，核心成本估算差异仍未闭合。目标新增的 integration test 也不在 HEAD。

证据：`backend/internal/repository/profit_operations_account_usage.go`、`backend/migrations/398_profit_operations_nonunit_token_basis.sql`（与目标树相同）；不同的 `backend/internal/service/account_cost.go`；HEAD 缺少 `backend/internal/repository/profit_operations_account_usage_integration_test.go` 的目标版本扩展（文件存在但与目标提交版本不同）；`docs/token-procurement-basis.md`。

### 187 — `c3f5cbde082f8785aaa9eae59ce9e6bc2542706c` — #1048 下线用户流量明细并删除历史流量表

**建议终态：`partial`**。当前 HEAD 仍保留用户流量 middleware、`/usage/traffic` 路由、handler、前端 API 和 `381_user_traffic.sql`；上游已删除采集/查询服务与 UI，并增加删除历史表迁移。`legacy_traffic.go` 是旧文件清理保护，不能证明活动采集与接口已下线。没有明确批准保留该产品功能的决策证据，因此这是未迁移差异。

证据：`backend/internal/server/routes/gateway.go`、`backend/internal/server/routes/admin.go`、`backend/internal/server/routes/user.go`、`backend/internal/server/middleware/user_traffic.go`、`backend/internal/service/user_traffic.go`、`backend/internal/handler/admin/user_traffic.go`、`frontend/src/api/traffic.ts`、`frontend/src/components/usage/TrafficPanel.vue`、`backend/migrations/381_user_traffic.sql`（当前仍在树中）；目标新增 `backend/migrations/398_drop_user_traffic.sql` 在 HEAD 缺失；Fork 文件清理逻辑 `backend/internal/server/legacy_traffic.go`。

### 188 — `aa1985a4f99f25f27dd69b8831f8b1d1953baa7f` — #1049 Claude 历史签名重试保留精确 JSON 数字

**建议终态：`partial`**。当前 `gateway_request.go` 与目标实现不同，且上游数字无损 oracle/回归测试在 HEAD 缺失。签名重试会重新序列化历史内容，必须证明超出 IEEE-754 精度的整数、指数和小数在重试前后保真；一般 JSON round-trip 不能作为证据。

证据：`backend/internal/service/gateway_request.go`、`backend/internal/service/claude_apikey_signature_retry_test.go`（HEAD 有但与目标版本不同）；HEAD 缺少 `backend/internal/service/claude_apikey_signature_numbers_test.go`、`.github/scripts/claude-signature-numbers-oracle.py`；合同说明 `docs/claude-signature-history-retry.md`。

## 建议状态汇总

| 状态 | 数量 | 序号 |
|---|---:|---|
| `migrated` | 4 | 157、160、171、172 |
| `equivalent` | 0 | — |
| `approved_exclusion` | 2 | 154、176 |
| `partial` | 34 | 149–153、155–159、161–170、173–175、177–188 |

## 结论与未验证事项

- 40 项全部完成逐项静态审查建议；不是 40 项全部已与上游对齐。
- 建议 `partial` 的项目应继续逐项 RED/GREEN 或执行针对性调用链核验后，再决定是否可提升状态。尤其是 #1006 网关模型同步、#1007/#1012 retry/failover、#1018 用量 API 鉴权接线、#1040–1046 利润采购口径、#1048 用户流量下线，以及 #1049 精确数值签名历史。
- #1004（序号 149）的 rollup/迁移主体已与上游相同，但管理端/聚合查询文件不同；#1005（序号 150）当前有慢业务 Key 测试场景；这些仍不足以在未核对全部断言与运行时前定 `equivalent`。
- `approved_exclusion` 仅用于被 v2.27.0 覆盖的 v2.24.2/v2.24.3 版本标记。目标树版本 `2.27.0` 与 HEAD `0.2.14` 的差异仍需单独修复/审查，不在这两个历史提交的排除结论之内。
- 本报告未写入 dispositions，不代表账本状态已更新。
