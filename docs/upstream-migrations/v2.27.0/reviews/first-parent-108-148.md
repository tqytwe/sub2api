# v2.27.0 upstream audit — first-parent entries 108–148

Audit date: 2026-12-05
Candidate: `/data/projects/sub2api-v2270-clean`, branch `sync/upstream-v2270-clean`, HEAD `69538c61adc6b5f1e7f3dc9b8aeee95dfd861d6b`.
Upstream lock/source: commit SHAs from `docs/upstream-migrations/v2.27.0/v2.21.2-first-parent.tsv`; each behavior summary is from the merge commit's first-parent diff (`git diff <first-parent> <merge-commit>`). Range is TSV ordinal 108 through 148 inclusive (41 commits), SHA `fe554b9653714f9e225527e053306920ab4f74dc` through `c76d8d3de146408e35b79814955088b355c66135`; `8dedf05db37c870265e04327defb9e96e7787603` is ordinal 143 within this range.

This is a read-only recommendation report. No repository files or dispositions were changed. The candidate working tree was already dirty; evidence below describes the checked-out candidate files. No tests were run in this audit. A `migrated` recommendation means behavior/code and test evidence are present by source inspection, not that those tests were executed. `partial` means there is a concrete behavior/UI gap visible in this candidate. `approved_exclusion` is recommended only for release metadata or a test-only upstream change with no production diff; record approval in the ledger separately if required by its governance.

## Item-by-item findings

### 108 — `fe554b9653714f9e225527e053306920ab4f74dc` — #957 quality Candy confirmation
- Upstream behavior: OAuth degradation actions now require an eligible, current scheduled-test plan/lease and current configuration revision before accepting the Candy retest; stale, duplicate, or superseded results cannot trigger degradation. It also aligns the UI notice and action wording with the actual 429/Candy conditions.
- Candidate evidence: `backend/internal/repository/oauth_degradation_actions.go`, `backend/internal/repository/oauth_degradation_probe_fixture_integration_test.go`, `backend/internal/repository/quality_rate_limit_integration_test.go`, `backend/internal/service/oauth_degradation_candy.go`, `backend/internal/service/oauth_degradation_candy_test.go`, `frontend/src/components/admin/operations/OAuthDegradationCard.vue`, `frontend/src/components/admin/operations/AutoConfigHistory.vue`, `frontend/src/utils/oauthDegradation.ts`.
- Recommendation: **migrated** — lease/revision fencing, stale review rejection, and Candy UI exist in the fork implementation and tests.

### 109 — `0591a20643bf0754b8130965cad1018a5a08c6a9` — #958 smart-ops sidebar merge
- Upstream behavior: remove channel-operations/profit-operations/account-ops as separate configurable entries and expose the consolidated channel-configuration entry; normalization removes obsolete entries and defaults change accordingly.
- Candidate evidence: `frontend/src/components/admin/operations/SmartOpsNav.vue`, `frontend/src/components/layout/AppSidebar.vue`, `frontend/src/router/index.ts`, `frontend/src/views/admin/AccountOpsView.vue`, `frontend/src/views/admin/ChannelOperationsView.vue`. The upstream-targeted `backend/internal/service/account_ops.go` and `frontend/src/components/admin/operations/SmartOpsNav.vue` are absent; `/admin/channel-config` is not registered in `frontend/src/router/index.ts`.
- Recommendation: **partial** — existing pages remain independently reachable and the consolidated channel-config entry/normalization behavior is missing from the candidate.

### 110 — `78e2d6e4f0750c69c889abe2e39af663626cb7be` — #960 New API converted declaration rate
- Upstream behavior: derive a converted USD declaration multiplier for eligible New API accounts, preserve the raw upstream declaration and configured cost, and sort/display consistently; honor the per-account opt-out.
- Candidate evidence: `backend/internal/repository/account_repo.go`, `backend/internal/repository/new_api_authorization_integration_test.go`, `frontend/src/components/account/UpstreamBillingRateCell.vue`, `frontend/src/components/account/__tests__/UpstreamBillingRateCell.spec.ts`, `backend/internal/domain/platforms.go`.
- Recommendation: **migrated** — server-side validated group snapshot and UI conversion/opt-out are represented in code and tests.

### 111 — `575322e64c4c7a295c1e2fbb6bf38be78bda24cd` — #961 OAuth replay tool controls
- Upstream behavior: safely normalize legacy Codex `functions`/`function_call` controls for HTTP replay, refuse ambiguous mixed control projections, and declare hosted web-search history only under valid replay conditions to avoid upstream 409s.
- Candidate evidence: `backend/internal/service/openai_409_omit_history.go`, `backend/internal/service/openai_responses_ingress_compat.go`, `backend/internal/service/openai_codex_transform.go`, `backend/internal/service/openai_409_controls_integrity_test.go`, `backend/internal/service/openai_409_controls_integrity_test.go`, `backend/internal/service/openai_oauth_passthrough_test.go`.
- Recommendation: **migrated** — equivalent behavior is integrated into the fork's current recovery/ingress modules; the historical `openai_oauth_web_search_history.go` filename is not present, so evidence is cited from its current call sites and tests.

### 112 — `8678e88f4dfb6bfb718993db8a2a15b4a6af8282` — #963 Ciallo quality question type
- Upstream behavior: add Ciallo question generation/judging and expose it in account quality operations and scheduled-test flows.
- Candidate evidence: `backend/internal/service/ciallo.go`, `backend/internal/service/ciallo_test.go`, `backend/internal/service/quality_random_question.go`, `backend/internal/service/scheduled_test_runner_service.go`, `backend/internal/handler/admin/account_handler.go`, `frontend/src/components/admin/account/CialloPanel.vue`, `frontend/src/views/admin/AccountQualityView.vue`, `frontend/src/utils/intelligenceTest.ts`.
- Recommendation: **migrated** — execution, judging, API/UI surface and tests are present.

### 113 — `337c218d4fb6c75c9ee803486733ddfbf4ffcbae` — #966 WS follow-up tool evidence
- Upstream behavior: preserve tool-result provenance and assistant history during WebSocket/OAuth bridge continuation, including large-history paths.
- Candidate evidence: `backend/internal/service/openai_ws_agent_recovery.go`, `backend/internal/service/openai_ws_http_bridge.go`, `backend/internal/service/openai_ws_http_bridge_history.go`, `backend/internal/service/openai_ws_http_bridge_history_test.go`, `backend/internal/handler/openai_ws_http_bridge_history_test.go`.
- Recommendation: **migrated** — bridge history and recovery support are present with targeted tests.

### 114 — `95c238232a859a15535e3f6cfc98c5b8963cfd48` — #967 Qwen/Wan video and per-second billing
- Upstream behavior: route Qwen video requests to eligible Qwen accounts, support Wan protocols, quote by model/resolution and settle by actual billed seconds while retaining task metadata.
- Candidate evidence: `backend/internal/service/qwen_video.go`, `backend/internal/service/qwen_video_test.go`, `backend/internal/service/openai_videos.go`, `backend/internal/service/openai_videos_test.go`, `backend/internal/handler/openai_videos.go`, `backend/internal/handler/grok_media.go`, `backend/internal/service/openai_gateway_usage.go`, `backend/internal/server/routes/gateway.go`.
- Recommendation: **migrated** — account capability, routes, request forwarding and Wan billing paths are implemented with service tests.

### 115 — `77a32f2b2345ca87eed1195310ebe81d82f280a2` — #968 preserve Qwen video scheduler capability
- Upstream behavior: include `qwen_video_protocol` in scheduler account snapshots so Qwen video eligibility is not lost after cache/snapshot construction.
- Candidate evidence: `backend/internal/repository/scheduler_cache.go`, `backend/internal/service/account.go`, `backend/internal/service/qwen_video.go`, `backend/internal/service/qwen_video_test.go`.
- Recommendation: **migrated** — the scheduler snapshot field and consumer capability checks exist.

### 116 — `e982e67a0f910f05c0e44e61c866593e42fc7b07` — #969 profit daily-query performance
- Upstream behavior: bound report account aggregation to accounts actually represented in priced usage (plus selected cohort), and compute historical request count from the same priced relation to avoid expensive broad scans.
- Candidate evidence: `backend/internal/repository/profit_operations.go`, `backend/internal/repository/profit_operations_account_usage.go`, `backend/internal/repository/profit_operations_account_usage_integration_test.go`, `backend/internal/repository/dashboard_aggregation_repo.go`.
- Recommendation: **migrated** — bounded account aggregation and account-usage report path are present; integration coverage exists.

### 117 — `946e19d7a58a13386695dceb32acce1ed61e5e73` — #970 omit empty Wan media/ratio
- Upstream behavior: omit empty/null media and unspecified aspect ratio from fixed-duration Wan request bodies.
- Candidate evidence: `backend/internal/service/qwen_video.go` (`fixedDurationBody`), `backend/internal/service/qwen_video_test.go` (`TestWanFixedDurationTextOnlyWireBody`).
- Recommendation: **migrated**.

### 118 — `53e1561c5893eaf96c1ef588cab53ba58e842b6f` — #965 cross-platform gateway accounts
- Upstream behavior: add an explicit gateway account type; resolve platform from the request target; preserve correct gateway account identity and usage/billing platform across protocols; keep concurrency shared across target platforms.
- Candidate evidence: `backend/internal/domain/constants.go`, `backend/internal/service/gateway_account.go`, `backend/internal/service/gateway_usage_billing.go`, `backend/internal/service/new_api_cost.go`, `backend/internal/service/usage_log.go`, `backend/internal/repository/concurrency_cache_integration_test.go`, `backend/internal/service/gateway_account_test.go`, `backend/internal/service/gateway_usage_billing_fallback_test.go`.
- Recommendation: **migrated** — gateway identity/platform resolution and shared usage path are present with focused coverage.

### 119 — `84c8d869fcd45588df74a5a60ba3a94b89601ccd` — #964 independent 429 tests and two quality confirmations
- Upstream behavior: schedule/deduplicate independent OAuth 429 retests; enforce lifecycle/model sampling fences; preserve OAuth degradation and isolation state on account edits; apply the configured target-model action after repeated confirmed wrong answers or rate limits.
- Candidate evidence: `backend/internal/repository/oauth_429_tasks.go`, `backend/internal/repository/oauth_429_observation_fences.go`, `backend/internal/repository/oauth_429_routing.go`, `backend/internal/repository/oauth_429_worker_integration_test.go`, `backend/internal/repository/account_repo.go`, `backend/internal/repository/oauth_degradation_actions.go`, `backend/internal/service/oauth_429_worker.go`, `backend/internal/service/oauth_degradation_candy.go`, `backend/migrations/387_oauth_429_independent_tests.sql`, `backend/migrations/389_oauth_429_observation_indexes.sql`, `backend/migrations/391_oauth_429_observation_fences.sql`.
- Recommendation: **migrated** — worker queue, fences, persistence and transactional account-action rules appear in the candidate.

### 120 — `f3ee68d65e3d2e6c327c7aa808afdb2e0502a722` — #972 error-log platform filter
- Upstream behavior: add an admin platform filter for usage/error records, clear incompatible filters on tab changes and handle stale asynchronous responses.
- Candidate evidence: `backend/internal/repository/ops_repo.go`, `frontend/src/components/admin/usage/UsageFilters.vue`, `frontend/src/views/admin/UsageView.vue`, `frontend/src/views/admin/__tests__/UsageView.platform.spec.ts`, `backend/internal/repository/ops_repo_error_where_test.go`.
- Recommendation: **migrated** — query and UI filter exist. (The wildcard test path identifies the UsageView test family; individual test names were not exhaustively run.)

### 121 — `dd484e658527fbdda17d2626cb6fe9726b6eead0` — #976 rename IQ test to probe test
- Upstream behavior: user-facing naming clarifies the no-question probe mode and its result categories; schedule instructions and labels use “probe test.”
- Candidate evidence: `frontend/src/i18n/locales/en/admin/accounts.ts`, `frontend/src/i18n/locales/zh/admin/accounts.ts`, `frontend/src/views/admin/AccountQualityView.vue`, `backend/internal/service/quality_5xx_trigger.go`, `backend/internal/service/quality_probe_targets.go`.
- Recommendation: **migrated** — current labels and quality-probe terminology are present; screenshots are not runtime behavior.

### 122 — `b2c9c440b861cf8149d420905a611d9a55005849` — #974 account probe minimum penalty
- Upstream behavior: configure minimum charged usage for Claude probe calls and propagate the effective usage/charge through gateway response and customer-cost details.
- Candidate evidence: `backend/internal/service/account_probe_penalty.go`, `backend/internal/service/gateway_usage_billing.go`, `backend/internal/service/customer_cost_details.go`, `backend/internal/handler/probe_penalty_response.go`, `backend/internal/service/account_probe_penalty_test.go`, `frontend/src/components/account/ProbePenaltySettings.vue`, `frontend/src/components/account/EditAccountModal.vue`, `frontend/src/components/admin/usage/UsageTable.vue`.
- Recommendation: **migrated** — configuration, usage propagation and customer-visible accounting are implemented.

### 123 — `ccd36917cddce0a5b3945e167c684f7e8f42d338` — #973 OAuth 429 observation fences follow-up
- Upstream behavior: strengthen 429 task deduplication, lease/lifecycle fencing and per-model observation sampling, and preserve account state while policy is evaluated.
- Candidate evidence: `backend/internal/repository/oauth_429_observation_fences.go`, `backend/internal/repository/oauth_429_routing.go`, `backend/internal/repository/oauth_429_tasks.go`, `backend/internal/service/oauth_429_request_metadata.go`, `backend/internal/service/oauth_429_worker.go`, `backend/migrations/391_oauth_429_observation_fences.sql`, `backend/internal/repository/oauth_429_worker_integration_test.go`.
- Recommendation: **migrated** — observation fences and schema support are present.

### 124 — `253dc0544dda51a33c1f1a8ca785140d82949f46` — #975 upstream v0.2.24 integration
- Upstream behavior: broad upstream integration of v0.2.24 runtime, admin and protocol changes, adapted to the fork's production architecture.
- Candidate evidence: `docs/upstream-migrations/v2.27.0/DIFFERENCE_AUDIT.md` (records whole-sync baseline and evidence inventory), `backend/internal/service/gateway_service.go`, `backend/internal/service/openai_gateway_forward.go`, `backend/internal/service/openai_gateway_messages.go`, `backend/internal/service/openai_gateway_scheduling.go`, `backend/internal/server/routes/admin.go`, `backend/internal/server/routes/gateway.go`, `backend/internal/handler/admin/ops_ai_handler.go`, `backend/internal/service/mcp_oauth_service_test.go`, `frontend/src/router/index.ts`, `frontend/src/components/layout/AppSidebar.vue`.
- Recommendation: **migrated** — current candidate contains the broad runtime/admin surfaces introduced through the v0.2.24 integration. This item spans many files; the listed paths are representative, not an exhaustive per-file map.

### 125 — `a25b88dd8846d39b71f39ebf5877e5c1c4194aca` — #977 DeepSeek content rejection 403/SLA exclusion
- Upstream behavior: classify DeepSeek content-policy rejection as client/content rejection (403) and exclude it from account SLA degradation penalties.
- Candidate evidence: `backend/internal/service/deepseek_content_rejection.go`, `backend/internal/service/deepseek_content_rejection_test.go`, `backend/internal/service/ops_client_rejection.go`, `backend/internal/service/ops_client_rejection_test.go`, `backend/internal/service/deepseek_chat_sse.go`.
- Recommendation: **migrated**.

### 126 — `ee260eb01c83d30bfe1e95dc62b2fb4f23e1c4af` — #978 preserve probe penalty on concurrent account edits
- Upstream behavior: an account update omitting probe-penalty fields must preserve the latest values under row lock, rather than overwrite a concurrent change with stale form state.
- Candidate evidence: `backend/internal/repository/account_repo.go`, `backend/internal/repository/account_extra_intent_integration_test.go`, `backend/internal/service/account_probe_penalty.go`.
- Recommendation: **migrated** — concurrent merge logic and repository-level regression coverage are present.

### 127 — `8e7a233de514f1d1ec49509d666d834540998206` — #979 DeepSeek Pro official plaza price alias
- Upstream behavior: use the official DeepSeek V4 Pro reference price for the `deepseek-pro` plaza alias without replacing the customer channel price.
- Candidate evidence: `backend/internal/service/model_plaza_service.go`, `backend/internal/service/model_plaza_service_test.go`.
- Recommendation: **migrated**.

### 128 — `04478a2e1a658c03c8632fc79e28255ef354c094` — #980 model-plaza currency settings
- Upstream behavior: independently configure customer-price and official-reference currencies and the USD/CNY conversion rate, persist/return/audit settings, and format prices consistently.
- Candidate evidence: `backend/internal/service/model_plaza_currency.go`, `backend/internal/service/model_plaza_currency_test.go`, `backend/internal/handler/admin/setting_handler.go`, `backend/internal/handler/admin/setting_handler_update.go`, `backend/internal/handler/admin/setting_handler_audit.go`, `backend/internal/handler/dto/settings.go`, `frontend/src/utils/plazaCurrency.ts`, `frontend/src/components/settings/ModelPlazaCurrencySettings.vue`, `frontend/src/components/modelPlaza/PlazaModelPricingTable.vue`.
- Recommendation: **migrated** — settings API, persistence path and display formatter are present.

### 129 — `6177f4a3c9bad1bf82dafee03f4f684748b66107` — #983 encrypted session owner cooldown
- Upstream behavior: when the original OAuth account/model is temporarily cooling down during encrypted-session recovery, return a retry deadline instead of silently losing affinity or selecting an unsafe owner.
- Candidate evidence: `backend/internal/service/openai_account_runtime_block_fastpath.go`, `backend/internal/service/openai_agent_message_recovery.go`, `backend/internal/service/openai_account_runtime_block_fastpath_test.go`, `backend/internal/service/openai_agent_quota_failover_test.go`.
- Recommendation: **migrated** — recovery owner/runtime-block handling and retry evidence are present.

### 130 — `de9bb25c4368dcd3c86b8c587cb15e0c4d0617b0` — #982 wallet settlement admission
- Upstream behavior: serialize wallet settlement per user before opening the settlement transaction, limiting balance-row lock contention and connection-pool exhaustion.
- Candidate evidence: `backend/internal/repository/billing_admission.go`, `backend/internal/repository/usage_billing_repo.go`, `backend/internal/service/usage_billing_delivery.go`, `backend/internal/repository/usage_billing_staged_lanes_test.go`.
- Recommendation: **migrated** — admission lane and delivery integration exist.

### 131 — `8e82519372110cca8740e47134ac6c1fd568d613` — #986 gateway request compression / Codex import defaults
- Upstream behavior: commit body implements safer Codex import defaults (the merge subject mentions gateway request compression); defaults avoid accidentally omitting/overwriting established import values.
- Candidate evidence: `backend/internal/handler/admin/account_codex_import.go`, `backend/internal/handler/admin/custom_admin_key_codex_import.go`, `backend/internal/service/custom_admin_key_codex_import.go`, `backend/internal/service/custom_admin_key_codex_import_test.go`, `frontend/src/utils/codexQuickConfig.ts`, `frontend/src/utils/codexQuickConfig.ts`, `frontend/src/utils/__tests__/codexQuickConfig.spec.ts`.
- Recommendation: **migrated** — current import defaults and relevant tests are present. The merge subject/body mismatch is retained here as an audit caveat; recommendation is based on the actual diff.

### 132 — `6068f84deba4b956f4de242bb1baf75afb8ca554` — #971 gateway management follow-up
- Upstream behavior: complete cross-platform gateway account management, credential validation and atomic account/group updates, including usage platform correctness.
- Candidate evidence: `backend/internal/service/gateway_account.go`, `backend/internal/service/account_service.go`, `backend/internal/repository/gateway_account_transaction.go`, `backend/internal/repository/gateway_request_admission.go`, `backend/internal/repository/gateway_request_candidates.go`, `backend/internal/handler/admin/account_handler.go`, `backend/internal/service/gateway_account_test.go`, `backend/internal/repository/gateway_account_transaction.go`, `frontend/src/components/account/GatewayAccountFields.vue`, `frontend/src/views/admin/AccountsView.vue`.
- Recommendation: **migrated** — account transaction, admission and admin account UI are present. The exact upstream `platformCatalog.ts` path is absent, but fork platform metadata is represented in `backend/internal/domain/platforms.go` and current account form components.

### 133 — `b176b2690016b1ac5c24aa445782a318685f3b54` — #984 Anthropic media MIME and invalid payload handling
- Upstream behavior: convert supported Anthropic image/document media based on MIME type and reject malformed/unsupported payloads safely before upstream forwarding.
- Candidate evidence: `backend/internal/pkg/apicompat/anthropic_media.go`, `backend/internal/service/anthropic_stream_integrity_test.go`, `backend/internal/pkg/apicompat/responses_to_anthropic_request.go`, `backend/internal/service/gateway_forward_as_responses.go`, `backend/internal/service/openai_gateway_responses_anthropic_native.go`.
- Recommendation: **migrated** — MIME-aware compatibility conversion and source validation are present.

### 134 — `330d1fb85c16e02e628a54ed81d4739f70f5b855` — #989 platform-aware operations alerts
- Upstream behavior: show the anomalous platform prominently in alert emails and include per-platform health summaries.
- Candidate evidence: `backend/internal/service/ops_alert_platform.go`, `backend/internal/service/ops_alert_platform_test.go`, `backend/internal/service/ops_alert_evaluator_service.go`, `backend/internal/service/notification_email_service.go`, `backend/internal/repository/ops_alert_platform.go`.
- Recommendation: **migrated**.

### 135 — `9c55c27875bb5ba98611368c2179790248cc71ea` — #987 preserve native Anthropic stream usage
- Upstream behavior: preserve known/unknown usage through native Anthropic streaming, flush final usage/error state and refuse incomplete streams that otherwise look successful.
- Candidate evidence: `backend/internal/service/anthropic_sse_frame.go`, `backend/internal/service/gateway_anthropic_passthrough.go`, `backend/internal/service/gateway_upstream_response.go`, `backend/internal/service/openai_gateway_messages_anthropic_native.go`, `backend/internal/service/openai_gateway_responses_anthropic_native.go`, `backend/internal/service/anthropic_flush_failure_test.go`, `backend/internal/service/anthropic_stream_integrity_test.go`.
- Recommendation: **migrated** — stream framing and usage-integrity behavior are present with focused tests.

### 136 — `bae9438103d998a7a265149cd7f3d9e9f45f0065` — #990 release v2.24.0
- Upstream behavior: changes only `backend/cmd/server/VERSION` to the upstream release value.
- Candidate evidence: `backend/cmd/server/VERSION`, `docs/upstream-migrations/v2.27.0/README.md` (source lock/release identity).
- Recommendation: **approved_exclusion** — upstream patch contains release metadata only; fork build/release versioning is independently managed. This classification does not assert deployment.

### 137 — `01e85c08d3b7d7cca562daedb6071ca1e9be59ac` — #992 recover profit report after canceled shared flight
- Upstream behavior: retry once when a live waiter joined a singleflight computation that failed because the canceled leader's context was unwinding; preserve ordinary failures and caller cancellation behavior.
- Candidate evidence: `backend/internal/handler/admin/profit_operations_cache.go`, `backend/internal/handler/admin/profit_operations_cache.go`.
- Recommendation: **migrated** — bounded retry and concurrency regression cases are implemented.

### 138 — `0fce6c21162a58375322e3b6a0db836542e8c560` — #991 Anthropic native usage flush follow-up
- Upstream behavior: retain native Anthropic unknown-usage semantics and propagate errors from final usage flush through all streaming adapters and request capture.
- Candidate evidence: `backend/internal/requestcapture/response_observer.go`, `backend/internal/service/gateway_forward_as_chat_completions.go`, `backend/internal/service/gateway_forward_as_responses.go`, `backend/internal/service/gateway_forward_compat_stream.go`, `backend/internal/service/gateway_upstream_response.go`, `backend/internal/service/openai_gateway_chat_completions_anthropic_native.go`, `backend/internal/service/openai_gateway_messages_anthropic_native.go`, `backend/internal/service/openai_gateway_responses_anthropic_native.go`, `backend/internal/service/anthropic_flush_failure_test.go`.
- Recommendation: **migrated** — finalization/error propagation appears integrated across native and compatibility paths.

### 139 — `06f2ecdba3294ba4b0241030cf456e01f94852e4` — #993 Antigravity unused-quota reset deadline
- Upstream behavior: do not display a moving reset deadline for quota records that have not been used.
- Candidate evidence: `backend/internal/service/antigravity_quota_fetcher.go`, `backend/internal/pkg/antigravity/quota_summary_test.go`, `backend/internal/pkg/antigravity/quota_summary.go`.
- Recommendation: **migrated** — summary/deadline projection is implemented and unit-covered.

### 140 — `d00979cf999fb03e4db63680e3f7125e7e67bcf8` — #994 DeepSeek SSE normalization
- Upstream behavior: retain validation/normalization of DeepSeek streaming output format before forwarding to OpenAI Chat Completions clients.
- Candidate evidence: `backend/internal/service/deepseek_chat_sse.go`, `backend/internal/service/openai_gateway_chat_completions_raw.go`, `backend/internal/service/deepseek_chat_sse_test.go`.
- Recommendation: **migrated**.

### 141 — `f7aa96045609ba240ef4266cb2df322fde2de242` — #996 compact channel/account operations panels
- Upstream behavior: consolidate channel/account operations navigation into a channel-configuration page with grouped channel/account rules, wallet-based account views and profit reporting; update localized UI and navigation.
- Candidate evidence: `frontend/src/components/admin/operations/channelRuleGroups.ts`, `frontend/src/components/admin/operations/AccountOpsRuleList.vue`, `frontend/src/views/admin/AccountOpsView.vue`, `frontend/src/views/admin/ChannelOperationsView.vue`, `frontend/src/views/admin/ProfitOperationsView.vue`, `frontend/src/router/index.ts`, `frontend/src/components/layout/AppSidebar.vue`.
- Missing evidence: `frontend/src/views/admin/ChannelConfigView.vue`, `frontend/src/views/admin/__tests__/ChannelConfigView.spec.ts`, and the upstream localized `channelConfig.ts` files do not exist in the candidate. Current pages remain separately routed.
- Recommendation: **partial** — individual operations/reporting pieces exist, but the upstream consolidated page/navigation contract is absent.

### 142 — `0755d5ef037f64d203828d0edcc513764b69e1d2` — #995 release v2.24.1
- Upstream behavior: changes only `backend/cmd/server/VERSION` to the upstream release value.
- Candidate evidence: `backend/cmd/server/VERSION`, `docs/upstream-migrations/v2.27.0/README.md`.
- Recommendation: **approved_exclusion** — release metadata only; fork release version remains independently managed.

### 143 — `8dedf05db37c870265e04327defb9e96e7787603` — #998 Astra reissue clock-boundary test fix
- Upstream behavior: adjusts only `backend/internal/service/astra_ticket_lifecycle_test.go` timing assertions to avoid a flaky cross-second comparison; merge diff has no production-file changes.
- Candidate evidence: `backend/internal/service/openai_astra_pro_mode_test.go`, the upstream test file is absent in the candidate; no corresponding Astra ticket lifecycle implementation/test was found under that filename.
- Recommendation: **approved_exclusion** — upstream commit is test-only and changes no shipped behavior. The candidate lacks this upstream regression test, so this exclusion says the changed test is not a production migration requirement; it does not claim the test runs here.

### 144 — `d4da8128d0eb8b7dc457220db6541a3488857c1c` — #1002 retain assistant history in WS bridge continuation
- Upstream behavior: preserve ordinary OAuth bridge assistant history across turns, alongside tool outputs, and distinguish delivered from replayed history.
- Candidate evidence: `backend/internal/service/openai_ws_http_bridge.go`, `backend/internal/service/openai_ws_http_bridge_history.go`, `backend/internal/service/openai_ws_http_bridge_history_test.go`, `backend/internal/handler/openai_ws_http_bridge_history_test.go`, `backend/internal/service/openai_ws_forwarder_ingress.go`.
- Recommendation: **migrated** — history preservation and handler/service regression tests are present.

### 145 — `056e2ed80f6c491bb84758adbaa7b2510d8cc258` — #1001 durable billing batches
- Upstream behavior: stage and durably batch usage billing by user, maintain ordered lanes/admission and safely apply user/platform quota changes with idempotent delivery.
- Candidate evidence: `backend/internal/repository/billing_admission.go`, `backend/internal/repository/usage_billing_delivery.go`, `backend/internal/repository/usage_billing_repo.go`, `backend/internal/repository/usage_billing_staged_batch.go`, `backend/internal/repository/usage_billing_staged_lanes.go`, `backend/internal/repository/usage_billing_staged_batch_integration_test.go`, `backend/internal/repository/usage_billing_staged_lanes_test.go`, `backend/internal/repository/usage_billing_staged_commit_test.go`, `backend/internal/service/usage_billing_delivery.go`, `backend/internal/repository/usage_billing_staged_lanes_test.go`, `backend/internal/repository/usage_billing_staged_batch.go`.
- Recommendation: **migrated** — staged durable batch flow and integration/unit evidence exist.

### 146 — `426dc42d673ce2376073739cb03866ae6d586009` — #1000 quota failover and sticky affinity
- Upstream behavior: recognize quota refusals before execution as failover-eligible, carry quota/refusal scope through gateway and handler paths, and preserve OAuth retry affinity while avoiding unsafe retries after delivery/cancellation.
- Candidate evidence: `backend/internal/handler/failover_loop.go`, `backend/internal/handler/openai_gateway_handler.go`, `backend/internal/service/gateway_service.go`, `backend/internal/service/openai_gateway_forward.go`, `backend/internal/service/openai_agent_message_recovery.go`, `backend/internal/service/openai_gateway_upstream_errors.go`, `backend/internal/service/openai_agent_quota_failover_test.go`, `backend/internal/handler/openai_encrypted_history_quota_failover_test.go`, `backend/internal/handler/openai_responses_failover_cancel_test.go`.
- Recommendation: **migrated** — typed quota/failover state and cancellation/affinity regression coverage are present.

### 147 — `496ee2b193e5d1df060e94605bb473435c042a0e` — #1004 profit window account-usage aggregation
- Upstream behavior: support account-usage-based profit snapshots with financial rollups, window building state, current account/channel attribution and distinct account/user cost formulas.
- Candidate evidence: `backend/internal/repository/account_usage_financial.go`, `backend/internal/repository/profit_operations_account_usage.go`, `backend/internal/repository/profit_operations_account_usage_integration_test.go`, `backend/internal/repository/dashboard_aggregation_repo.go`, `backend/internal/service/profit_operations.go`, `backend/internal/handler/admin/profit_operations.go`, `backend/migrations/393_account_usage_financial_rollups.sql`, `frontend/src/components/admin/operations/ProfitAnalytics.vue`.
- Recommendation: **migrated** — rollup migration, report paths and integration/UI evidence are present.

### 148 — `c76d8d3de146408e35b79814955088b355c66135` — #1005 business-key balance timeout handling
- Upstream behavior: give rate lookup its own timeout and permit the separate Sub2API business-key balance request after a rate timeout, while skipping it for disallowed upstreams/statuses; extend single/batch admin HTTP client timeouts for bounded multi-wave requests.
- Candidate evidence: `backend/internal/service/upstream_balance_probe.go`, `backend/internal/service/upstream_balance_probe_test.go`, `backend/internal/service/upstream_billing_probe.go`, `frontend/src/api/admin/accounts.ts`, `frontend/src/api/__tests__/admin.accounts.upstreamBillingProbe.spec.ts`.
- Recommendation: **migrated** — timeout eligibility, balance fallback and matching client timeout bounds are implemented and tested.

## Summary

- `migrated`: 36
- `partial`: 2 — `0591a206...` (#958 smart-ops/channel-config navigation), `f7aa9604...` (#996 consolidated ChannelConfigView page/navigation)
- `approved_exclusion`: 3 — `bae94381...` and `0755d5ef...` (release metadata only), `8dedf05d...` (test-only timing fix; no production diff)
- Total reviewed in this batch: 41

The concrete unresolved item from this range is the consolidated ChannelConfig navigation/page contract: candidate currently has separate operations pages and does not contain `frontend/src/views/admin/ChannelConfigView.vue` or the matching route. The report does not change migration state; this recommendation should be considered before any ledger update.
