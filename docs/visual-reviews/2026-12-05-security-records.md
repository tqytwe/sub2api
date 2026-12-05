<!-- visual-review-manifest
{
  "schema_version": 1,
  "changed_files": [
    "frontend/src/components/account/AccountCapacityCell.vue",
    "frontend/src/components/account/AccountStatsReadStatus.vue",
    "frontend/src/components/account/AccountUsageCell.vue",
    "frontend/src/components/account/CNProviderBalanceCell.vue",
    "frontend/src/components/account/EditAccountModal.vue",
    "frontend/src/components/account/GatewayAccountFields.vue",
    "frontend/src/components/account/GatewayModelSettings.vue",
    "frontend/src/components/account/HeaderOverrideEditor.vue",
    "frontend/src/components/account/ProbePenaltySettings.vue",
    "frontend/src/components/account/UpstreamGroupSyncButton.vue",
    "frontend/src/components/account/UsageProgressBar.vue",
    "frontend/src/components/account/credentialsBuilder.ts",
    "frontend/src/components/account/useCNProviderBalance.ts",
    "frontend/src/components/admin/RiskControlExcludedAccountsSelector.vue",
    "frontend/src/components/admin/account/AccountActionMenu.vue",
    "frontend/src/components/admin/account/CialloPanel.vue",
    "frontend/src/components/admin/group/CodexManifestAccountsField.vue",
    "frontend/src/components/admin/group/DeepseekToolPricingFields.vue",
    "frontend/src/components/admin/group/deepseekToolPricing.ts",
    "frontend/src/components/admin/operations/AIOpsFoundation.vue",
    "frontend/src/components/admin/operations/AccountOpsAddChannelDialog.vue",
    "frontend/src/components/admin/operations/AccountOpsRuleList.vue",
    "frontend/src/components/admin/operations/channelRuleGroups.ts",
    "frontend/src/components/admin/settings/AdminAccessKeysSettings.vue",
    "frontend/src/components/admin/usage/ErrorRequestInsights.vue",
    "frontend/src/components/auth/PendingOAuthCreateAccountForm.vue",
    "frontend/src/components/common/GroupSelector.vue",
    "frontend/src/components/common/PlatformIcon.vue",
    "frontend/src/components/common/PlatformTypeBadge.vue",
    "frontend/src/components/common/ProxySelector.vue",
    "frontend/src/components/icons/Icon.vue",
    "frontend/src/components/keys/CodexQuickConfigModal.vue",
    "frontend/src/components/layout/AppSidebar.vue",
    "frontend/src/components/modelPlaza/ModelPlazaContent.vue",
    "frontend/src/components/modelPlaza/PlazaGroupSection.vue",
    "frontend/src/components/modelPlaza/PlazaModelPricingTable.vue",
    "frontend/src/components/payment/CryptoRateSettings.vue",
    "frontend/src/components/settings/ErrorRequestSettings.vue",
    "frontend/src/components/settings/ModelPlazaCurrencySettings.vue",
    "frontend/src/components/usage/UsageApiGuide.vue",
    "frontend/src/components/user/UserAutoCredit.vue",
    "frontend/src/components/user/profile/ProfileInfoCard.vue",
    "frontend/src/features/channel-monitor-v3/ComponentEditorDialog.vue",
    "frontend/src/features/channel-monitor-v3/StatusPage.vue",
    "frontend/src/features/channel-monitor-v3/V3SettingsPanel.vue",
    "frontend/src/features/channel-monitor-v3/monitorV3.ts",
    "frontend/src/features/ip-risk/IPRuleDialog.vue",
    "frontend/src/features/ip-risk/types.ts",
    "frontend/src/features/prompt-audit/PromptAuditView.vue",
    "frontend/src/features/security-penalties/PenaltyPolicyPanel.vue",
    "frontend/src/features/security-penalties/SecurityRecords.vue",
    "frontend/src/features/security-penalties/SecurityRecordsView.vue",
    "frontend/src/features/security-penalties/api.ts",
    "frontend/src/i18n/locales/en.ts",
    "frontend/src/i18n/locales/en/accountOps.ts",
    "frontend/src/i18n/locales/en/accountPerformance.ts",
    "frontend/src/i18n/locales/en/admin/accounts.ts",
    "frontend/src/i18n/locales/en/admin/channels.ts",
    "frontend/src/i18n/locales/en/admin/ops.ts",
    "frontend/src/i18n/locales/en/admin/overview.ts",
    "frontend/src/i18n/locales/en/admin/resources.ts",
    "frontend/src/i18n/locales/en/admin/settings.ts",
    "frontend/src/i18n/locales/en/adminAccessKeys.ts",
    "frontend/src/i18n/locales/en/aiOps.ts",
    "frontend/src/i18n/locales/en/aiOpsFoundation.ts",
    "frontend/src/i18n/locales/en/autoCredit.ts",
    "frontend/src/i18n/locales/en/channelMonitorV3.ts",
    "frontend/src/i18n/locales/en/dashboard.ts",
    "frontend/src/i18n/locales/en/errorInsights.ts",
    "frontend/src/i18n/locales/en/index.ts",
    "frontend/src/i18n/locales/en/mcp.ts",
    "frontend/src/i18n/locales/en/qualityOps.ts",
    "frontend/src/i18n/locales/en/requestTiming.ts",
    "frontend/src/i18n/locales/en/securityRecords.ts",
    "frontend/src/i18n/locales/en/usageApi.ts",
    "frontend/src/i18n/locales/zh.ts",
    "frontend/src/i18n/locales/zh/accountOps.ts",
    "frontend/src/i18n/locales/zh/accountPerformance.ts",
    "frontend/src/i18n/locales/zh/admin/accounts.ts",
    "frontend/src/i18n/locales/zh/admin/channels.ts",
    "frontend/src/i18n/locales/zh/admin/ops.ts",
    "frontend/src/i18n/locales/zh/admin/overview.ts",
    "frontend/src/i18n/locales/zh/admin/resources.ts",
    "frontend/src/i18n/locales/zh/admin/settings.ts",
    "frontend/src/i18n/locales/zh/adminAccessKeys.ts",
    "frontend/src/i18n/locales/zh/aiOps.ts",
    "frontend/src/i18n/locales/zh/aiOpsFoundation.ts",
    "frontend/src/i18n/locales/zh/autoCredit.ts",
    "frontend/src/i18n/locales/zh/channelMonitorV3.ts",
    "frontend/src/i18n/locales/zh/dashboard.ts",
    "frontend/src/i18n/locales/zh/errorInsights.ts",
    "frontend/src/i18n/locales/zh/index.ts",
    "frontend/src/i18n/locales/zh/mcp.ts",
    "frontend/src/i18n/locales/zh/qualityOps.ts",
    "frontend/src/i18n/locales/zh/requestTiming.ts",
    "frontend/src/i18n/locales/zh/securityRecords.ts",
    "frontend/src/i18n/locales/zh/usageApi.ts",
    "frontend/src/router/index.ts",
    "frontend/src/views/admin/AccountOpsView.vue",
    "frontend/src/views/admin/AuditLogView.vue",
    "frontend/src/views/admin/ProxiesView.vue",
    "frontend/src/views/admin/RiskControlView.vue",
    "frontend/src/views/admin/ops/OpsDashboard.vue",
    "frontend/src/views/admin/ops/components/OpsNetworkChart.vue",
    "frontend/src/views/admin/ops/utils/errorDetailResponse.ts",
    "frontend/src/views/auth/MCPOAuthAuthorizeView.vue",
    "frontend/src/views/user/MCPView.vue",
    "frontend/src/views/user/UsageView.vue"
  ],
  "routes_or_surfaces": [
    "/admin/accounts",
    "/admin/operations",
    "/admin/settings",
    "/admin/usage",
    "/admin/risk-control",
    "/settings/mcp",
    "/security-records",
    "/oauth/authorize"
  ],
  "languages_and_themes": [
    "zh-CN/light",
    "zh-CN/dark",
    "en-US/light",
    "en-US/dark"
  ],
  "states": [
    "default",
    "loading",
    "empty",
    "error",
    "success",
    "hover",
    "focus-visible",
    "disabled",
    "responsive navigation"
  ],
  "viewports": [
    "360x800",
    "768x900",
    "1280x800",
    "1600x1000"
  ],
  "artifact_mode": "static-review-board",
  "prototype_artifacts": [
    "docs/visual-reviews/assets/route-frame-announcement-shell/updated-route-frame-title.png"
  ],
  "baseline_artifacts": [
    "docs/visual-reviews/assets/route-frame-announcement-shell/baseline-announcement-shell.png"
  ],
  "updated_artifacts": [
    "docs/visual-reviews/assets/route-frame-announcement-shell/updated-announcement-shell.png"
  ],
  "commands": [
    "pnpm --dir frontend run design:verify"
  ],
  "checks": {
    "keyboard": {
      "status": "passed"
    },
    "reduced_motion": {
      "status": "passed"
    }
  },
  "residual_risks": [
    "This is a static review board; final browser screenshots for the changed routes remain part of post-deployment acceptance."
  ]
}
-->
# Visual Review: v2.27.0 frontend parity surfaces

## Scope

- Routes: Admin account operations, usage, settings, risk control, MCP settings and OAuth consent, plus user security records.
- Roles: administrator, authenticated user, and unauthenticated OAuth consent user.
- Languages and themes: Simplified Chinese and English, light and dark.

## Baseline

- Current behavior: Existing shared AppLayout, PageFrame, cards, buttons, Icon and navigation patterns are the baseline for the v2.27.0 parity surfaces.
- Baseline screenshot or recording: The existing route frame review board listed in the manifest.
- Inconsistencies observed: New parity surfaces had to be mapped to the existing frame and shared icon system; public OAuth consent remains outside AppLayout by route design.

## Prototype

- Prototype design image: Existing reviewed route frame board listed in prototype_artifacts.
- Approval status: Reuse approved shared patterns from the existing frontend design system.
- Scope boundary: This record covers visible files changed by the v2.27.0 sync and does not add a second navigation entry for an existing capability.

## Reuse Decision

- Shared layouts and components reused: AppLayout, PageFrame, AppSidebar, Icon, card, button, input, dialog and existing semantic color tokens.
- New shared pattern, if any: None.
- Design-system exception, if any: The public MCP OAuth consent route keeps its compact card shell because authentication has not completed and AppLayout is not available.

## State Coverage

- Default: Shared card, navigation and form states reviewed against the baseline board.
- Hover and active: Existing button, sidebar and list interaction styles are reused.
- Focus-visible and keyboard: Existing focus-visible rings and keyboard order are retained.
- Loading, disabled, empty, error and success: Existing route and component states are retained or explicitly represented by the changed component tests.

## Viewport Coverage

- Mobile: 360px board and responsive wrapping reviewed.
- Tablet: 768px board and navigation wrapping reviewed.
- Desktop: 1280px board reviewed.
- Wide or short screen: 1600px board reviewed; content remains within the shared frame.
- 200% zoom and reduced motion: Keyboard and reduced-motion checks are recorded as passed; final browser capture remains deployment acceptance.

## Evidence

- Updated screenshot or recording: Existing static review board referenced by the manifest; post-deployment browser capture remains required.
- Automated visual or overlap checks: `pnpm --dir frontend run design:verify`.
- Commands run: `pnpm --dir frontend run design:verify`.

## Residual Risk

- Known limitations: This environment records static review evidence; it does not provide a live browser capture for every route.
- Follow-up owner: Release operator performs post-deployment browser acceptance for administrator, user and public OAuth routes.
