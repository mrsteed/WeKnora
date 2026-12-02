# 上一轮同步记录对照与 v0.9.1 阶段检查表

日期：2026-12-02。对照 `my_docs/sync_0.8.3` 的 13 份记录，并复核了旧仓库 `docs/` 下的候选版及试运行报告。业务以 v0.8.3 最终提交 `77912c736` 的实现为准。目标为 Git 快照 `a40713369`，存量数据库验收使用 PostgreSQL。

原计划已覆盖上一轮主要业务模块。这次补齐了模块的实际前置条件、两版仍有差异的业务行为、纯上游运行验收，以及候选版和隔离试运行各自要留存的结果。实施以修订后的主计划和本检查表为准。[v0.9.1 主执行计划](20261202-01-sync-plan-0.8.3-to-0.9.1.md)

## 1. 上一轮的证据与本轮对应关系

| 上一轮主题 | 历史记录及结论 | 本轮落点与检查项 |
| --- | --- | --- |
| 纯上游运行基线 | Phase 0 实际启动了纯上游。遇到前端反代容器名解析失败、80 端口冲突。裸 `/health` 与有 Viewer JWT 的系统 API 分开验证 | **M0** 先起隔离的纯目标环境，记录容器、端口、卷和镜像，核对 app 版本/提交及 PostgreSQL 账本。目标仍使用固定容器名，宿主机若已有实例，要连同实际容器名一起隔离。[Phase 0 报告](../sync_0.8.3/20261016-07-phase0-execution-report.md) |
| 品牌、部署与导出资源 | Phase 1 已恢复品牌入口、脚本/端口及 `config/export` 只读挂载，跑过 type-check、build、脚本语法及 Compose 静态检查。实际 dev 启停当时未做 | **M7/M8/M6** 独立准备登录视觉、运行配置和导出静态资源。补实际启停与运行时导出检查，端口和包管理器按当前目标与旧侧最终提交核对。[Phase 1 报告](../sync_0.8.3/20261016-08-phase1-execution-report.md) |
| 组织树底座与权限主线 | 原先尝试先做 M2。登录和部分门禁完成后，bootstrap、组织缓存因缺组织树底座暂停。后续恢复类型、仓储、服务、范围解析和前端接线，验证类型、编译和构建。中间报告记录过 KB 类型/接口不匹配，后续报告记录窄测恢复 | **M1 → M2 组织底座 → M2 初始化/缓存 → M3/M4**。具体以 PostgreSQL 组织树、同空间可见性、真实请求和前端构建验证为前置。迁移编号以本轮快照重新确定。[初次 M2](../sync_0.8.3/20261016-09-phase2-execution-report.md) · [底座中间报告](../sync_0.8.3/20261016-10-phase3-substrate-execution-report.md) · [组织权限报告](../sync_0.8.3/20261016-11-phase2-m3-execution-report.md) |
| 登录、初始化、门禁和缓存 | 登录改用 `identifier`。组织树完成后回填根组织复用、字段级冲突、刷新后恢复、创建共享入口、登出时清理组织树和向导 | **M2/M4/M7**，保留旧版登录功能和界面，兼容目标 email 客户端；把无模型门禁放在共享 opener。超管登出后用子组织账号重登，检查树与初始化状态。[M2 回填报告](../sync_0.8.3/20261016-12-phase3-m2-execution-report.md) |
| 知识库文档 | 旧清单按 ZIP、原文定位、目录、移动、文档创建者分开验证，并优先复用上游已有的 ZIP 和定位能力 | **M3** 五类用例独立记结果，结合组织范围、文档归属、共享代理、实际上传下载、深层文件和分页定位。[M3–M4 清单](../sync_0.8.3/20261016-04-sync-M3-M4-checklist.md) |
| Agent、模型、MCP、沙箱 | 旧清单要求共享创建入口、Contributor 模型读取、工具为空语义、MCP OAuth 和工具目录、沙箱配置与会话绑定。后续候选版报告记录专项自动化通过 | **M4/M8** 补齐模型读取、工具配置、OAuth 回绑及沙箱配置至实机运行链。新版 Assistant、协作、自动化的权限使用另按目标路径验收。[M5–M7 清单](../sync_0.8.3/20261016-05-sync-M5-M7-checklist.md) |
| 解析与导出 | 旧清单分别处理导出、AnyDoc 和 MinerU/DocReader。候选报告记录 DocReader 和关键导出用例通过 | **M5/M6** 分开提交和验证。实际打开产物，检查内容主题文件名、图表/公式、Office/PDF/HTML 解析，回归下载、预览和聊天引用。[M5–M7 清单](../sync_0.8.3/20261016-05-sync-M5-M7-checklist.md) · [候选报告](../../../WeKnora-sync_v0.8.3_base/docs/sync-v0.8.3-rc1-report-20261017.md) |
| 候选版与试运行 | 候选报告当时仍有 Go 全量、前端样式检查、CLI 实服与浏览器验证缺口。之后 `955e17ce5` 的提交说明记录旧分支 Go 全量修复。试运行报告只记录快照、健康检查和回滚 dry-run | **M9** 先出当前候选版回归结果，再对同一候选版做已实际恢复过的 PG 备份闭环。浏览器各角色、CLI 实服及前端样式检查重新执行，记录结果与时间。旧试运行记录提供步骤参考。[候选报告](../../../WeKnora-sync_v0.8.3_base/docs/sync-v0.8.3-rc1-report-20261017.md) · [试运行报告](../../../WeKnora-sync_v0.8.3_base/docs/sync-v0.8.3-trial-report-20261017.md) |

旧版完整顺序和模块划分来源于 [原同步总计划](../sync_0.8.3/20261016-01-sync-plan-0.7.2-to-0.8.3.md)、[模块策略](../sync_0.8.3/20261016-02-sync-modules-0.8.3.md)、[M0–M2 清单](../sync_0.8.3/20261016-03-sync-M0-M2-checklist.md) 和 [修订后的历史总执行计划](../sync_0.8.3/20261016-06-sync-master-execution-plan.md)。10 月 24 日的记录讨论的是在旧分支上吸收当时落后的 106 个提交，作为风险排查背景。当前集成仍从目标快照开始。[10 月 24 日计划](../sync_0.8.3/20261024-01-upstream-main-lag-106-commits-sync-plan.md)

## 2. 已核实的本轮代码差异

- **用户名登录仍需移植。** 旧版 `resolveLoginUser` 先用户名后邮箱，目标 `AuthHandler.Login`、用户服务和 CLI 的请求仍使用 `email`。保留旧版用户名能力，同时对目标 email-only 客户端、前端、Go SDK、CLI 和 OpenAPI 做兼容验证。由目标保留登录后空间选择、邀请与 OIDC 契约。用测试账号验证两种标识及错误返回。[旧用户服务](../../../WeKnora-sync_v0.8.3_base/internal/application/service/user.go) · [目标用户服务](../../internal/application/service/user.go) · [目标 CLI 登录](../../cli/cmd/auth/login.go)
- **智能体 readiness 仍需统一入口。** 目标 `handleCreateAgent` 检查模型就绪状态，菜单事件直接调用 `openCreateModal`。旧版已经把检查放进共享 opener。回迁后从两条入口及外部调用验证无模型的提示和导航，有模型时验证 Contributor 编辑器正常加载。Contributor 读取模型、模型编辑权限和服务器侧创建授权分别验收。[旧 Agent 列表](../../../WeKnora-sync_v0.8.3_base/frontend/src/views/agent/AgentList.vue) · [目标 Agent 列表](../../frontend/src/views/agent/AgentList.vue)
- **组织和向导缓存要接回目标已有的退出清理。** 旧 `clearSessionResourceCaches` 清理 `orgTree` 和 `workspaceSetup`，目标已增加受保护文件清理。合并这两组行为，验证超管与子组织管理员在同一浏览器顺序登录、切工作空间、迟到请求，以及同一账号刷新继续向导。[旧 auth store](../../../WeKnora-sync_v0.8.3_base/frontend/src/stores/auth.ts) · [目标 auth store](../../frontend/src/stores/auth.ts)
- **旧迁移检查命令要适配镜像。** 旧报告使用 app 容器内的 `scripts/migrate.sh`。目标 `docker/Dockerfile.app` 最终阶段复制了整个 `/app/scripts` 目录。隔离验证从 PostgreSQL 客户端直接读取 `schema_migrations`，并与应用启动日志比对。系统 API 仍在 Viewer 守卫之后。[目标应用镜像](../../docker/Dockerfile.app) · [目标系统路由](../../internal/router/routes_auth_tenant.go)

## 3. 阶段检查表

所有项初始状态为待执行。每次记录阶段及时间、候选提交、镜像摘要、环境和测试角色、命令或用例、结果、失败归属和对应修复提交。阶段变更在集成分支按批回并，代码回归修复后重跑受影响的阶段。

| 检查点 | 最少留存的可复核证据 |
| --- | --- |
| **M0 上游实例** | 配置差异表（字段、来源和用途）、Compose 静态校验、服务日志和健康、裸健康与有/无 JWT 的系统 API 检查、运行版本/提交、PG 迁移版本与 dirty 位。记录实际端口、DNS 履历和依赖 |
| **M1 PostgreSQL** | 标准目标 schema、实际旧库结构及 119–122 撞号的处理记录；四种测试库路径的迁移结果、旧成员与资源归属对账、失败恢复及重跑 |
| **M2 组织树底座** | 组织树接口、权限范围服务窄测、handler/router/container 接线编译、前端类型检查与构建，附 PostgreSQL 同空间根/子节点与成员验证；通过后接初始化向导 |
| **M2 登录与初始化** | 用户名/邮箱及兼容客户端、OIDC/邀请、结构化冲突、根组织复用、刷新和重试、超管到子组织管理员及切空间的缓存对照 |
| **M3 知识库** | ZIP、原文定位、目录和在线 Markdown 选目录、跨库移动、上传者五类实际用例。含旧权限矩阵、受限 Key、共享读写和失败样本 |
| **M4 Agent/IM/MCP/Sandbox** | 所有 Agent 创建入口和 Contributor 模型读取、工具未设置与显式空配置、Agent 和 IM 的范围、OAuth attempt、接入方脱敏、沙箱配置检查到一次真实会话 |
| **M5/M6 解析和导出** | 同一组样本的解析、上传、引用、预览、原件及产物对照。覆盖 AnyDoc 是否链接、部署启用的外部解析器、内容主题文件名和离线导出 |
| **M7 品牌与体验** | 旧、新桌面和移动端登录截图，六语、样式规范、保留入口的交互、低权限账号界面；把视觉变更和认证逻辑各自的测试结果记录清楚 |
| **M8 构建和运维** | `bash -n`、Compose 校验、真实 dev 和生产等价环境启动/停止、应用与 UI 构建摘要、有无 AnyDoc 与冷/热构建日志、生产脚本参数及备份资产可用性 |
| **M9 候选版回归** | 同一候选 SHA 的 Go 全量与 `go vet`、前端全量/样式守卫、CLI contract/实服 E2E、浏览器测试角色和关键用户链路。失败或环境缺口明确归属，修复后补跑 |
| **M9 隔离试运行** | 用候选版和旧版镜像完成一次隔离环境实切与实恢。记录迁移、数据库/对象存储/索引对账、带 Viewer JWT 的健康检查、旧镜像恢复后的登录与取文件、升级和回退耗时。dry-run 可提前验证脚本参数 |

### 可直接采用的验收命令

在就绪的隔离环境执行。版本、测试角色、日志和失败归属随阶段保存。

```bash
# 配置及脚本的静态检查
make check-env
docker compose config --quiet
docker compose -f docker-compose.dev.yml config --quiet
bash -n scripts/dev.sh
bash -n scripts/quick-dev.sh
bash -n scripts/build_frontend_dist.sh
for script in my_docs/prod_scripts/*.sh; do bash -n "$script" || exit; done

# M2 组织树底座接线编译及前端组件完整性
go test ./internal/handler ./internal/router ./internal/container -run '^$'
(cd frontend && npm run type-check && npm run build)

# M9 CLI 结果分别登记。实服使用隔离环境已配置的测试凭据
(cd cli && go test ./acceptance/contract/...)
(cd cli && go test -tags=acceptance_e2e -v -timeout=8m ./acceptance/e2e/...)
```

PG 只读核对使用 `SELECT version, dirty FROM schema_migrations;`，在连接到隔离目标库的 PG 客户端执行。无鉴权 `/health`、带 Viewer JWT 的 `system/capabilities` 和 `system/info` 要在纯目标、候选版和回退后的旧实例各跑一遍。浏览器烟测覆盖登录与向导、多角色与换号、Agent 执行、MCP OAuth、沙箱、知识库原文及下载、导出和解析样本。详细角色见 [专项权限核查](20261202-03-org-permissions-and-login-review.md)。
