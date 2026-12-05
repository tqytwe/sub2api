# 安全记录页视觉审查

- 日期：2026-12-05
- artifact_mode：existing-upstream-browser-evidence
- 原型图：`docs/screenshots/security-penalties/records-unrestricted.png`（上游 v2.27.0 实际浏览器渲染，用作页面布局和样式复用参考）
- 基线图：`docs/screenshots/security-penalties/profile-before.png`（改动前用户个人资料实际渲染）
- 参考实现：`frontend/src/features/prompt-audit/PromptAuditView.vue`、`frontend/src/views/user/UsageView.vue`、共享 `AppLayout` 与现有卡片/按钮。
- 边界：只新增一个 `/security-records` 用户入口和页面；个人资料内不再重复嵌入同一记录组件；管理员设置复用现有提示词审计页。
- 内容隐私：安全事件不复制完整提示词；事件页展示命中摘要，原始文本遵循现有提示词审计访问和保留设置。
- 状态矩阵：loading、loaded/restricted、loaded/unrestricted、empty、error、pagination disabled/enabled；hover/focus-visible/loading/disabled 使用现有按钮样式。
- 视口：360/768/1280/1600；浅色/深色；中英文。
- 证据限制：原型/基线截图为上游既有浏览器渲染；本次修改后截图尚未生成，生产视觉与真实浏览器验收仍待部署后完成。
