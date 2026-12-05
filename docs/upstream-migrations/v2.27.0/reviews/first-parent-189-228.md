# Sub2API v2.27.0 上游差异审计：v2.21.2-first-parent.tsv 序号 189-228

审计日期：2026-12-05
审计仓库：`/data/projects/sub2api-v2270-clean`
审计分支：`sync/upstream-v2270-clean`
当前候选 HEAD：`69538c61adc6b5f1e7f3dc9b8aeee95dfd861d6b`
上游锁定版本：`upstream-ranxi/release/v2.27.0` (`e51db71ff7dceea1b343ad39bf48e84c0fb1ce95`)
范围来源：`docs/upstream-migrations/v2.27.0/v2.21.2-first-parent.tsv`

## 审计口径

- `migrated`：当前 Fork 有对应的生产实现和针对性回归测试，代码表面与上游提交的运行契约一致；本报告仍不替代整包测试、CI 或生产验收。
- `equivalent`：Fork 通过自己的实现边界提供了同一用户/运行契约，有可定位的实现与测试证据，不要求复制上游文件布局。
- `partial`：只能证明部分实现、仍有未验证的关键行为、存在已知缺口，或上游删除/变更与当前 Fork 仍保留的功能发生未审批分歧。
- `approved_exclusion`：只有在有明确的项目批准记录时才可使用。本范围没有找到可引用的 `tqytwe/sub2api` issue/PR 批准，因此本报告没有把任何项目建议为该终态。
- 证据路径均相对于仓库根目录；上游提交本身用提交 SHA 标识，建议复核时以 `git show <sha>^1..<sha>` 重新查看完整 diff。
- 这次只写入本报告，没有修改 `dispositions.json`、代码、测试或账本。

## 汇总

| 建议终态 | 数量 | 说明 |
|---|---:|---|
| migrated | 27 | 有生产实现和定向测试证据；仍需在整版门禁中复跑 |
| equivalent | 0 | 本段没有足够强的“Fork 替代实现已证明等价”证据 |
| partial | 13 | 聚合同步、版本标记、未审批保留功能、已知 WS/准入缺口或缺少完整行为证明 |
| approved_exclusion | 0 | 没有审批引用，不能擅自使用 |

特别需要继续处理的项目：189、190、196、200、205、207、208、213、215、216、218、219、224；其中 213/216 是 Issue 1081 单组/简单模式准入链，219 是 additional_tools 历史恢复证据不足。

---

## 逐项审计

### 189 — `b0e3760b1aa6bca0d4cbec191113b4a97dcdc2b4`

上游主题：`sync/upstream-v0.2.25`，120 个文件、5581 行新增，包含账号、网关、运维、计费、WS、前端和大量测试/CI 的聚合同步。

建议终态：**`partial`**

理由：这是一个跨域聚合提交，当前 Fork 能找到很多对应模块，但无法用当前已有的局部证据证明 75 个运行时代码文件的行为全部与上游一致。将整批提交直接标为 `migrated` 会把多个独立功能的缺口隐藏起来。

可验证证据：

- `backend/internal/service/account_upstream_group_sync.go`
- `backend/internal/service/openai_gateway_forward.go`
- `backend/internal/service/openai_ws_forwarder_payload.go`
- `backend/internal/service/openai_compact_stream_bridge.go`
- `backend/internal/repository/account_repo.go`
- `backend/internal/handler/admin/account_upstream_billing_probe.go`
- `frontend/src/views/admin/AccountsView.vue`
- `backend/internal/repository/account_repo_codex_ticket_test.go`
- `backend/internal/service/openai_ws_protocol_forward_test.go`
- `backend/internal/handler/admin/account_upstream_billing_probe_test.go`

缺口：需要把该聚合提交拆成可审查的功能簇，逐簇给出运行测试结果；当前不能用“文件存在”证明整批提交等价。

### 190 — `0fa2cb6ac91effee2a45b933bb44b460f05a8c49`

上游主题：发布 `v2.25.0`，仅更新 `backend/cmd/server/VERSION`。

建议终态：**`partial`**

理由：当前 `backend/cmd/server/VERSION` 仍为 `0.2.14`，而上游该发布提交写入 `2.25.0`；当前更新服务把审核基线写为 `2.27.0`，但不能替代编译时嵌入的实际应用版本。版本标识存在真实不一致，不能标为 `equivalent` 或 `approved_exclusion`。

可验证证据：

- `backend/cmd/server/VERSION`
- `backend/cmd/server/main.go`
- `backend/internal/service/update_service.go`
- `backend/internal/service/update_service_test.go`
- 上游 `0fa2cb6ac91effee2a45b933bb44b460f05a8c49`

### 191 — `199dd2e2c8c2fbd9a46feb7054cbba4773210d43`

上游主题：统一账号限流标记与筛选口径，限流筛选允许与错误、临时不可调度状态重叠。

建议终态：**`migrated`**

理由：候选包含 repository 查询口径、管理员账号列表行为和前端批量筛选回归测试；测试覆盖未来 reset 时间及重叠状态。

可验证证据：

- `backend/internal/repository/account_repo.go`
- `backend/internal/repository/account_repo_rate_limit_filter_integration_test.go`
- `backend/internal/repository/account_repo_integration_test.go`
- `frontend/src/views/admin/AccountsView.vue`
- `frontend/src/views/admin/__tests__/AccountsView.bulkEdit.spec.ts`

### 192 — `d0e89c4f8bbaaf545716fa998a200e36aa56d74f`

上游主题：Anthropic `stream_incomplete` 按 502 处理，并允许空响应在未提交给客户端前换线。

建议终态：**`migrated`**

理由：候选保留了 stream incomplete 的语义状态、空响应换线边界以及已输出内容后的失败处理，并有服务层流边界、部分用量和 streaming 回归测试。

可验证证据：

- `backend/internal/service/gateway_forward.go`
- `backend/internal/service/gateway_upstream_response.go`
- `backend/internal/service/anthropic_stream_boundaries_test.go`
- `backend/internal/service/gateway_forward_partial_usage_test.go`
- `backend/internal/service/gateway_streaming_test.go`

### 193 — `6d2c174a0b16d61e895a724d763c47e4f82b36cc`

上游主题：管理员密钥全权兼容模式，覆盖 admin key scope、路由、幂等和前端管理。

建议终态：**`migrated`**

理由：候选有完整的 adminaccess policy/catalog、custom admin key 各资源处理器和 scope/idempotency 回归测试；这不是只添加菜单，而是后端权限边界已经存在。

可验证证据：

- `backend/internal/pkg/adminaccess/policy.go`
- `backend/internal/pkg/adminaccess/catalog.go`
- `backend/internal/handler/admin/custom_admin_keys.go`
- `backend/internal/handler/admin/custom_admin_key_accounts.go`
- `backend/internal/handler/admin/custom_admin_key_users.go`
- `backend/internal/service/custom_admin_keys.go`
- `backend/internal/service/custom_admin_key_full_access_test.go`
- `backend/internal/handler/admin/custom_admin_key_idempotency_scope_test.go`
- `backend/internal/server/routes/custom_admin_key_full_access_test.go`

### 194 — `79fad5af7383c7ad4d5d0ba0413f9370f19736e1`

上游主题：Anthropic 分组不支持模型时换号，耗尽后返回 404，并区分 SSE/流式场景。

建议终态：**`migrated`**

理由：候选的 Anthropic passthrough、通用 forward 和 upstream response 层都存在模型能力失败换线逻辑，且有 handler failover 和 SSE 回归测试。

可验证证据：

- `backend/internal/service/gateway_anthropic_passthrough.go`
- `backend/internal/service/gateway_forward.go`
- `backend/internal/service/gateway_upstream_response.go`
- `backend/internal/handler/gateway_handler.go`
- `backend/internal/handler/gateway_handler_stream_failover_test.go`
- `backend/internal/service/gateway_upstream_response_sse_test.go`

### 195 — `785a860f914165125ab48509c23cbd78a60c3848`

上游主题：分别控制 OAuth JSON 导入和 2FA 登录后的自动调度，增加 2FA admission 配置。

建议终态：**`migrated`**

理由：候选已有独立的 JSON/2FA 调度字段、导入流程接线、2FA admission 状态和 OAuth 自动配置校验，并有服务、repository、handler 和 HTTP 集成测试。

可验证证据：

- `backend/internal/service/oauth_auto_config.go`
- `backend/internal/service/openai_two_fa_admission.go`
- `backend/internal/service/oauth_import_scheduling_test.go`
- `backend/internal/service/openai_two_fa_admission_test.go`
- `backend/internal/repository/openai_two_fa_admission.go`
- `backend/internal/repository/openai_two_fa_admission_integration_test.go`
- `backend/internal/repository/oauth_import_scheduling_http_integration_test.go`
- `backend/internal/handler/admin/account_codex_import.go`
- `frontend/src/views/admin/AutoConfigView.vue`

限制：主候选历史上曾有 OAuth RPM/导入调度编译阻断，终态落账前必须在当前整包状态重跑这些定向测试。

### 196 — `f8266e03997fcd7a29997f78dbfd766c20b6c163`

上游主题：准备 `v2.25.1`，仅更新 `backend/cmd/server/VERSION`。

建议终态：**`partial`**

理由：当前 `backend/cmd/server/VERSION` 为 `0.2.14`，没有对应 `2.25.1` 的版本标记。审核基线字段不是该发布文件的替代物。

可验证证据：

- `backend/cmd/server/VERSION`
- `backend/cmd/server/main.go`
- `backend/internal/service/update_service.go`
- 上游 `f8266e03997fcd7a29997f78dbfd766c20b6c163`

### 197 — `7a214cf2f9d468150b5de079a4ddde35df91e8a8`

上游主题：拦截客户端错误/上下文拒绝，保留 upstream/WS 错误归属和运维记录。

建议终态：**`migrated`**

理由：候选包含 context rejection、WS ops failure、upstream context rejection 和 account response transport 的实现及测试，错误被按网关语义保留而不是简单吞掉。

可验证证据：

- `backend/internal/service/gateway_context_rejection.go`
- `backend/internal/service/upstream_context_rejection.go`
- `backend/internal/service/openai_ws_forwarder_support.go`
- `backend/internal/service/openai_ws_forwarder_v2.go`
- `backend/internal/handler/ops_error_logger.go`
- `backend/internal/handler/ops_context_rejection_test.go`
- `backend/internal/service/compat_context_rejection_test.go`
- `backend/internal/service/gateway_context_rejection_test.go`
- `backend/internal/service/openai_ws_ops_failure_test.go`

### 198 — `4f2275c89960773ac53478b0662bcccbc594f850`

上游主题：OAuth 429 使用 degradation actions，移除模型级永久阻断并保留观察/任务/缓存边界。

建议终态：**`migrated`**

理由：候选有 OAuth 429 tasks、degradation actions、worker、runtime block fast path 和对应 repository/service 集成测试；迁移 `399_remove_oauth_429_model_blocks.sql` 也存在。

可验证证据：

- `backend/internal/repository/oauth_429_tasks.go`
- `backend/internal/repository/oauth_degradation_actions.go`
- `backend/internal/repository/scheduler_cache.go`
- `backend/internal/service/oauth_429_worker.go`
- `backend/internal/service/oauth_degradation_actions.go`
- `backend/internal/service/openai_account_runtime_block_fastpath.go`
- `backend/migrations/399_remove_oauth_429_model_blocks.sql`
- `backend/internal/service/oauth_429_compact_test.go`
- `backend/internal/repository/oauth_429_worker_integration_test.go`
- `frontend/src/components/admin/operations/AutoConfigHistory.vue`

### 199 — `1223977670d1514a4c5fef93ace16eca6d0d26d3`

上游主题：频道监控 v3 的组件模型选择、探测和管理页面。

建议终态：**`migrated`**

理由：候选包含 v3 component model repository、probe/service、迁移和前端组件编辑入口，且有 repository/probe/UI 回归测试。

可验证证据：

- `backend/internal/service/channel_monitor_v3.go`
- `backend/internal/service/channel_monitor_v3_probe.go`
- `backend/internal/service/channel_monitor_v3_probe_test.go`
- `backend/internal/repository/channel_monitor_v3_repo.go`
- `backend/internal/repository/channel_monitor_v3_integration_test.go`
- `backend/migrations/399_channel_monitor_v3_component_models.sql`
- `frontend/src/features/channel-monitor-v3/ComponentEditorDialog.vue`
- `frontend/src/features/channel-monitor-v3/V3SettingsPanel.vue`
- `frontend/src/features/channel-monitor-v3/__tests__/V3SettingsPanel.spec.ts`

### 200 — `4e0529957329fe3c07cc2a57cad7af8fabde9b1d`

上游主题：准备 `v2.25.2`，仅更新版本文件。

建议终态：**`partial`**

理由：当前嵌入版本仍是 `0.2.14`，缺少 `2.25.2` 对应的发布标记。

可验证证据：

- `backend/cmd/server/VERSION`
- `backend/cmd/server/main.go`
- `backend/internal/service/update_service.go`
- 上游 `4e0529957329fe3c07cc2a57cad7af8fabde9b1d`

### 201 — `a1d5143c2c851e8f1dcd85894e820fa0113d2586`

上游主题：Issue 1063 context scheduler attribution，确保上下文拒绝和调度归属正确。

建议终态：**`migrated`**

理由：候选有 OpenAI account scheduler 和 context rejection scheduler 的专门测试，且当前错误/调度实现集中在这两条生产链路。

可验证证据：

- `backend/internal/service/openai_account_scheduler.go`
- `backend/internal/service/openai_context_rejection_scheduler_test.go`
- `backend/internal/service/openai_gateway_service.go`
- `backend/internal/service/gateway_context_rejection.go`
- `backend/internal/service/priority_observation.go`
- `backend/internal/service/priority_observation_test.go`

### 202 — `c64cf7091f2b521e095c1d9f8654485865ba69b5`

上游主题：频道监控状态页隐藏 inline models。

建议终态：**`migrated`**

理由：候选状态页和对应测试都存在，能直接验证 inline model 不显示规则。

可验证证据：

- `frontend/src/features/channel-monitor-v3/StatusPage.vue`
- `frontend/src/features/channel-monitor-v3/__tests__/StatusPage.spec.ts`

### 203 — `c052e2b254f1bca7a9d20c9613aeb7c60de55a5f`

上游主题：DeepSeek Key 显示通用用量窗口。

建议终态：**`migrated`**

理由：候选账号用量组件已经有通用窗口逻辑和 DeepSeek 专门测试，属于直接的前端行为迁移。

可验证证据：

- `frontend/src/components/account/AccountUsageCell.vue`
- `frontend/src/components/account/__tests__/AccountUsageCell.spec.ts`
- `frontend/src/components/account/__tests__/AccountUsageCell.deepseekBalance.spec.ts`
- `frontend/src/i18n/locales/en/admin/accounts.ts`
- `frontend/src/i18n/locales/zh/admin/accounts.ts`

### 204 — `3c954fd570491e97fdc45938bc8540a694090164`

上游主题：质量检测连续三轮 HTTP 429 后逐轮计入降智，增加持久化轮次、服务判定、迁移和后台展示。

建议终态：**`migrated`**

理由：候选拥有 `quality_rate_limit` repository/service、迁移 400、质量 worker 接线、定向单元和 integration 测试以及后台类型/页面。

可验证证据：

- `backend/internal/repository/quality_rate_limit.go`
- `backend/internal/repository/quality_rate_limit_integration_test.go`
- `backend/internal/service/quality_rate_limit.go`
- `backend/internal/service/quality_rate_limit_test.go`
- `backend/migrations/400_quality_429_rounds.sql`
- `backend/internal/service/account_test_service.go`
- `backend/internal/service/pelican_scheduled.go`
- `frontend/src/views/admin/AccountQualityView.vue`
- `docs/account-quality-operations.md`

### 205 — `c95ce812c7b13f6fc9b3873a82fd9859ffb0e513`

上游主题：准备 `v2.25.3`，仅更新版本文件。

建议终态：**`partial`**

理由：当前嵌入版本仍为 `0.2.14`，不存在 `2.25.3` 发布标记。

可验证证据：

- `backend/cmd/server/VERSION`
- `backend/cmd/server/main.go`
- `backend/internal/service/update_service.go`
- 上游 `c95ce812c7b13f6fc9b3873a82fd9859ffb0e513`

### 206 — `ea9c9e55632fc2d7fedb742efe8277cdb77edb4f`

上游主题：usage billing settlement 重构和旧 usage billing events 退出。

建议终态：**`migrated`**

理由：候选有 billing delivery/recovery repository、service、wire 接线和集成测试；当前采用 Fork 自己的 durable settlement 结构，但接口承担了同一“投递、恢复、幂等结算”职责。

可验证证据：

- `backend/internal/service/usage_billing_delivery.go`
- `backend/internal/repository/usage_billing_repo.go`
- `backend/internal/repository/usage_billing_recovery_scan.go`
- `backend/internal/repository/usage_billing_delivery_integration_test.go`
- `backend/internal/service/openai_live_settlement_outbox.go`
- `backend/internal/repository/live_settlement_outbox_repo.go`
- `backend/internal/service/subscription_settlement_worker.go`
- `backend/internal/service/wire.go`

说明：上游的 `deploy/retire-usage-billing-events.sql` 未作为同名文件保留；这是迁移实现方式差异，生产退出/数据库清理证据仍应在部署前补齐。因此若整版门禁要求同名迁移，应把该项降为 `partial` 复核；本报告暂按运行契约已由 durable settlement 承担记为 `migrated`，属于需要重点复验的一项。

### 207 — `73b3dc4b9ce915be6dcf18a78e7ea31e6f62339d`

上游主题：移除 request diagnostic tables 和相关诊断路径，保留新的 usage/latency/connection 观察面。

建议终态：**`partial`**

理由：候选仍明确保留 request diagnostics 的后台连接/延迟观察页面和后端服务；同时没有上游 `backend/migrations/400_drop_request_diagnostics.sql`。这可能是 Fork 有意保留的产品能力，但当前账本没有审批引用，不能标 `approved_exclusion`；也不能说已按上游移除完成。

可验证证据：

- `frontend/src/views/admin/UsageView.vue`
- `frontend/src/components/admin/usage/UsageConnections.vue`
- `frontend/src/components/admin/usage/LatencyObservabilityPanel.vue`
- `backend/internal/service/latency_observability.go`
- `backend/internal/service/usage_connections.go`
- `backend/internal/repository/latency_observability.go`
- `backend/internal/repository/usage_connections.go`
- 缺失项：`backend/migrations/400_drop_request_diagnostics.sql`
- 上游 `73b3dc4b9ce915be6dcf18a78e7ea31e6f62339d`

### 208 — `d8f00260f44bf6a6d0385eaa92c74841ab5476d5`

上游主题：准备 `v2.25.4`，仅更新版本文件。

建议终态：**`partial`**

理由：当前 `backend/cmd/server/VERSION` 仍为 `0.2.14`，不存在 `2.25.4` 对应版本标记。

可验证证据：

- `backend/cmd/server/VERSION`
- `backend/cmd/server/main.go`
- `backend/internal/service/update_service.go`
- 上游 `d8f00260f44bf6a6d0385eaa92c74841ab5476d5`

### 209 — `8e42e9d924a3279770e5b639d2d422ecf77c59ce`

上游主题：OAuth 429 candy retest，确认降级动作后重新测试并记录历史。

建议终态：**`migrated`**

理由：候选有 degradation actions repository、candy service、确认测试、前端历史展示和文档，行为链条完整可定位。

可验证证据：

- `backend/internal/service/oauth_degradation_candy.go`
- `backend/internal/service/oauth_degradation_candy_test.go`
- `backend/internal/service/oauth_degradation_actions.go`
- `backend/internal/repository/oauth_degradation_actions.go`
- `backend/internal/repository/oauth_degradation_429_integration_test.go`
- `frontend/src/components/admin/operations/AutoConfigHistory.vue`
- `docs/account-auto-config.md`

### 210 — `70abfd1c51e7d3b13ada8aa852bc695c09f9104a`

上游主题：修正服务器 duration 标签。

建议终态：**`migrated`**

理由：候选前端 request timing 文案和 Usage latency 定向测试均存在，功能范围是显示标签而非后端协议。

可验证证据：

- `frontend/src/i18n/locales/en/requestTiming.ts`
- `frontend/src/i18n/locales/zh/requestTiming.ts`
- `frontend/src/components/admin/usage/__tests__/UsageLatencyDisplay.spec.ts`
- `frontend/src/components/admin/usage/UsageTable.vue`

### 211 — `becb95d407b20e5790242eb0f744ae4624aa4e52`

上游主题：Issue 1075 账号维护页显示并发容量，且声明刷新后保持正确。

建议终态：**`migrated`**

理由：候选账号容量 cell、handler DTO/types、AccountsView 刷新与 Lite 页面测试均存在。

可验证证据：

- `backend/internal/handler/admin/account_handler.go`
- `backend/internal/handler/admin/account_concurrency_display_test.go`
- `frontend/src/components/account/AccountCapacityCell.vue`
- `frontend/src/components/account/__tests__/AccountCapacityCell.spec.ts`
- `frontend/src/views/admin/AccountsView.vue`
- `frontend/src/views/admin/__tests__/AccountsView.declarationRefresh.spec.ts`
- `frontend/src/views/admin/__tests__/AccountsView.lite.spec.ts`

### 212 — `204fe3a93a2b10f78e0a0bb80fd253d12e9a9942`

上游主题：Issue 1077 maintenance，WS 账号拒绝、可读 continuation、regional metering 和 HTTP/WS bridge 的安全边界。

建议终态：**`migrated`**

理由：候选有 issue1077 的 handler/service/regional 测试和 WS ingress/payload/http bridge 生产文件，覆盖同 POST、后续 401 和账号拒绝路径。

可验证证据：

- `backend/internal/service/openai_ws_account_rejection.go`
- `backend/internal/service/openai_ws_forwarder_ingress.go`
- `backend/internal/service/openai_ws_forwarder_payload.go`
- `backend/internal/service/openai_ws_forwarder_v2.go`
- `backend/internal/service/openai_ws_http_bridge.go`
- `backend/internal/service/regional_metering.go`
- `backend/internal/service/openai_issue1077_test.go`
- `backend/internal/service/openai_issue1077_regional_test.go`
- `backend/internal/handler/openai_issue1077_test.go`

### 213 — `be1d8306a57bcefe767918da477f85b1b502ffa1`

上游主题：Issue 1081 single-group switch，API key 单组限制/配置、组路由和权限边界。

建议终态：**`partial`**

理由：候选有大量对应实现和测试，但当前已知 Issue 1081 定向测试仍可能把账号选到额外组，续接路由仍可能迁移到其他账号；这说明生产调度入口的组约束没有被完整证明。不能因文件和测试 fixture 存在就标为完成。

可验证证据：

- `backend/internal/service/api_key_multi_group_policy.go`
- `backend/internal/service/gateway_api_key_groups.go`
- `backend/internal/service/openai_turn_admission.go`
- `backend/internal/service/openai_account_scheduler.go`
- `backend/internal/service/gateway_model_availability.go`
- `backend/internal/server/middleware/api_key_admission_owner.go`
- `backend/internal/handler/api_key_issue1081_test.go`
- `backend/internal/service/api_key_issue1081_test.go`
- `backend/internal/service/api_key_issue1081_regional_test.go`
- `backend/internal/service/openai_issue1081_simple_mode_test.go`
- 已知失败证据：代理验证报告中 `TestIssue1081OpenAISimpleMode` 未通过

### 214 — `f2bd632470e381476a8d945c571a3dc0fde16b25`

上游主题：Issue 1063 context limit 诊断/计量口径，增加 SLA 排除并修正拒绝与用量记录关联。

建议终态：**`migrated`**

理由：候选有 context rejection 生产链路、usage log/account response 相关保存与查询、迁移 401 以及上下文长度专项测试，已能定位到运行契约和回归面。

可验证证据：

- `backend/internal/service/gateway_context_rejection.go`
- `backend/internal/service/upstream_context_rejection.go`
- `backend/internal/service/openai_gateway_usage.go`
- `backend/internal/handler/ops_error_logger.go`
- `backend/internal/repository/usage_log_repo_insert.go`
- `backend/internal/repository/usage_log_repo_query.go`
- `backend/migrations/401_usage_sla_excluded.sql`
- `backend/internal/service/openai_chat_responses_context_test.go`
- `backend/internal/service/openai_gateway_response_failed_passthrough_test.go`
- `docs/openai-context-limit-errors.md`

### 215 — `91aa5964529117ef8b60508b8d2349c5427d0ff1`

上游主题：发布 `v2.25.5`，仅更新版本文件。

建议终态：**`partial`**

理由：当前嵌入版本仍为 `0.2.14`，不存在 `2.25.5` 标记。

可验证证据：

- `backend/cmd/server/VERSION`
- `backend/cmd/server/main.go`
- `backend/internal/service/update_service.go`
- 上游 `91aa5964529117ef8b60508b8d2349c5427d0ff1`

### 216 — `e36191710cd40b2c9b2c0d7828f828e23bbbd511`

上游主题：Issue 1081 simple mode primary，简单模式下主组/主账号、续接、WS turn admission 和模型可用性约束。

建议终态：**`partial`**

理由：候选包含大量对应代码和专项测试，但已有定向验证显示 simple mode 仍可能跨组选择或在续接时迁移账号；这属于生产调度行为缺口，不是测试 fixture 缺失。必须修正调度入口并让 Issue 1081 全套测试通过。

可验证证据：

- `backend/internal/service/openai_primary_group.go`
- `backend/internal/service/openai_account_scheduler.go`
- `backend/internal/service/openai_gateway_scheduling.go`
- `backend/internal/service/openai_turn_admission.go`
- `backend/internal/service/gateway_model_availability.go`
- `backend/internal/service/openai_issue1081_simple_mode_test.go`
- `backend/internal/service/api_key_simple_mode_routing_test.go`
- `backend/internal/service/api_key_simple_mode_siblings_test.go`
- `backend/internal/server/middleware/api_key_simple_mode_routing_test.go`
- 已知失败证据：`TestIssue1081OpenAISimpleMode` 定向测试失败

### 217 — `de34fb8c799966188a1afdc02da1458014bba81d`

上游主题：US standard/free service tier procurement，修正免费层采购成本、统计和 usage pricing。

建议终态：**`migrated`**

理由：候选有 account usage financial、dashboard/profit operation 计算、free-tier 迁移和 integration test，且 OpenAI usage pricing 侧有对应接线。

可验证证据：

- `backend/internal/repository/account_usage_financial.go`
- `backend/internal/repository/dashboard_aggregation_repo.go`
- `backend/internal/repository/profit_operations.go`
- `backend/internal/repository/usage_log_repo_stats.go`
- `backend/internal/service/account_stats_pricing.go`
- `backend/internal/service/openai_gateway_usage.go`
- `backend/migrations/402_free_service_tier_statistics.sql`
- `backend/internal/repository/profit_operations_free_tier_integration_test.go`
- `backend/internal/service/openai_subscription_long_context_test.go`

### 218 — `82988694ae4cece6493562cd06bc323c8b290b14`

上游主题：发布 `v2.25.6`，仅更新版本文件。

建议终态：**`partial`**

理由：当前 `backend/cmd/server/VERSION` 仍为 `0.2.14`，没有 `2.25.6` 发布标记。

可验证证据：

- `backend/cmd/server/VERSION`
- `backend/cmd/server/main.go`
- `backend/internal/service/update_service.go`
- 上游 `82988694ae4cece6493562cd06bc323c8b290b14`

### 219 — `012c6fd96d20c67fb78b38f072c551660fb5ba74`

上游主题：Issue 1084 unknown WS history，尤其 additional_tools 历史重建、未知历史诊断和安全恢复。

建议终态：**`partial`**

理由：候选有 unknown history/diagnostics 测试和 WS recovery 文件，但当前审计没有找到足以证明生产恢复链实际保留/重建 `additional_tools` 的完整证据；此前专项审计明确指出该生产逻辑缺失证据。测试文件存在不能替代生产调用链证明。

可验证证据：

- `backend/internal/service/openai_ws_agent_recovery.go`
- `backend/internal/service/openai_lossy_history_restart.go`
- `backend/internal/service/openai_ws_additional_tools_history_test.go`
- `backend/internal/service/openai_ws_history_diagnostics_test.go`
- `backend/internal/handler/openai_ws_unknown_history_test.go`
- `backend/internal/handler/openai_ws_unsent_delta_test.go`
- 需要补强：生产 recovery 函数中 additional_tools 的明确保留/重建路径及端到端测试

### 220 — `76a2e0f308219781833f560e5b642368cd106ad8`

上游主题：Issue 1085 SSE error origin，记录 SSE 投递来源、终止事件和隐私/请求大小边界。

建议终态：**`migrated`**

理由：候选有 `ops_upstream_sse_terminal` 生产实现、终止测试、handler SSE delivery/origin 测试和 sse1085 fixture，证据覆盖 origin、terminal 和已提交响应场景。

可验证证据：

- `backend/internal/service/ops_upstream_sse_terminal.go`
- `backend/internal/service/ops_upstream_sse_terminal_test.go`
- `backend/internal/service/ops_upstream_sse_delivery_test.go`
- `backend/internal/handler/openai_issue1085_request_size_test.go`
- `backend/internal/handler/openai_issue1085_sse_delivery_test.go`
- `backend/internal/handler/openai_issue1085_sse_origin_test.go`
- `backend/internal/testutil/sse1085/fixture.go`
- `backend/internal/service/openai_gateway_response_handling.go`

### 221 — `5888c7862e3916a594fb32b430b2a84aa882a541`

上游主题：DeepSeek 余额展示/credentials 构造和后台账户用量显示。

建议终态：**`migrated`**

理由：候选包含 DeepSeek balance 的账号组件、CN provider balance、credentials builder、文案和专项单元测试。

可验证证据：

- `frontend/src/components/account/AccountUsageCell.vue`
- `frontend/src/components/account/CNProviderBalanceCell.vue`
- `frontend/src/components/account/credentialsBuilder.ts`
- `frontend/src/components/account/__tests__/AccountUsageCell.deepseekBalance.spec.ts`
- `frontend/src/components/account/__tests__/AccountUsageCell.spec.ts`
- `frontend/src/i18n/locales/en/admin/accounts.ts`
- `frontend/src/i18n/locales/zh/admin/accounts.ts`

### 222 — `a5682336513fd5d2ea7a93c4ad18d5c9e85fb2f0`

上游主题：移除旧 usage latency 标签和对应文案。

建议终态：**`migrated`**

理由：候选 UsageTable 已有新的 timing 展示路径，旧标签/文案的专项测试和中英文翻译测试文件存在。

可验证证据：

- `frontend/src/components/admin/usage/UsageTable.vue`
- `frontend/src/components/admin/usage/__tests__/UsageLatencyDisplay.spec.ts`
- `frontend/src/components/admin/usage/__tests__/UsageTable.spec.ts`
- `frontend/src/i18n/locales/en/dashboard.ts`
- `frontend/src/i18n/locales/en/requestTiming.ts`
- `frontend/src/i18n/locales/zh/dashboard.ts`
- `frontend/src/i18n/locales/zh/requestTiming.ts`

### 223 — `d77c6b5f9ed52cbf5da9521bdaddbe98f2e5490a`

上游主题：可配置 upstream rejection matcher/observation，匹配规则版本化并可审计。

建议终态：**`migrated`**

理由：候选保留了独立 upstreamrejection 包、matcher/observation 生产实现、完整 matcher 单元测试和文档。

可验证证据：

- `backend/internal/pkg/upstreamrejection/matcher.go`
- `backend/internal/pkg/upstreamrejection/observation.go`
- `backend/internal/pkg/upstreamrejection/matcher_test.go`
- `docs/upstream-rejection-matcher.md`

### 224 — `eae50e91e2038d675c7e9c338f4a65f2da04a7c5`

上游主题：`sync/upstream-v0.2.26`，298 个文件、19185 行新增的跨域聚合同步。

建议终态：**`partial`**

理由：候选包含 MCP/OAuth、Responses、usage records、模型/账户/前端等大量对应文件，但该聚合提交涵盖 149 个运行时代码文件，且当前主候选仍有服务编译、前端测试和视觉门禁阻断。不能以“新增文件很多”证明整批 v0.2.26 行为完全对齐。

可验证证据：

- `backend/internal/handler/mcp_oauth_handler.go`
- `backend/internal/service/mcp_oauth_service.go`
- `backend/internal/handler/usage_handler.go`
- `backend/internal/service/account_list_usage.go`
- `backend/internal/server/routes/user.go`
- `frontend/src/router/index.ts`
- `frontend/src/views/auth/MCPOAuthAuthorizeView.vue`
- `frontend/src/views/user/MCPView.vue`
- `frontend/src/api/mcp.ts`
- `backend/migrations/403_mcp_oauth_lifecycle_fence.sql`
- `backend/internal/handler/mcp_oauth_handler_test.go`
- `backend/internal/handler/usage_records_test.go`
- `frontend/src/router/__tests__/mcp-route.spec.ts`

缺口：需要按 MCP/OAuth、usage records、Responses keepalive/failover、前端路由/导航、数据库迁移等功能簇拆分验证；整批提交当前不能关闭。

### 225 — `bbd6bc5e79dbd808f4e3e204df0f41505125cc12`

上游主题：官方 CN 余额接入运维阈值并保护观测顺序。

建议终态：**`migrated`**

理由：候选有 CN balance snapshot/observation、account ops 读取与顺序保护的 repository/service integration 测试及前端状态测试。

可验证证据：

- `backend/internal/repository/cn_balance_snapshot.go`
- `backend/internal/service/cn_provider_balance_observation.go`
- `backend/internal/service/cn_provider_balance_service.go`
- `backend/internal/service/account_ops_balance.go`
- `backend/internal/repository/account_ops_cn_balance_integration_test.go`
- `backend/internal/repository/cn_balance_ordering_integration_test.go`
- `backend/internal/repository/cn_balance_ordinary_save_integration_test.go`
- `backend/internal/service/account_ops_cn_balance_test.go`
- `backend/internal/service/cn_provider_balance_service_test.go`
- `frontend/src/components/admin/operations/__tests__/AccountOpsBalanceStatus.spec.ts`
- `docs/account-ops-notifications.md`

### 226 — `c6bcdb314c5788d9c65996c9fbe0e9bf2619ac5d`

上游主题：增加 Resend 邮件服务商、设置接口、订阅到期邮件重发和后台设置页面。

建议终态：**`migrated`**

理由：候选有 email service、settings handler/update/view、subscription expiry 接线、wire 变更、API contract 和中英文前端设置测试。

可验证证据：

- `backend/internal/service/email_service.go`
- `backend/internal/service/email_service_resend_test.go`
- `backend/internal/service/subscription_expiry_service.go`
- `backend/internal/service/subscription_expiry_resend_test.go`
- `backend/internal/handler/admin/setting_handler_email.go`
- `backend/internal/handler/admin/setting_handler_email_test.go`
- `backend/internal/service/setting_update.go`
- `backend/internal/service/settings_view.go`
- `backend/internal/server/api_contract_test.go`
- `frontend/src/views/admin/SettingsView.vue`
- `frontend/src/views/admin/__tests__/SettingsView.spec.ts`
- `docs/email-resend-setup.md`

### 227 — `d7c3b23c2c95be0db1f8acf6b3f81ca63e3a0fc5`

上游主题：保护 Codex HTTP input 转换，允许明确的安全 metadata 投影，保留严格 HTTP continuation 语义。

建议终态：**`migrated`**

理由：候选有 agent message recovery、Codex transform、gateway forward 生产逻辑，以及 handler/service issue842 replay/boundary 测试，能验证 timezone/system promotion 等允许投影和拒绝任意改写。

可验证证据：

- `backend/internal/service/openai_agent_message_recovery.go`
- `backend/internal/service/openai_codex_transform.go`
- `backend/internal/service/openai_gateway_forward.go`
- `backend/internal/handler/openai_issue842_boundaries_test.go`
- `backend/internal/service/openai_issue842_replay_test.go`

### 228 — `87fffb49cc765d6422b153f4de51f113a5147252`

上游主题：Issue 1100 账号用量读取超时与上游声明刷新，增加 bounded list usage 读取和缓存 coalescing。

建议终态：**`migrated`**

理由：候选有 account list usage service/repository、集成和 JSON 测试、管理员 snapshot cache 刷新逻辑、前端声明刷新和 lifetime fixture。

可验证证据：

- `backend/internal/service/account_list_usage.go`
- `backend/internal/repository/account_list_usage.go`
- `backend/internal/repository/account_list_usage_integration_test.go`
- `backend/internal/service/account_list_usage_json_test.go`
- `backend/internal/service/account_list_usage_test.go`
- `backend/internal/handler/admin/snapshot_cache.go`
- `backend/internal/handler/admin/snapshot_cache_test.go`
- `backend/internal/handler/admin/account_handler.go`
- `frontend/src/components/account/AccountStatsReadStatus.vue`
- `frontend/src/components/account/AccountTodayStatsCell.vue`
- `frontend/src/views/admin/__tests__/AccountsView.declarationRefresh.spec.ts`
- `frontend/src/components/account/__tests__/fixtures/lifetime-wire.json`
- `docs/issue1100-account-usage.md`

## 结论与后续处置建议

1. 这 40 项中有 27 项可以先建议为 `migrated`，但必须在当前候选整包测试/编译结果可复现后再正式写入账本。
2. 13 项建议保持 `partial`。其中版本发布项（190、196、200、205、208、215、218）有明确的 `backend/cmd/server/VERSION` 不一致；不是可以通过改 summary 关闭的文档问题。
3. 213 和 216 的 Issue 1081 单组/简单模式准入是生产行为阻断，不能用测试文件存在替代通过结果；应先修复调度和续接调用链，再重新审计。
4. 219 的 additional_tools WS 历史恢复需要生产调用链证据和端到端回归；当前只有测试/诊断面，证据不足。
5. 207 的 request diagnostic removal 与 Fork 保留诊断功能发生产品分歧。没有明确审批引用前，建议保持 `partial`，不要擅自改成 `approved_exclusion`。
6. 189 和 224 是跨域聚合同步提交，应拆成多个功能簇继续审计；当前任何一个总括状态都不能宣称整批“完全对齐”。
7. 本报告未修改 `docs/upstream-migrations/v2.27.0/dispositions.json`。正式落账前，应把本报告中的建议逐项转成带 commit-specific audit anchor 和 concrete implementation/test evidence 的账本条目，并重新运行 `python3 scripts/check_upstream_dispositions.py --verify-git`。
