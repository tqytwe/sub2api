# Visual Review: v2.27.0 frontend first slice

<!-- visual-review-manifest
{
  "schema_version": 1,
  "changed_files": [
    "frontend/src/views/user/MCPView.vue",
    "frontend/src/views/auth/MCPOAuthAuthorizeView.vue",
    "frontend/src/views/user/UsageView.vue",
    "frontend/src/components/usage/UsageApiGuide.vue",
    "frontend/src/router/index.ts",
    "frontend/src/components/layout/AppSidebar.vue"
  ],
  "routes_or_surfaces": ["/settings/mcp", "/oauth/mcp/authorize", "/usage · Usage API tab"],
  "languages_and_themes": ["zh/light", "zh/dark", "en/light", "en/dark"],
  "states": ["loading", "empty", "error", "active grant", "revoked grant", "consent review", "approval", "denial", "usage guide"],
  "viewports": ["360x800", "768x900", "1280x900", "1920x1080"],
  "artifact_mode": "static-review-board",
  "prototype_artifacts": ["docs/visual-reviews/assets/v2270-frontend-first-slice/prototype-mcp-and-usage-api.png"],
  "baseline_artifacts": ["docs/visual-reviews/assets/v2270-frontend-first-slice/baseline-usage.png"],
  "updated_artifacts": ["docs/visual-reviews/assets/v2270-frontend-first-slice/updated-mcp-and-usage-api.png"],
  "commands": [
    "pnpm exec vitest run src/router/__tests__/mcp-route.spec.ts src/views/auth/__tests__/MCPOAuthAuthorizeView.spec.ts src/views/user/__tests__/MCPView.spec.ts src/components/usage/__tests__/UsageApiGuide.spec.ts src/views/user/__tests__/UsageView.spec.ts"
  ],
  "checks": {
    "keyboard": {"status": "not-verified", "reason": "No browser session was used; component tests do not establish keyboard behavior."},
    "reduced_motion": {"status": "not-verified", "reason": "No browser or motion preference session was used."}
  },
  "residual_risks": [
    "The prototype is retrospective and was created after code was applied. It does not satisfy the required pre-implementation prototype review or user confirmation.",
    "All images are static source-derived review boards, not application or browser captures. No claim is made that they reproduce rendered production visuals.",
    "The upstream MCP route metadata and page shell classes still need reconciliation with the Fork route-frame contract; design:check previously reported violations and must be rerun.",
    "MCP now has a candidate sidebar entry and a targeted single-entry/feature-gate test. Component navigation tests passed. Browser role and feature-gate parity and visual checks remain open.",
    "Only the existing Usage page tab is implemented as the usage guide entry; translated cold-start behavior and production screenshots remain unverified."
  ]
}
-->

## Scope

This record covers a partial review of upstream v2.27.0's MCP connection/consent screens and the usage-record API guide. The route additions and guide tab are present in the candidate. The sidebar integration is present in the candidate; the route is discoverable through the normal menu when `mcp_enabled` is true. Component assertions passed for regular users, administrators and simple-mode administrators. Browser visual and keyboard checks remain open.

## Baseline

The source baseline at production SHA `6706682ea1c908466c35dc705495ca5f12fa0337` has a single `/usage` page with usage, error-record and body-traffic tabs. It has no MCP route or guide tab. The baseline board is a static source-derived diagram, not a screenshot.

## Prototype

`assets/v2270-frontend-first-slice/prototype-mcp-and-usage-api.png` is a retrospective static prototype created after implementation. It is included for discussion and visual traceability only. It was not reviewed before implementation and does not satisfy the repository's pre-implementation approval requirement.

## Reuse decision

- Keep the usage API guide inside the existing `/usage` page as one tab; do not add a second navigation destination for the guide.
- Keep MCP connection management at one intended route, `/settings/mcp`, and OAuth consent at the separate protocol callback route `/oauth/mcp/authorize`.
- The candidate now adds one `/settings/mcp` sidebar entry for regular users and administrators, gated by the existing public `mcp_enabled` flag. Admin simple mode uses the same route once because its self-navigation group is hidden. Component tests assert one entry per mode and zero entries when disabled. Browser confirmation remains pending.
- Upstream MCP views currently carry private width/centering and large-radius classes that conflict with the Fork design system. They remain unresolved and are explicitly reported by `pnpm design:check`.

## State and viewport coverage

Component tests cover MCP connection loading/error, grant listing and revocation, consent loading/invalid input/approval/denial, and usage guide rendering. They do not verify visual states in a browser. The listed viewport sizes are targets only; no responsive screenshots have been captured.

## Evidence

- Targeted Vitest passed all 61 tests across the sidebar, MCP route and management page, OAuth consent, the usage guide and the existing usage page.
- `pnpm typecheck` exited successfully.
- `git diff --check` passed at the time of review.
- `pnpm design:check` failed on unresolved contract violations and the absent required rendered evidence.
- The follow-up completed 179 missing keys in each locale. The locale and related component run passed 195 tests across 34 files, including the 47 cold-start locale tests.
- The full follow-up reported 5,233 passed, 116 failed and 40 skipped, plus 32 runtime errors. It started before the Risk Control fixture fix. That file subsequently passed all 25 tests separately. Full evidence is recorded in `/tmp/v2270-vitest-after-i18n.log` and `/tmp/v2270-risk-regression.log`.

## Residual risk

This is a partial review record, not visual approval. Do not treat the static boards as browser screenshots or as satisfying pre-implementation prototype approval. The remaining visual work covers route frames, reviewed prototype boundaries and rendered captures at the required widths, themes, languages and interaction states.
