# v2.27.0 upstream audit: v2.21.2-first-parent.tsv entries 229-269

审计日期：2026-12-05（Asia/Shanghai）  
审计范围：`docs/upstream-migrations/v2.27.0/v2.21.2-first-parent.tsv` 第 229–269 项，共 41 个上游提交。

## 审计基线与规则

- 当前工作树：`/data/projects/sub2api-v2270-clean`，分支 `sync/upstream-v2270-clean`，HEAD `69538c61adc6b5f1e7f3dc9b8aeee95dfd861d6b`。
- 上游锁定发布提交：`e51db71ff7dceea1b343ad39bf48e84c0fb1ce95`。
- `dispositions.json` 审计前 SHA-256：`5cb19da20807405b0599c51e77d568ac1b49835f0fca67b168927379e9cddc10`；本报告未修改该文件，也未修改任何账本字段。
- 当前工作树存在既有未提交修改和未跟踪测试文件；因此“当前实现”按工作树可见代码审查，同时明确标记未跟踪证据。未把未验证代码当作已部署或已合并。
- `migrated`：Fork 已实现上游运行时契约，文件/测试可直接证明。
- `equivalent`：通过 Fork 既有抽象实现同一契约，入口或文件组织不同，但没有新增重复入口。
- `approved_exclusion`：提交本身为 release marker 或纯验证资产，不承载需迁移的独立生产契约。
- `partial`：存在可复用实现，但至少有生产调用链、页面/API、关键文件或依赖契约未被当前工作树证明。

## 汇总

| 建议终态 | 数量 | 序号 |
|---|---:|---|
| `migrated` | 26 | 230, 231, 232, 234, 236, 239, 240, 241, 242, 244, 245, 247, 249, 250, 252, 253, 255, 258, 259, 260, 263, 264, 265, 266, 268, 269 |
| `equivalent` | 3 | 248, 251, 254 |
| `approved_exclusion` | 4 | 233, 237, 256, 257 |
| `partial` | 8 | 229, 235, 238, 243, 246, 261, 262, 267 |

## 逐项审计

### 229. `d7c3b23c2c95be0db1f8acf6b3f81ca63e3a0fc5` — 建议 `partial`

- 上游提交：Merge pull request #1103 from Entropy-Enthalpy/fix/protected-codex-http-input
- 上游 first-parent：`c6bcdb314c5788d9c65996c9fbe0e9bf2619ac5d`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_agent_message_recovery.go`, `backend/internal/service/openai_codex_transform.go`, `backend/internal/service/openai_gateway_forward.go`
- 结论：上游新增 Codex HTTP continuation 的 protected input 指纹/指令绑定。当前分支保留了 Codex 转换与恢复框架，但未发现 upstream 的 protectedHistory、nativeInstructions/nativeInputDigest 生产调用链；相关独立上下文代码不能替代该保护契约。
- 当前分支证据：`backend/internal/service/openai_agent_message_recovery.go`; `backend/internal/service/openai_codex_transform.go`; `backend/internal/service/openai_gateway_forward.go`; `backend/internal/service/openai_standalone_context_boundaries_test.go`

### 230. `87fffb49cc765d6422b153f4de51f113a5147252` — 建议 `migrated`

- 上游提交：Merge pull request #1101 from ranxi2001/fix/issue1100-account-usage-read
- 上游 first-parent：`d7c3b23c2c95be0db1f8acf6b3f81ca63e3a0fc5`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/admin/account_handler.go`, `backend/internal/handler/admin/account_today_stats_cache.go`, `backend/internal/handler/admin/snapshot_cache.go`, `backend/internal/repository/account_list_usage.go`, `backend/internal/service/account_list_usage.go`, `backend/internal/service/account_usage_service.go`, `docs/issue1100-account-usage.md`, `docs/screenshots/issue1100/README.md`, `docs/screenshots/issue1100/after/manifest.json`, `docs/screenshots/issue1100/before/manifest.json`, `frontend/src/api/admin/accounts.ts`, `frontend/src/components/account/AccountStatsReadStatus.vue`, `frontend/src/components/account/AccountTodayStatsCell.vue`, `frontend/src/components/account/AccountUsageCell.vue`, `frontend/src/components/admin/account/AccountStatsModal.vue`, `frontend/src/i18n/locales/en/admin/accounts.ts`, `frontend/src/i18n/locales/zh/admin/accounts.ts`, `frontend/src/types/index.ts`, `frontend/src/views/admin/AccountsView.vue`
- 结论：账号今日/生命周期用量批量读取、快照缓存、过期状态和管理员账户页展示均已存在，且有批量 service、repository、handler 与前端组件测试覆盖。Fork 使用自身账户列表结构，但生产契约已落地。
- 当前分支证据：`backend/internal/repository/account_list_usage.go`; `backend/internal/service/account_list_usage.go`; `backend/internal/handler/admin/account_handler.go`; `frontend/src/views/admin/AccountsView.vue`; `frontend/src/components/admin/account/AccountStatsModal.vue`; `frontend/src/components/account/AccountStatsReadStatus.vue`; `backend/internal/service/account_usage_service_batch_test.go`; `frontend/src/components/admin/account/__tests__/AccountStatsModal.spec.ts`

### 231. `a3bde018915cd05de635e05f339f6a24935e8ccf` — 建议 `migrated`

- 上游提交：Merge pull request #1102 from ranxi2001/fix/issue1099-http-ws-quota-20261129
- 上游 first-parent：`87fffb49cc765d6422b153f4de51f113a5147252`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/openai_gateway_handler.go`, `backend/internal/service/openai_gateway_forward.go`, `backend/internal/service/openai_ws_account_rejection.go`, `backend/internal/service/openai_ws_forwarder_v2.go`, `docs/openai-ws-sse-acceleration.md`
- 结论：HTTP→WS/SSE 配额错误在握手、直返和 buffered response.failed 场景的切换逻辑已接入；请求体上限、SSE 加速路由与失败诊断也有当前实现和定向测试。
- 当前分支证据：`backend/internal/handler/openai_gateway_handler.go`; `backend/internal/service/openai_gateway_forward.go`; `backend/internal/service/openai_ws_account_rejection.go`; `backend/internal/service/openai_ws_forwarder_v2.go`; `backend/internal/service/openai_ws_sse_acceleration.go`; `backend/internal/handler/openai_issue1099_test.go`; `backend/internal/service/openai_ws_sse_acceleration_test.go`; `docs/openai-ws-sse-acceleration.md`

### 232. `700b6fee29a59c54d2779f9da86fee3088d8acdc` — 建议 `migrated`

- 上游提交：Merge pull request #1105 from ranxi2001/fix/issue1104-claude-distill-guard
- 上游 first-parent：`a3bde018915cd05de635e05f339f6a24935e8ccf`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/gateway_handler.go`, `backend/internal/handler/gateway_handler_chat_completions.go`, `backend/internal/handler/gateway_handler_responses.go`, `backend/internal/repository/group_anti_distillation_cache.go`, `backend/internal/server/middleware/group_anti_distillation.go`, `backend/internal/service/api_key_group_anti_distillation.go`, `backend/internal/service/claude_group_anti_distillation.go`, `backend/internal/service/gateway_forward_as_chat_completions.go`, `backend/internal/service/gateway_forward_as_responses.go`, `backend/internal/service/gateway_service.go`, `backend/internal/service/gateway_upstream_response.go`, `backend/internal/service/group_anti_distillation.go`, `backend/internal/service/openai_gateway_anti_distillation.go`, `docs/group-anti-distillation.md`, `frontend/src/components/admin/group/GroupAntiDistillationSettings.vue`, `frontend/src/constants/newFeatureNotices.ts`, `frontend/src/i18n/locales/en/admin/overview.ts`, `frontend/src/i18n/locales/zh/admin/overview.ts`, `frontend/src/views/admin/GroupsView.vue`
- 结论：Claude group anti-distillation guard 已覆盖 middleware、API key、Chat/Responses 转发、上游响应识别和管理员分组设置；当前 GroupsView 有唯一设置入口，后端与组件测试存在。
- 当前分支证据：`backend/internal/server/middleware/group_anti_distillation.go`; `backend/internal/service/group_anti_distillation.go`; `backend/internal/service/claude_group_anti_distillation.go`; `backend/internal/service/openai_gateway_anti_distillation.go`; `frontend/src/components/admin/group/GroupAntiDistillationSettings.vue`; `frontend/src/views/admin/GroupsView.vue`; `frontend/src/components/admin/group/__tests__/GroupAntiDistillationSettings.spec.ts`; `docs/group-anti-distillation.md`

### 233. `7282d9c4a787e2932208569f289c537404122e61` — 建议 `approved_exclusion`

- 上游提交：Merge pull request #1106 from ranxi2001/release/v2.26.0
- 上游 first-parent：`700b6fee29a59c54d2779f9da86fee3088d8acdc`
- 上游运行时变更文件（审计索引）：`backend/cmd/server/VERSION`
- 结论：这是 v2.26.0 发布标记提交，只修改上游发布版本文件，不增加独立运行时行为。Fork 的版本来源由自身发布流程维护；建议把该提交作为发布元数据排除，并单独以最终发布版本验收版本显示。
- 当前分支证据：`backend/cmd/server/VERSION`; `backend/cmd/server/main.go`; `scripts/resolve-version.sh`; `docs/upstream-migrations/v2.27.0/README.md`

### 234. `5832d5242ab658207af6be13af3ce1ca1e21354e` — 建议 `migrated`

- 上游提交：Merge pull request #1107 from ranxi2001/fix/qwen4-gemini4-default-pricing
- 上游 first-parent：`7282d9c4a787e2932208569f289c537404122e61`
- 上游运行时变更文件（审计索引）：`backend/internal/service/billing_service.go`, `backend/internal/service/pricing_service.go`, `backend/resources/model-pricing/model_prices_and_context_window.json`, `docs/qwen4-neon-default-pricing.md`
- 结论：Qwen4/Gemini4 Neon 默认价格和别名归一化已进入当前价格解析与内置价格资源，存在专门的 Qwen4 Neon 价格测试，能够验证默认值、覆盖值和未知别名。
- 当前分支证据：`backend/internal/service/billing_service.go`; `backend/internal/service/pricing_service.go`; `backend/resources/model-pricing/model_prices_and_context_window.json`; `backend/internal/service/qwen4_neon_pricing_test.go`; `docs/qwen4-neon-default-pricing.md`

### 235. `7b14ecbde95cb294b4b2bdbd18d1dc43cf02dcc4` — 建议 `partial`

- 上游提交：Merge pull request #1108 from Entropy-Enthalpy/fix/http-replay-output-namespaces
- 上游 first-parent：`5832d5242ab658207af6be13af3ce1ca1e21354e`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_agent_replay_metadata.go`, `backend/internal/service/openai_gateway_forward.go`
- 结论：上游修复要求把 HTTP replay output namespace 元数据纳入 Codex replay；当前有 namespace 处理与调用续接逻辑，但 upstream 新增的 openai_agent_replay_metadata.go 不在当前工作树，未能证明该元数据契约已完整接入。
- 当前分支证据：`backend/internal/service/openai_gateway_forward.go`; `backend/internal/service/openai_responses_namespace.go`; `backend/internal/service/openai_tool_continuation.go`; `backend/internal/service/openai_agent_replay_metadata.go (上游提交文件，当前缺失)`; `backend/internal/service/openai_ws_sse_presend_test.go`

### 236. `3e1828df4bc3a03354e83fb389e36c7ab89dd707` — 建议 `migrated`

- 上游提交：Merge pull request #1111 from ranxi2001/feat/grok-compatible-video-status-20261130
- 上游 first-parent：`7b14ecbde95cb294b4b2bdbd18d1dc43cf02dcc4`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/grok_media.go`, `backend/internal/service/grok_media.go`
- 结论：Grok 视频完成态的任务身份、状态/内容轮询共享账单 claim、模型/分辨率/时长合并和重复计费保护已在当前 Grok media handler/service 中实现，并有视频内容和账单测试。
- 当前分支证据：`backend/internal/handler/grok_media.go`; `backend/internal/service/grok_media.go`; `backend/internal/service/grok_media_content_test.go`; `backend/internal/service/grok_media_billing_test.go`

### 237. `9c78a666046d0dee5761cf2ffd046fc853de9d0c` — 建议 `approved_exclusion`

- 上游提交：Merge pull request #1113 from ranxi2001/test/issue1100-usage-chain-20261130
- 上游 first-parent：`3e1828df4bc3a03354e83fb389e36c7ab89dd707`
- 上游运行时变更文件（审计索引）：无（测试/证据或发布元数据提交）
- 结论：这是 issue1100 的 usage-chain 测试补充提交，本身没有生产代码变化。当前已有批量用量、生命周期字段和链路测试覆盖相同运行时契约；无需把上游测试提交原样复制为独立产品代码。
- 当前分支证据：`backend/internal/service/account_usage_service_batch_test.go`; `backend/internal/repository/account_usage_chain_http_integration_test.go`; `frontend/src/components/account/__tests__/fixtures/issue1100-usage-chain.json`

### 238. `1ad3fe8dd964785d8c4f106163746d8e5acc057b` — 建议 `partial`

- 上游提交：Merge pull request #1114 from Entropy-Enthalpy/fix/standalone-context-native-http
- 上游 first-parent：`9c78a666046d0dee5761cf2ffd046fc853de9d0c`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/openai_codex_page_context.go`, `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`, `backend/internal/pkg/apicompat/codex_agent_context.go`, `backend/internal/pkg/apicompat/responses_to_anthropic_request.go`, `backend/internal/service/openai_409_readable_shadow.go`, `backend/internal/service/openai_agent_recovery_diagnostics.go`, `backend/internal/service/openai_agent_replay_metadata.go`, `backend/internal/service/openai_codex_transform.go`, `backend/internal/service/openai_excel_bps.go`, `backend/internal/service/openai_gateway_forward.go`, `backend/internal/service/openai_gateway_grok.go`, `backend/internal/service/openai_gateway_grok_model_input.go`, `backend/internal/service/openai_gateway_responses_anthropic_native.go`, `backend/internal/service/openai_gateway_responses_chat_fallback.go`, `backend/internal/service/openai_prism_browser.go`, `backend/internal/service/openai_responses_namespace.go`, `backend/internal/service/openai_tool_continuation.go`
- 结论：独立 context/native HTTP 变更的一部分已由当前 apicompat Codex legacy context 代码和 Responses handler 接入，但上游的 openai_codex_page_context.go、openai_409_readable_shadow.go、openai_agent_recovery_diagnostics.go、openai_agent_replay_metadata.go 均未在当前工作树发现，不能证明 standalone context、诊断和 readable shadow 全链路完成。
- 当前分支证据：`backend/internal/pkg/apicompat/codex_agent_context.go`; `backend/internal/pkg/apicompat/chatcompletions_responses_request_invariants_test.go`; `backend/internal/handler/openai_gateway_handler.go`; `backend/internal/service/openai_codex_transform.go`; `backend/internal/handler/openai_codex_page_context.go (上游提交文件，当前缺失)`; `backend/internal/service/openai_409_readable_shadow.go (上游提交文件，当前缺失)`; `backend/internal/service/openai_agent_recovery_diagnostics.go (上游提交文件，当前缺失)`

### 239. `b4f50b6e79286318a18fdb753e5ea6d4b6719560` — 建议 `migrated`

- 上游提交：Merge pull request #1116 from ranxi2001/fix/anthropic-tool-markup-guard-20261130
- 上游 first-parent：`1ad3fe8dd964785d8c4f106163746d8e5acc057b`
- 上游运行时变更文件（审计索引）：`backend/internal/service/gateway_anthropic_passthrough.go`, `backend/internal/service/gateway_forward_compat_stream.go`, `backend/internal/service/gateway_tool_markup_guard.go`, `backend/internal/service/gateway_upstream_request.go`, `backend/internal/service/gateway_upstream_response.go`, `backend/internal/service/openai_gateway_messages_anthropic_native.go`, `docs/claude-text-tool-guard.md`
- 结论：Anthropic tool markup guard 已在请求、兼容流、原生 Messages、上游响应和工具续接边界实现；当前 guard 文件与专门测试/文档存在。
- 当前分支证据：`backend/internal/service/gateway_tool_markup_guard.go`; `backend/internal/service/gateway_upstream_request.go`; `backend/internal/service/gateway_upstream_response.go`; `backend/internal/service/openai_gateway_messages_anthropic_native.go`; `backend/internal/service/gateway_tool_markup_guard_test.go`; `docs/claude-text-tool-guard.md`

### 240. `cbf08d1bb3626612ac485f2cb2690af93725c285` — 建议 `migrated`

- 上游提交：Merge pull request #1117 from ranxi2001/fix/issue1115-cn-expired-20261130
- 上游 first-parent：`b4f50b6e79286318a18fdb753e5ea6d4b6719560`
- 上游运行时变更文件（审计索引）：`backend/internal/service/ratelimit_cn_providers.go`
- 结论：CN provider 过期窗口判定和额度快照恢复逻辑已在当前 ratelimit_cn_providers.go 中实现，测试覆盖窗口未过期、已过期及无快照场景。
- 当前分支证据：`backend/internal/service/ratelimit_cn_providers.go`; `backend/internal/service/cn_providers_test.go`; `backend/internal/service/account_ops_cn_balance_test.go`

### 241. `eb464c37c2f3cb65010b76ce9b0362e3f68887ae` — 建议 `migrated`

- 上游提交：Merge pull request #1118 from ranxi2001/fix/claude-tool-guard-delivery-20261130
- 上游 first-parent：`cbf08d1bb3626612ac485f2cb2690af93725c285`
- 上游运行时变更文件（审计索引）：`backend/internal/service/gateway_tool_markup_guard.go`, `backend/internal/service/gateway_upstream_response.go`, `backend/internal/service/openai_gateway_messages_anthropic_native.go`, `docs/claude-text-tool-guard.md`
- 结论：Claude tool guard delivery follow-up 已在 markup guard、上游响应和 Anthropic native 出口之间接入，当前有 guard delivery 测试与文档。
- 当前分支证据：`backend/internal/service/gateway_tool_markup_guard.go`; `backend/internal/service/gateway_upstream_response.go`; `backend/internal/service/openai_gateway_messages_anthropic_native.go`; `backend/internal/service/gateway_tool_markup_guard_delivery_test.go`; `docs/claude-text-tool-guard.md`

### 242. `69af0204c21b136cab3bd897242ab38b813fd04e` — 建议 `migrated`

- 上游提交：Merge pull request #1119 from ranxi2001/feat/vip-advance-user-visibility
- 上游 first-parent：`eb464c37c2f3cb65010b76ce9b0362e3f68887ae`
- 上游运行时变更文件（审计索引）：`backend/cmd/server/wire_gen.go`, `backend/internal/handler/user_auto_credit_handler.go`, `backend/internal/handler/user_handler.go`, `backend/internal/handler/wire.go`, `backend/internal/server/routes/user.go`, `frontend/src/api/autoCredit.ts`, `frontend/src/components/user/UserAutoCredit.vue`, `frontend/src/components/user/profile/ProfileInfoCard.vue`, `frontend/src/i18n/locales/en/autoCredit.ts`, `frontend/src/i18n/locales/zh/autoCredit.ts`, `frontend/src/views/user/RedeemView.vue`
- 结论：VIP advance user visibility 的自动充值入口、用户资料卡和兑换页均已存在，用户路由/handler 与中英文案已接入；相关用户组件测试验证已启用/历史记录可见性。
- 当前分支证据：`backend/internal/handler/user_auto_credit_handler.go`; `backend/internal/handler/user_handler.go`; `backend/internal/server/routes/user.go`; `frontend/src/components/user/UserAutoCredit.vue`; `frontend/src/components/user/profile/ProfileInfoCard.vue`; `frontend/src/views/user/RedeemView.vue`; `frontend/src/components/user/UserAutoCredit.spec.ts`

### 243. `b62d7c2e0ecb194b8c708bf34da2024237f2560d` — 建议 `partial`

- 上游提交：Merge pull request #1112 from ranxi2001/maintenance/pr1110-repair-20261130
- 上游 first-parent：`69af0204c21b136cab3bd897242ab38b813fd04e`
- 上游运行时变更文件（审计索引）：`backend/internal/config/config.go`, `backend/internal/config/deepseek_file_quota.go`, `backend/internal/handler/admin/account_handler.go`, `backend/internal/handler/deepseek_tools.go`, `backend/internal/handler/gateway_helper.go`, `backend/internal/handler/openai_chat_completions.go`, `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/pkg/apicompat/anthropic_media.go`, `backend/internal/pkg/apicompat/anthropic_to_responses.go`, `backend/internal/pkg/apicompat/chatcompletions_anthropic_bridge.go`, `backend/internal/pkg/apicompat/chatcompletions_responses_bridge.go`, `backend/internal/pkg/apicompat/chatcompletions_to_responses.go`, `backend/internal/pkg/apicompat/deepseek_web_tools.go`, `backend/internal/pkg/apicompat/responses_to_anthropic_request.go`, `backend/internal/pkg/apicompat/responses_tool_output_media.go`, `backend/internal/pkg/apicompat/types.go`, `backend/internal/pkg/httputil/body.go`, `backend/internal/repository/account_repo.go`, `backend/internal/repository/account_repo_deepseek.go`, `backend/internal/repository/gateway_cache_deepseek_file_quota.go`, `backend/internal/repository/gateway_cache_deepseek_files.go`, `backend/internal/repository/scheduler_cache.go`, `backend/internal/server/middleware/api_key_groups.go`, `backend/internal/server/middleware/group_codex_cli_only.go`, `backend/internal/server/middleware/group_model_allowlist.go`, `backend/internal/server/middleware/recovery.go`, `backend/internal/server/middleware/request_body_limit.go`, `backend/internal/server/middleware/request_field_conflict.go`, `backend/internal/server/middleware/security_penalty.go`, `backend/internal/server/routes/gateway.go`, `backend/internal/service/account.go`, `backend/internal/service/admin_group.go`, `backend/internal/service/admin_group_duplicate.go`, `backend/internal/service/antigravity_gateway_claude.go`, `backend/internal/service/antigravity_gateway_compat.go`, `backend/internal/service/api_key_groups.go`, `backend/internal/service/billing_inflight_reservation.go`, `backend/internal/service/billing_service.go`, `backend/internal/service/channel_service.go`, `backend/internal/service/concurrency_service.go`, `backend/internal/service/deepseek_file_owner.go`, `backend/internal/service/deepseek_file_quota.go`, `backend/internal/service/deepseek_files.go`, `backend/internal/service/deepseek_ocr_capture.go`, `backend/internal/service/deepseek_request_extensions.go`, `backend/internal/service/deepseek_tools.go`, `backend/internal/service/deepseek_tools_probe.go`, `backend/internal/service/deepseek_upstream_url.go`, `backend/internal/service/gateway_anthropic_passthrough.go`, `backend/internal/service/gateway_api_key_groups.go`, `backend/internal/service/gateway_count_tokens.go`, `backend/internal/service/gateway_forward.go`, `backend/internal/service/gateway_forward_as_chat_completions.go`, `backend/internal/service/gateway_forward_as_responses.go`, `backend/internal/service/gateway_upstream_request.go`, `backend/internal/service/gateway_usage_billing.go`, `backend/internal/service/gateway_websearch_block_filter.go`, `backend/internal/service/gemini_chat_completions_compat_service.go`, `backend/internal/service/gemini_messages_compat_service.go`, `backend/internal/service/gemini_responses_compat_service.go`, `backend/internal/service/grok_media.go`, `backend/internal/service/model_pricing_resolver.go`, `backend/internal/service/openai_409_omit_history.go`, `backend/internal/service/openai_account_scheduler.go`, `backend/internal/service/openai_gateway_cc_pipeline.go`, `backend/internal/service/openai_gateway_chat_completions.go`, `backend/internal/service/openai_gateway_chat_completions_anthropic_native.go`, `backend/internal/service/openai_gateway_chat_completions_raw.go`, `backend/internal/service/openai_gateway_count_tokens.go`, `backend/internal/service/openai_gateway_forward.go`, `backend/internal/service/openai_gateway_grok_chat_bridge.go`, `backend/internal/service/openai_gateway_messages.go`, `backend/internal/service/openai_gateway_messages_anthropic_native.go`, `backend/internal/service/openai_gateway_messages_chat_fallback.go`, `backend/internal/service/openai_gateway_passthrough.go`, `backend/internal/service/openai_gateway_request_body.go`, `backend/internal/service/openai_gateway_responses_anthropic_native.go`, `backend/internal/service/openai_gateway_responses_chat_fallback.go`, `backend/internal/service/openai_gateway_usage.go`, `backend/internal/service/openai_plugin_transport.go`, `backend/internal/service/openai_responses_ingress_compat.go`, `backend/internal/service/openai_upstream_transport_error.go`, `backend/internal/service/openai_ws_forwarder_ingress.go`, `backend/internal/service/openai_ws_v2_passthrough_adapter.go`, `backend/internal/service/upstream_protocol_routing.go`, `docs/deepseek-file-quota.md`, `frontend/src/components/admin/group/DeepseekToolPricingFields.vue`, `frontend/src/components/admin/group/deepseekToolPricing.ts`, `frontend/src/constants/newFeatureNotices.ts`, `frontend/src/i18n/locales/en/admin/overview.ts`, `frontend/src/i18n/locales/zh/admin/overview.ts`, `frontend/src/views/admin/GroupsView.vue`
- 结论：PR1110 repair 是大型跨协议修复集合。当前已具备 DeepSeek tools/file owner/quota、请求体限制、API key group、OpenAI recovery、Grok/兼容转换等大量实现，但 upstream 的 gemini_responses_compat_service.go 与 upstream_protocol_routing.go 在当前工作树缺失，且该提交涉及面过大，不能按单一等价项关闭。
- 当前分支证据：`backend/internal/handler/deepseek_tools.go`; `backend/internal/service/deepseek_tools.go`; `backend/internal/service/deepseek_files.go`; `backend/internal/service/deepseek_file_owner.go`; `backend/internal/server/routes/gateway.go`; `backend/internal/service/gemini_chat_completions_compat_service.go`; `backend/internal/service/gemini_messages_compat_service.go`; `backend/internal/service/gemini_responses_compat_service.go (上游提交文件，当前缺失)`; `backend/internal/service/upstream_protocol_routing.go (上游提交文件，当前缺失)`; `backend/internal/service/deepseek_tools_test.go`

### 244. `c1686a3439843c212cc7dfdfed043a09cb9a0411` — 建议 `migrated`

- 上游提交：Merge pull request #1120 from ranxi2001/fix/claude-tool-recovery-1054
- 上游 first-parent：`b62d7c2e0ecb194b8c708bf34da2024237f2560d`
- 上游运行时变更文件（审计索引）：`backend/internal/service/claude_tool_recovery_protocol.go`, `backend/internal/service/claude_tool_recovery_stream.go`, `backend/internal/service/gateway_anthropic_passthrough.go`, `backend/internal/service/gateway_forward.go`, `docs/claude-text-tool-guard.md`
- 结论：Claude tool recovery 1054 的恢复边界和工具交付逻辑已存在于当前 guard/recovery 代码，并有对应恢复测试。
- 当前分支证据：`backend/internal/service/gateway_tool_markup_guard.go`; `backend/internal/service/openai_tool_continuation.go`; `backend/internal/service/gateway_tool_markup_guard_recovery_test.go`; `docs/claude-text-tool-guard.md`

### 245. `7cb006744619acba8f6920ca337e7319008a869a` — 建议 `migrated`

- 上游提交：Merge pull request #1121 from ranxi2001/fix/claude-recovery-terminal-fence-20261201
- 上游 first-parent：`c1686a3439843c212cc7dfdfed043a09cb9a0411`
- 上游运行时变更文件（审计索引）：`backend/internal/service/claude_tool_recovery_stream.go`, `backend/internal/service/gateway_forward.go`, `backend/internal/service/gateway_upstream_response.go`
- 结论：Claude recovery terminal fence 已在当前工具恢复终止边界接入，相关 guard/recovery 测试覆盖终止 fence 和不可继续场景。
- 当前分支证据：`backend/internal/service/gateway_tool_markup_guard.go`; `backend/internal/service/gateway_tool_markup_guard_terminal_test.go`; `docs/claude-text-tool-guard.md`

### 246. `8369ce9fceea9015f70b96d546dc0d5ff7c32a81` — 建议 `partial`

- 上游提交：Merge pull request #1122 from ranxi2001/fix/issue1093-cn-refresh-20261201
- 上游 first-parent：`7cb006744619acba8f6920ca337e7319008a869a`
- 上游运行时变更文件（审计索引）：`backend/cmd/server/wire_gen.go`, `backend/internal/handler/admin/account_ops_balance_refresh.go`, `backend/internal/server/routes/admin.go`, `backend/internal/service/account_ops_balance_refresh.go`, `backend/internal/service/upstream_billing_probe.go`, `docs/account-ops-notifications.md`, `frontend/src/api/admin/accountOps.ts`, `frontend/src/components/admin/operations/AccountOpsBalanceStatus.vue`
- 结论：CN refresh 的后端阈值和刷新逻辑存在，但 upstream 新增的 AccountOpsBalanceStatus.vue 在当前工作树缺失；当前账户运维余额状态只能证明部分接入，不能关闭为完整 migrated。
- 当前分支证据：`backend/internal/service/ratelimit_cn_providers.go`; `backend/internal/service/cn_providers_test.go`; `frontend/src/views/admin/AccountOpsView.vue`; `frontend/src/components/admin/operations/AccountOpsBalanceStatus.vue (上游提交文件，当前缺失)`; `frontend/src/components/admin/operations/AccountOpsRuleList.vue`

### 247. `6dc962e5f6d0f11521e981c435acd0613c3b1d82` — 建议 `migrated`

- 上游提交：Merge pull request #1123 from Entropy-Enthalpy/fix/alpha-search-request-proxy
- 上游 first-parent：`8369ce9fceea9015f70b96d546dc0d5ff7c32a81`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_alpha_search.go`
- 结论：Alpha search 请求代理已在 ForwardAlphaSearch 入口先获取并释放 OpenAI request proxy，且 Codex models/BPS 代理路径有当前实现和代理测试。
- 当前分支证据：`backend/internal/service/openai_alpha_search.go`; `backend/internal/service/openai_request_proxy.go`; `backend/internal/service/openai_request_proxy_integration_test.go`; `backend/internal/service/openai_alpha_search_test.go`

### 248. `2c8e02c5ebf0125787dee1a4866cf35a13d1c3b6` — 建议 `equivalent`

- 上游提交：Merge pull request #1125 from ranxi2001/feat/account-rpm-limit-20261201
- 上游 first-parent：`6dc962e5f6d0f11521e981c435acd0613c3b1d82`
- 上游运行时变更文件（审计索引）：`docs/screenshots/account-rpm-default/README.md`, `docs/screenshots/account-rpm-default/after.json`, `docs/screenshots/account-rpm-default/before.json`, `frontend/src/components/account/AccountRpmSettings.vue`, `frontend/src/components/account/EditAccountModal.vue`, `frontend/src/components/account/accountRpm.ts`, `frontend/src/constants/newFeatureNotices.ts`, `frontend/src/i18n/locales/en/admin/accounts.ts`, `frontend/src/i18n/locales/zh/admin/accounts.ts`
- 结论：上游新增独立 AccountRpmSettings/accountRpm 文件；Fork 将同一账号 RPM 契约纳入统一账户编辑/批量账户配额模型，使用 base_rpm、rpm_strategy、rpm_sticky_buffer 和调度器限流，避免增加重复入口。行为证据覆盖 UI、调度和测试。
- 当前分支证据：`frontend/src/components/account/EditAccountModal.vue`; `frontend/src/components/account/CreateAccountModal.vue`; `frontend/src/components/account/BulkEditAccountModal.vue`; `frontend/src/components/account/AccountCapacityCell.vue`; `backend/internal/service/openai_account_scheduler.go`; `backend/internal/service/oauth_auto_config.go`; `frontend/src/components/account/__tests__/EditAccountModal.spec.ts`; `backend/internal/service/oauth_auto_config_rpm_test.go`

### 249. `facf57fd5c23524b94e7b93706ded778f15a41f9` — 建议 `migrated`

- 上游提交：Merge pull request #1128 from ranxi2001/fix/oauth-encrypted-400-recovery-20261201
- 上游 first-parent：`2c8e02c5ebf0125787dee1a4866cf35a13d1c3b6`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_400_omit_history.go`, `backend/internal/service/openai_history_omission.go`, `backend/internal/service/ops_upstream_context.go`, `docs/openai-400-history-diagnostics.md`
- 结论：OAuth encrypted 400 recovery 的历史诊断、一次受限重试、路由/代理绑定和 Ops 诊断字段已在当前 openai 400 history 与 recovery 实现中存在。
- 当前分支证据：`backend/internal/service/openai_400_omit_history.go`; `backend/internal/service/openai_history_omission.go`; `backend/internal/service/openai_agent_message_recovery.go`; `backend/internal/service/ops_upstream_context.go`; `backend/internal/service/openai_400_history_diagnostics_test.go`; `docs/openai-400-history-diagnostics.md`

### 250. `e86c638f0d7241a34306183d4932d51e1acde3a5` — 建议 `migrated`

- 上游提交：Merge pull request #1130 from ranxi2001/feat/account-ops-add-emails-20261201
- 上游 first-parent：`facf57fd5c23524b94e7b93706ded778f15a41f9`
- 上游运行时变更文件（审计索引）：`frontend/src/components/admin/operations/AccountOpsAddChannelDialog.vue`, `frontend/src/components/admin/operations/AccountOpsEmailDialog.vue`, `frontend/src/i18n/locales/en/accountOps.ts`, `frontend/src/i18n/locales/zh/accountOps.ts`, `frontend/src/utils/accountOpsRecipients.ts`, `frontend/src/views/admin/AccountOpsView.vue`
- 结论：Account Ops add emails 已在账户运维创建/编辑流程和邮件账户绑定逻辑中落地，当前 UI、API 类型和相关账户操作测试存在。
- 当前分支证据：`frontend/src/views/admin/AccountOpsView.vue`; `frontend/src/components/admin/operations/AccountOpsAddChannelDialog.vue`; `frontend/src/api/admin/accounts.ts`; `frontend/src/types/index.ts`; `backend/internal/handler/admin/account_handler.go`; `frontend/src/views/admin/__tests__/AccountOpsView.spec.ts`

### 251. `a1448c3633a424850172133537a1eb2095d352b8` — 建议 `equivalent`

- 上游提交：Merge pull request #1129 from ranxi2001/feat/oauth-auto-rpm-20261201
- 上游 first-parent：`e86c638f0d7241a34306183d4932d51e1acde3a5`
- 上游运行时变更文件（审计索引）：`backend/internal/service/oauth_auto_config.go`, `docs/screenshots/oauth-initial-rpm/README.md`, `docs/screenshots/oauth-initial-rpm/auto-after.json`, `docs/screenshots/oauth-initial-rpm/auto-after.png`, `docs/screenshots/oauth-initial-rpm/auto-before.json`, `docs/screenshots/oauth-initial-rpm/auto-before.png`, `docs/screenshots/oauth-initial-rpm/edit-after.png`, `docs/screenshots/oauth-initial-rpm/edit-before.png`, `frontend/src/api/admin/autoConfig.ts`, `frontend/src/components/account/EditAccountModal.vue`, `frontend/src/constants/newFeatureNotices.ts`, `frontend/src/i18n/locales/en/admin/accounts.ts`, `frontend/src/i18n/locales/en/autoConfig.ts`, `frontend/src/i18n/locales/zh/admin/accounts.ts`, `frontend/src/i18n/locales/zh/autoConfig.ts`, `frontend/src/views/admin/AutoConfigView.vue`
- 结论：OAuth auto RPM 已落在现有 OAuth automation/Account Ops 入口中，后端保存、初次应用和 RPM 默认值行为存在；上游独立 AutoConfigView.vue 在 Fork 中由既有 operations 面板承载，属于单入口结构差异。
- 当前分支证据：`backend/internal/service/oauth_auto_config.go`; `backend/internal/service/oauth_auto_config_ws.go`; `frontend/src/components/admin/operations/OAuthAutomationPanel.vue`; `frontend/src/components/admin/operations/AutoConfigHistory.vue`; `frontend/src/api/admin/autoConfig.ts`; `backend/internal/service/oauth_auto_config_rpm_test.go`; `frontend/src/views/admin/ops/OpsDashboard.vue`

### 252. `9ffbd4b7e53406a375757f199150fe6478ed5474` — 建议 `migrated`

- 上游提交：Merge pull request #1124 from Entropy-Enthalpy/fix/confirm-request-proxy-failures
- 上游 first-parent：`a1448c3633a424850172133537a1eb2095d352b8`
- 上游运行时变更文件（审计索引）：`backend/internal/mihomo/bps_health.go`, `backend/internal/mihomo/bps_request.go`, `backend/internal/mihomo/manager.go`, `backend/internal/pkg/tlsfingerprint/dialer.go`, `backend/internal/service/openai_codex_models_service.go`, `backend/internal/service/openai_excel_bps_warm.go`, `backend/internal/service/openai_plugin_transport.go`, `backend/internal/service/openai_request_proxy.go`, `backend/internal/service/priority_error_rate.go`, `backend/internal/service/upstream_models.go`
- 结论：确认请求代理失败修复已在 BPS 健康 revision/recheck、请求代理 lease、OpenAI models/Excel BPS/plugin transport 路径接入，当前有代理集成测试。
- 当前分支证据：`backend/internal/mihomo/bps_health.go`; `backend/internal/mihomo/bps_request.go`; `backend/internal/mihomo/manager.go`; `backend/internal/service/openai_request_proxy.go`; `backend/internal/service/openai_codex_models_service.go`; `backend/internal/service/openai_request_proxy_integration_test.go`; `backend/internal/pkg/tlsfingerprint/dialer.go`

### 253. `abf6d43cf4f386aa734797cbeadf960735ab79d4` — 建议 `migrated`

- 上游提交：Merge pull request #1127 from ranxi2001/fix/issue1126-ws-auth-current-turn-20261201
- 上游 first-parent：`9ffbd4b7e53406a375757f199150fe6478ed5474`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_ws_forwarder_support.go`, `backend/internal/service/openai_ws_forwarder_v2.go`, `backend/internal/service/ratelimit_service.go`
- 结论：WS 当前 turn auth 修复已在握手错误识别、当前 turn 续接和 WS forwarder 中实现，专门的 issue1126 handshake/WS 测试存在。
- 当前分支证据：`backend/internal/service/openai_ws_forwarder_support.go`; `backend/internal/service/openai_ws_forwarder_v2.go`; `backend/internal/service/openai_ws_agent_recovery.go`; `backend/internal/service/openai_issue1126_handshake_test.go`; `backend/internal/handler/openai_issue1126_ws_test.go`

### 254. `1906dcf74111ab1fd5e066be70e95a7121244917` — 建议 `equivalent`

- 上游提交：Merge pull request #1131 from ambi-vip/feat/ip-risk-whitelist-records
- 上游 first-parent：`abf6d43cf4f386aa734797cbeadf960735ab79d4`
- 上游运行时变更文件（审计索引）：`backend/internal/iprisk/config.go`, `backend/internal/iprisk/recovery.go`, `docs/ip-risk-control.md`, `frontend/src/constants/newFeatureNotices.ts`, `frontend/src/features/ip-audit/IPAuditView.vue`, `frontend/src/features/ip-risk/IPRiskSettings.vue`, `frontend/src/features/ip-risk/IPRuleDialog.vue`, `frontend/src/features/ip-risk/api.ts`, `frontend/src/i18n/locales/en/admin/ipRisk.ts`, `frontend/src/i18n/locales/en/ipAudit.ts`, `frontend/src/i18n/locales/zh/admin/ipRisk.ts`, `frontend/src/i18n/locales/zh/ipAudit.ts`
- 结论：IP risk whitelist records 的运行时规则、过期/禁用状态和审计记录已在 Fork 的统一 ip-risk workbench 中实现。文件名和页面组织不同于上游，但保留永久 whitelist 与 managed whitelist rules 的兼容行为，没有增加第二套入口。
- 当前分支证据：`backend/internal/iprisk/config.go`; `backend/internal/iprisk/recovery.go`; `backend/internal/iprisk/whitelist_rules_test.go`; `frontend/src/features/ip-risk/IPRiskWorkbench.vue`; `frontend/src/features/ip-risk/IPRuleDialog.vue`; `frontend/src/features/ip-risk/IPRiskActionsView.vue`; `frontend/src/features/ip-audit/IPAuditView.vue`

### 255. `208c1b15b6daef3395fb1b3131af285e45ddfda1` — 建议 `migrated`

- 上游提交：Merge pull request #1132 from Yukino-Akane/fix/openai-failover-generic-invalid-request
- 上游 first-parent：`1906dcf74111ab1fd5e066be70e95a7121244917`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_gateway_upstream_errors.go`
- 结论：OpenAI failover generic invalid request 已在 OpenAI transient processing error 判定中加入通用 “The request could not be processed” 账号级切换规则，并有回归测试。
- 当前分支证据：`backend/internal/service/openai_gateway_upstream_errors.go`; `backend/internal/service/openai_gateway_service_codex_cli_only_test.go`; `backend/internal/service/openai_access_state_failover_test.go`

### 256. `33ccaf48cba0105de45db42999ed644d2959bd01` — 建议 `approved_exclusion`

- 上游提交：Merge pull request #1133 from ranxi2001/release/v2.26.1
- 上游 first-parent：`208c1b15b6daef3395fb1b3131af285e45ddfda1`
- 上游运行时变更文件（审计索引）：`backend/cmd/server/VERSION`
- 结论：这是 v2.26.1 发布标记提交，只改变发布版本元数据；它不增加独立运行时行为，且 v2.27.0 目标发布已经 supersede 该中间 release marker。
- 当前分支证据：`backend/cmd/server/VERSION`; `scripts/resolve-version.sh`; `docs/upstream-migrations/v2.27.0/README.md`

### 257. `f24a74f4fb9b2785884a65b8a6163bcbc2bc0114` — 建议 `approved_exclusion`

- 上游提交：Merge pull request #1136 from ranxi2001/test/issue1093-threshold-evidence-20261201
- 上游 first-parent：`33ccaf48cba0105de45db42999ed644d2959bd01`
- 上游运行时变更文件（审计索引）：无（测试/证据或发布元数据提交）
- 结论：这是 issue1093 threshold evidence 测试/证据提交，不增加运行时生产代码。当前已有 CN threshold、刷新和调度测试覆盖行为；建议按验证资产排除，而不是复制提交作为产品实现。
- 当前分支证据：`backend/internal/service/cn_providers_test.go`; `backend/internal/service/ratelimit_cn_providers.go`; `backend/internal/service/account_ops_cn_balance_test.go`; `docs/upstream-migrations/v2.27.0/DIFFERENCE_AUDIT.md`

### 258. `7612052bbf875a32bd0b7082c2405cbd62677e2c` — 建议 `migrated`

- 上游提交：Merge pull request #1137 from ranxi2001/fix/readable-compaction-recovery-20261202
- 上游 first-parent：`f24a74f4fb9b2785884a65b8a6163bcbc2bc0114`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_history_omission.go`, `docs/encrypted-history-400-beta.md`
- 结论：Readable compaction recovery 已在当前 history omission/compaction 处理、原生 compaction v2 和 readable history 测试中存在。
- 当前分支证据：`backend/internal/service/openai_history_omission.go`; `backend/internal/service/openai_gateway_response_handling.go`; `backend/internal/handler/openai_issue715_compaction_test.go`; `backend/internal/service/openai_400_readable_checkpoint_test.go`; `docs/encrypted-history-400-beta.md`

### 259. `96ce92a0dbefdc8fac2b01fc4f7296b5f4144fa4` — 建议 `migrated`

- 上游提交：Merge pull request #1134 from ranxi2001/fix/issue1126-recovery-followup-20261201
- 上游 first-parent：`7612052bbf875a32bd0b7082c2405cbd62677e2c`
- 上游运行时变更文件（审计索引）：`backend/internal/repository/account_repo.go`, `backend/internal/repository/account_repo_openai_recoverable_auth.go`, `backend/internal/service/account_service.go`, `backend/internal/service/gateway_service.go`, `backend/internal/service/oauth_refresh_api.go`, `backend/internal/service/openai_codex_models_service.go`, `backend/internal/service/openai_gateway_forward.go`, `backend/internal/service/openai_gateway_service.go`, `backend/internal/service/openai_recoverable_auth.go`, `backend/internal/service/openai_ws_account_rejection.go`, `backend/internal/service/openai_ws_forwarder_ingress.go`, `backend/internal/service/openai_ws_forwarder_v2.go`, `backend/internal/service/openai_ws_full_history_replay.go`, `backend/internal/service/openai_ws_quota_rejection_usage.go`, `backend/internal/service/openai_ws_v2/passthrough_relay.go`, `backend/internal/service/openai_ws_v2_passthrough_adapter.go`, `backend/internal/service/ratelimit_service.go`, `backend/internal/service/token_refresh_service.go`, `backend/internal/service/token_refresher.go`, `docs/openai-ws-sse-acceleration.md`
- 结论：Issue1126 recovery follow-up 的 recoverable auth、WS owner/rejection、current-turn replay、token refresh 和 SSE/WS acceleration 依赖均在当前代码中存在，且有 HTTP bridge/WS recovery 测试。
- 当前分支证据：`backend/internal/service/openai_recoverable_auth.go`; `backend/internal/service/openai_ws_account_rejection.go`; `backend/internal/service/openai_ws_forwarder_ingress.go`; `backend/internal/service/openai_ws_full_history_replay.go`; `backend/internal/service/openai_ws_http_bridge.go`; `backend/internal/service/openai_ws_http_bridge_history_test.go`; `docs/openai-ws-sse-acceleration.md`

### 260. `a534002405519b5320b2aa493d97ecd255fc76c9` — 建议 `migrated`

- 上游提交：Merge pull request #1138 from ranxi2001/fix/recovery-notice-display-20261202
- 上游 first-parent：`96ce92a0dbefdc8fac2b01fc4f7296b5f4144fa4`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_gateway_passthrough.go`, `backend/internal/service/openai_gateway_response_handling.go`, `backend/internal/service/openai_recovery_notice_display.go`, `backend/internal/service/openai_ws_forwarder_ingress.go`, `backend/internal/service/openai_ws_v2_passthrough_adapter.go`, `docs/recovery-notice-display.md`
- 结论：Recovery notice display 已在 HTTP passthrough、response handling、WS ingress 和 v2 adapter 统一接入，当前有 display/notice 测试和文档。
- 当前分支证据：`backend/internal/service/openai_recovery_notice_display.go`; `backend/internal/service/openai_gateway_passthrough.go`; `backend/internal/service/openai_gateway_response_handling.go`; `backend/internal/service/openai_ws_forwarder_ingress.go`; `backend/internal/service/openai_ws_v2_passthrough_adapter.go`; `backend/internal/service/openai_recovery_notice_display_test.go`; `docs/recovery-notice-display.md`

### 261. `a3fdcb78059e4e56b0789fda10a8db9b0c591a94` — 建议 `partial`

- 上游提交：Merge pull request #1140 from ranxi2001/feat/ai-ops-group-recovery-20261202
- 上游 first-parent：`a534002405519b5320b2aa493d97ecd255fc76c9`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/admin/ops_ai_emergency_handler.go`, `backend/internal/handler/admin/ops_ai_foundation_handler.go`, `backend/internal/handler/admin/ops_ai_handler.go`, `backend/internal/repository/ai_ops_emergency.go`, `backend/internal/repository/ai_ops_foundation.go`, `backend/internal/server/routes/admin.go`, `backend/internal/service/ai_ops_emergency.go`, `backend/internal/service/ai_ops_foundation.go`, `backend/internal/service/ai_ops_service.go`, `backend/migrations/404_ai_ops_emergency.sql`, `docs/ai-ops-codex.md`, `docs/screenshots/ai-ops-foundation/README.md`, `docs/screenshots/ai-ops-foundation/verification.json`, `frontend/src/api/admin/aiOps.ts`, `frontend/src/api/admin/aiOpsFoundation.ts`, `frontend/src/components/admin/operations/AIOpsControls.vue`, `frontend/src/components/admin/operations/AIOpsFoundation.vue`, `frontend/src/constants/newFeatureNotices.ts`, `frontend/src/i18n/locales/en/aiOps.ts`, `frontend/src/i18n/locales/en/aiOpsFoundation.ts`, `frontend/src/i18n/locales/en/index.ts`, `frontend/src/i18n/locales/zh/aiOps.ts`, `frontend/src/i18n/locales/zh/aiOpsFoundation.ts`, `frontend/src/i18n/locales/zh/index.ts`, `frontend/src/views/admin/AIOpsView.vue`
- 结论：AI Ops group recovery 的后端 emergency/foundation/service、路由和迁移已存在，但当前缺少上游 AIOpsView.vue、aiOps.ts、AIOpsControls.vue 这组完整管理页面/API 入口；AIOpsFoundation.vue 只能证明基础能力，不足以证明 group recovery 页面闭环。
- 当前分支证据：`backend/internal/service/ai_ops_service.go`; `backend/internal/service/ai_ops_emergency.go`; `backend/internal/service/ai_ops_foundation.go`; `backend/internal/handler/admin/ops_ai_handler.go`; `backend/internal/server/routes/admin.go`; `backend/migrations/404_ai_ops_emergency.sql`; `frontend/src/components/admin/operations/AIOpsFoundation.vue`; `frontend/src/views/admin/AIOpsView.vue (上游提交文件，当前缺失)`; `frontend/src/api/admin/aiOps.ts (上游提交文件，当前缺失)`

### 262. `bad0e63230f011b2447a9d8c8a5aa570a2d4237e` — 建议 `partial`

- 上游提交：Merge pull request #1141 from ranxi2001/feat/error-request-insights
- 上游 first-parent：`a3fdcb78059e4e56b0789fda10a8db9b0c591a94`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/admin/ops_handler.go`, `backend/internal/handler/admin/setting_handler.go`, `backend/internal/handler/admin/setting_handler_audit.go`, `backend/internal/handler/admin/setting_handler_update.go`, `backend/internal/handler/dto/settings.go`, `backend/internal/repository/ops_error_insights.go`, `backend/internal/repository/ops_repo.go`, `backend/internal/service/domain_constants.go`, `backend/internal/service/ops_error_insights.go`, `backend/internal/service/ops_models.go`, `backend/internal/service/ops_service.go`, `backend/internal/service/setting_parse.go`, `backend/internal/service/setting_update.go`, `backend/internal/service/settings_view.go`, `docs/error-request-insights.md`, `frontend/src/api/admin/ops.ts`, `frontend/src/api/admin/settings.ts`, `frontend/src/components/admin/usage/ErrorRequestInsights.vue`, `frontend/src/components/settings/ErrorRequestSettings.vue`, `frontend/src/constants/newFeatureNotices.ts`, `frontend/src/i18n/locales/en/errorInsights.ts`, `frontend/src/i18n/locales/en/index.ts`, `frontend/src/i18n/locales/zh/errorInsights.ts`, `frontend/src/i18n/locales/zh/index.ts`, `frontend/src/utils/settingsSearch.ts`, `frontend/src/views/admin/SettingsView.vue`, `frontend/src/views/admin/UsageView.vue`, `frontend/src/views/admin/ops/components/OpsErrorLogTable.vue`
- 结论：Error request insights 的后端仓储/service、管理员设置、Usage 页面和 ErrorRequestInsights 组件已存在，但当前缺少 frontend/src/utils/settingsSearch.ts，设置搜索接入不完整；因此建议保留 partial。
- 当前分支证据：`backend/internal/repository/ops_error_insights.go`; `backend/internal/service/ops_error_insights.go`; `backend/internal/handler/admin/setting_handler_error_insights_test.go`; `frontend/src/components/admin/usage/ErrorRequestInsights.vue`; `frontend/src/components/settings/ErrorRequestSettings.vue`; `frontend/src/views/admin/SettingsView.vue`; `frontend/src/utils/settingsSearch.ts (上游提交文件，当前缺失)`

### 263. `a1ab4781fc05dc67de6d99c090b33d251cc29136` — 建议 `migrated`

- 上游提交：Merge pull request #1142 from ranxi2001/fix/error-insights-unassigned-followup-20261202
- 上游 first-parent：`bad0e63230f011b2447a9d8c8a5aa570a2d4237e`
- 上游运行时变更文件（审计索引）：`backend/internal/repository/ops_error_insights.go`, `docs/error-request-insights.md`
- 结论：Error insights unassigned follow-up 已在 repository 的 unassigned 分配/查询逻辑和错误洞察文档中落地。
- 当前分支证据：`backend/internal/repository/ops_error_insights.go`; `backend/internal/repository/ops_error_insights_test.go`; `docs/error-request-insights.md`

### 264. `23fcc61452f7011e75425c89abb0062a816fef52` — 建议 `migrated`

- 上游提交：Merge pull request #1143 from ranxi2001/fix/recovery-error-display-followup-20261202
- 上游 first-parent：`a1ab4781fc05dc67de6d99c090b33d251cc29136`
- 上游运行时变更文件（审计索引）：`backend/internal/service/openai_recovery_notice_display.go`, `docs/recovery-notice-display.md`
- 结论：Recovery error display follow-up 已更新统一 recovery notice 显示逻辑和对应文档，当前实现文件存在。
- 当前分支证据：`backend/internal/service/openai_recovery_notice_display.go`; `backend/internal/service/openai_recovery_notice_display_test.go`; `docs/recovery-notice-display.md`

### 265. `627c7928572d3e094ecf61dec49588adfe5aaa68` — 建议 `migrated`

- 上游提交：Merge pull request #1135 from Roins-hub/fix/ccswitch-codex-bearer-token
- 上游 first-parent：`23fcc61452f7011e75425c89abb0062a816fef52`
- 上游运行时变更文件（审计索引）：`frontend/src/utils/ccswitchImport.ts`
- 结论：CCSwitch Codex bearer token 导入兼容已在当前 ccswitchImport 工具和测试中存在，沿用单一导入入口。
- 当前分支证据：`frontend/src/utils/ccswitchImport.ts`; `frontend/src/utils/__tests__/ccswitchImport.spec.ts`

### 266. `4b086cc8128c60993d3ffa4ec5b30f64cc47d414` — 建议 `migrated`

- 上游提交：Merge pull request #1144 from ranxi2001/fix/claude-context-error-passthrough
- 上游 first-parent：`627c7928572d3e094ecf61dec49588adfe5aaa68`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/ops_error_logger.go`, `backend/internal/service/gateway_context_rejection.go`, `docs/openai-context-limit-errors.md`
- 结论：Claude context error passthrough 已接入 Ops error logger、context rejection 分类/透传和文档；当前有 handler/service 回归测试。
- 当前分支证据：`backend/internal/handler/ops_error_logger.go`; `backend/internal/service/gateway_context_rejection.go`; `backend/internal/service/gateway_context_rejection_test.go`; `backend/internal/handler/ops_context_rejection_passthrough_test.go`; `docs/openai-context-limit-errors.md`

### 267. `d6d99d04ded59b89df6505169090dc4d870b879d` — 建议 `partial`

- 上游提交：Merge pull request #1145 from ranxi2001/feat/bepusdt-rate-sources-lock
- 上游 first-parent：`4b086cc8128c60993d3ffa4ec5b30f64cc47d414`
- 上游运行时变更文件（审计索引）：`backend/internal/bepusdt/engine.go`, `backend/internal/handler/admin/payment_bepusdt.go`, `backend/internal/server/routes/payment.go`, `backend/third_party/bepusdt/app/model/rate.go`, `backend/third_party/bepusdt/app/model/rate_policy.go`, `backend/third_party/bepusdt/app/task/rate.go`, `docs/payment/crypto-exchange-rates.md`, `frontend/src/api/admin/bepusdt.ts`, `frontend/src/components/payment/BEpusdtManager.vue`, `frontend/src/components/payment/CryptoRateSettings.vue`, `frontend/src/constants/newFeatureNotices.ts`, `frontend/src/i18n/locales/en/admin/settings.ts`, `frontend/src/i18n/locales/zh/admin/settings.ts`
- 结论：BEpusdt rate sources lock 的 rate_policy.go、CryptoRateSettings 和前端 API/测试已存在，但当前工作树没有上游提交中的 BEpusdt engine.go、payment_bepusdt.go、BEpusdtManager.vue 运行时接线；检索不到 RatePolicyViews/SaveRatePolicy 的正式 handler/route 调用，故只能判 partial。
- 当前分支证据：`backend/third_party/bepusdt/app/model/rate_policy.go`; `backend/internal/bepusdt/rate_policy_test.go (未跟踪)`; `frontend/src/api/admin/bepusdt.ts`; `frontend/src/components/payment/CryptoRateSettings.vue`; `frontend/src/components/payment/__tests__/CryptoRateSettings.spec.ts (未跟踪)`; `backend/internal/handler/payment_handler.go`; `backend/internal/server/routes/payment.go`

### 268. `bb0f93d0f47b22665b4a0e018eb5c1393219ea69` — 建议 `migrated`

- 上游提交：Merge pull request #1148 from ranxi2001/fix/rpm-provider-balance-status
- 上游 first-parent：`d6d99d04ded59b89df6505169090dc4d870b879d`
- 上游运行时变更文件（审计索引）：`backend/internal/handler/admin/mature_provider_connection.go`, `backend/internal/handler/admin/mature_provider_remote.go`, `backend/internal/handler/admin/provider_spend_refresh.go`, `backend/internal/service/account_ops_balance.go`
- 结论：Provider balance status 的连接/余额/可选 spend 观测分离和 disabled probe stale/unknown 状态已在 mature provider handler、remote、refresh 和 account ops balance 中实现，且有单元/Postgres 测试。
- 当前分支证据：`backend/internal/handler/admin/mature_provider_connection.go`; `backend/internal/handler/admin/mature_provider_remote.go`; `backend/internal/handler/admin/provider_spend_refresh.go`; `backend/internal/service/account_ops_balance.go`; `backend/internal/service/account_ops_balance_test.go`; `backend/internal/server/routes/mature_providers_refresh_postgres_test.go`

### 269. `8ce60f178c81d9f64dfdb73439f9acc2efc5c3ee` — 建议 `migrated`

- 上游提交：Merge pull request #1150 from Yukino-Akane/fix/anthropic-400-unprocessable-failover
- 上游 first-parent：`bb0f93d0f47b22665b4a0e018eb5c1393219ea69`
- 上游运行时变更文件（审计索引）：`backend/internal/service/gateway_upstream_response.go`
- 结论：Anthropic 400 generic unprocessable request 的账号级 failover 已在 GatewayService.shouldFailoverOn400 中加入，并有专门 400 回归测试。
- 当前分支证据：`backend/internal/service/gateway_upstream_response.go`; `backend/internal/service/gateway_upstream_response_400_test.go`

## 仍需优先闭环的 partial 项

- 229/235/238：补齐或明确排除 Codex protected replay metadata、standalone context、readable shadow/diagnostics，并用生产入口测试证明，而不是只保留 fixture。
- 243：把 PR1110 repair 拆成 DeepSeek、兼容路由、请求边界和 recovery 子契约，补齐缺失的 Gemini Responses compatibility 与 upstream protocol routing 证据。
- 246：补齐账户运维余额状态组件或明确现有统一组件完全覆盖上游页面契约。
- 261/262：补齐 AI Ops group recovery 页面/API 入口及 settings search 接入；现有基础组件不能替代完整页面闭环。
- 267：将 rate policy 从 model/UI 实验代码接入正式 BEpusdt handler/route/order quote 调用链，并为管理员页面提供可验证入口。

## 审计结论

本范围 41 项中，建议 `migrated` 26 项、`equivalent` 3 项、`approved_exclusion` 4 项、`partial` 8 项。由于仍有 8 项为 `partial`，本范围不能据此宣称 v2.27.0 全量对齐完成；本报告也没有改变账本中的 `unreviewed` 状态。
