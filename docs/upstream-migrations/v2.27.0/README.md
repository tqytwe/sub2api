# v2.27.0 上游同步账本

上游正式版 v2.27.0 于 2026 年 12 月 3 日（北京时间）发布，源码锁定 `e51db71ff7dceea1b343ad39bf48e84c0fb1ce95`。本批次从生产分支 `6706682ea1c908466c35dc705495ca5f12fa0337` 的干净工作树重新开始，保留 Fork 定制，按上游正式版逐项核对。

当前状态为 `in_progress`，`fully_migrated=false`。代码、迁移、页面、API、权限、导航、计费、测试、PR、部署和三身份生产验收全部完成并有证据后，才可以关闭本账本。

## 交接入口

- [工程接手](../../ENGINEERING_HANDOFF.md)
- [认知成本审查](../../ENGINEERING_ONBOARDING_REVIEW_2026-12-04.md)
- [逐提交处置](./dispositions.json)
- [差异审查](./DIFFERENCE_AUDIT.md)
- [v2.26.1 至 v2.27.0 清单](./v2.26.1-first-parent.tsv)
- [v2.23.1 至 v2.27.0 累计清单](./v2.23.1-first-parent.tsv)
- [v2.21.2 至 v2.27.0 累计清单](./v2.21.2-first-parent.tsv)

## 当前进度（2026 年 12 月 4 日）

- GitHub 正式发布与远端 tag 复核通过。工作树 `/data/projects/sub2api-v2270-clean` 为 `sync/upstream-v2270-clean`，当前改动尚未提交。旧候选不作为本批次输入。
- 管理员版本候选记录 `2.27.0`、锁定源码 SHA 和 `upstream_fully_migrated=false`。管理员接口回归待后端应用编译通过后重跑。
- MCP 管理只使用 `/settings/mcp`，由用户或管理员当前侧栏与同一功能开关控制。OAuth 授权有独立协议路由。用量 API 指南复用现有用量页，`GET /v1/usage/records` 已接入网关和 Wire。明细 API 使用现有 Key 鉴权、重新读取权威的 Key/用户归属，并沿用分组与客户端限制。HTTP、仓库和跨实例权限回归仍待主候选验证。
- 两种语言各补齐 179 个缺失键。定向 i18n 和相关组件共 195 项通过。全前端复跑 5,233 通过、116 失败、40 跳过，另有 32 个运行期错误。该快照包含风险控制测试修复前的 25 个失败，修复后该测试文件单跑 25/25。视觉门禁仍失败。[前端检查记录](./FRONTEND_REVIEW.md)
- 账号运维余额服务、Anthropic SSE 读取和网关准入已补服务层，隔离验证分别通过 132 个测试、360 个测试及子测试、27 个测试。区域核心包已通过竞态检查。生产接线及主候选编译仍有缺口，服务层隔离测试不能替代主候选验证。
- PostgreSQL 16 用生产代码基线的迁移文件建立隔离数据库，验证候选迁移从 496 条升级到 516 条，重跑仍为 516 条。保留两组 Fork 历史表，校验迁移 404 的记录及两个索引。线上数据库核对待部署时完成。[数据库记录](./DATABASE.md)
- 累计 270 项提交中仍有 162 项开放，`--require-merge-ready` 退出失败。PR、合并、Zeabur 部署和三身份生产验收均待完成。

接手后先在 `backend` 运行下列命令。当前主候选仍会报告服务层编译错误。按源码锁定提交核对每个运行链路，从服务、仓库、路由和 Wire 一起验证，再更新处置账本。

```bash
GOPROXY=https://goproxy.cn go test -gcflags='github.com/Wei-Shaw/sub2api/internal/service=-e' -run '^$' ./cmd/server ./internal/handler ./internal/server/routes
```

最近一次完整编译诊断位于 `/tmp/v2270-service-compile-all.log`，前端全量诊断位于 `/tmp/v2270-vitest-after-i18n.log`。优先处理区域计量与调度、计费快照、风控、OAuth 429 和设置接口间未合入的依赖。并行接手前核对当前工作树持有的未提交改动。

## 2026 年 12 月 4 日追加进度（继续集成）

- 当前候选分支已有接手审查文档提交 `8f4e407d499274bd7ee583e2e60b6ab1bd90e5b2`；该提交只改交接与审查文档。候选分支随后新增配置与 API 修复提交（`a8e8ccd59`、`76eb08c35`），完整验证仍未通过。
- 实时后端编译复查：`GOPROXY=https://goproxy.cn go test -gcflags='github.com/Wei-Shaw/sub2api/internal/service=-e' -run '^$' ./cmd/server ./internal/handler ./internal/server/routes` 仍失败，最新日志 `/tmp/v2270-service-compile-after-retry.log`。`RetryAfterMaxSeconds` 的配置字段已补齐，但该包仍有大量未闭合依赖；之前的诊断在补齐字段后仍涉及区域认证、区域计量、内容审核、账单快照、WebSocket 转发、设置等，后续复核见下方。该字段配置定向测试在隔离 worktree 通过；整包编译仍失败。
- 实时前端 Vitest：668 个文件中 643 通过、22 失败、3 跳过；5,393 项测试中 5,306 通过、47 失败、40 跳过，另有 32 个运行期错误。日志 `/tmp/v2270-vitest-live.log`。失败横跨账户 API、分组定价、账户运维、翻译覆盖、模型广场等，尚未完成分类修复和复跑。
- 已识别并提交账单探测客户端超时修复：单账号 45 秒、批量 225 秒；其定向测试 3/3 通过，候选提交为 `76eb08c35`。这仅关闭一个前端失败，不代表前端全量通过。
- `python3 scripts/check_upstream_dispositions.py --verify-git` 仍报告累计 270 项、162 项开放；合并就绪和 `fully_migrated` 门禁未通过。当前没有 PR、合并、部署或生产验收。
- 下一步：等待内容审核、前端失败类别和错误闭包工作包提供隔离补丁；逐补丁审查来源与范围后接入，再获取新的主候选编译/全量测试证据。禁止以空实现或过滤失败来制造通过。

## 2026 年 12 月 4 日晚间复核

- GitHub 发布 API 确认 v2.27.0 发布于北京时间 2026 年 12 月 3 日 03:13，正式 tag 解引用到 `e51db71ff7dceea1b343ad39bf48e84c0fb1ce95`。远端 `play/main` 仍为 `6706682ea1c908466c35dc705495ca5f12fa0337`。候选远端分支和 PR 尚未创建，生产部署及浏览器验收待完成。
- 管理员账号余额快照的两条中英文文案已接入现有翻译作用域。冷访问和静态覆盖、视频按秒计费标签、余额组件及探测接口定向共 126 项通过。Magpie 和 Key 页导入合同在现有入口复核 86 项通过。账号列表代理接口及故障隔离测试 16 项通过。
- 前端全量快照为 5,316 通过、37 失败、40 跳过，另有 32 个运行期错误，日志 `/tmp/v2270-vitest-after-locale-billing-1204.log`。该快照运行时，Magpie 和账号列表定向修复尚未全部接入。完整前端测试及视觉门禁仍待通过。
- Antigravity 按选定端点查询模型目录，并与旧回退调用共用实现。补回系统消息与通知在协议转换中的顺序。`go test -tags unit ./internal/pkg/antigravity -count=1 -json` 通过，共 316 个测试及子测试。
- 接入 Claude 响应的思考 Token、缓存和 Prompt 用量状态，以及上下文超限的 Anthropic 原生 HTTP 路径和 Ops 分类。Ops 分类定向 18 个子测试通过，完整服务和路由回归待服务包可编译后验证。
- 内容审核排除账号工作包已接入候选，隔离验证覆盖管理员设置、仓储与跨账号缓存隔离。类别配置及快路径依赖仍需补齐。后端服务器、处理器和路由编译的服务层诊断从本轮初始 185 条降至接入该工作包后的 142 条，日志 `/tmp/v2270-compile-after-moderation-1204.log`。模型广场管理员读写和公开汇率读取随后接入，待下次编译和定向验证。
- Fork 完整性复跑失败，包含视觉治理与若干后端编译阻断，日志 `/tmp/v2270-fork-integrity-resume.log`。累计账本保持 270 项、162 项开放，`--require-merge-ready` 拒绝合并，`fully_migrated=false`。

## 交付条件

1. 每个累计上游提交有终态处置和实现/复用/排除证据。
2. 功能、API、权限、菜单、导航、页面操作和管理员版本信息逐项核对，重复入口不得新增。
3. 迁移按完整文件名、校验和、依赖顺序核对；不改写已部署 SQL，破坏性差异单独审查。
4. 后端、前端、迁移、Fork 完整性和完整构建通过；PR CI 通过并以可追溯 merge 进入 `play/main`。
5. 部署 SHA、健康、关键 API、数据对账和用户本机游客、普通用户、管理员验收均有证据。

未满足条件前，后台和账本继续显示 `fully_migrated=false`。

## 2026 年 12 月 5 日进度复核

- 当前候选 PR：[#463](https://github.com/tqytwe/sub2api/pull/463)，分支 `sync/upstream-v2270-clean`，当前 HEAD `d57cf43d689490c77d5f06b4a8a4f969db6bf275`，目标仍为 `play/main`。该 PR 尚未合并，也没有生产部署或线上 SHA/健康/API/三身份验收证据。
- 管理员嵌入版本 `backend/cmd/server/VERSION` 已从历史值改为 `2.27.0`；更新服务仍按来源锁定 v2.27.0 的上游基线和 SHA 展示，`fully_migrated` 仍为 `false`，因此不会把未完成状态误报为完整同步。
- v2.27.0 新增提交的只读逐项审查已记录在 `reviews/first-parent-108-148.md`、`reviews/first-parent-149-188.md`、`reviews/first-parent-189-228.md`、`reviews/first-parent-229-269.md`。这些报告是基于候选 `69538c61` 的静态审查建议，不是当前 HEAD 的终验；真实缺口仍开放，报告建议须按现有代码、测试和 CI 结果复核后才可写入终态账本。
- 本轮发现直接套用上游提交会与 Fork 的文件边界和调用链冲突，相关未验证补丁已通过后续 revert 返回到其原有候选内容；其失败 CI 不能视作通过。当前 `d57cf43d` 的 PR CI 正在重新运行，最终结果待全量门禁完成。
- 仍有累计账本开放项；`python3 scripts/check_upstream_dispositions.py --verify-git --require-merge-ready` 未通过。代码对齐、页面/导航/API 权限、数据库迁移、全量测试、差异账本和生产交付任一未闭环前，不得合并或部署，也不得将 `fully_migrated` 改为 `true`。
