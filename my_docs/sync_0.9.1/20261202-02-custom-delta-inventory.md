# v0.8.3 定制差异核对清单

对应 [主执行计划](20261202-01-sync-plan-0.8.3-to-0.9.1.md) 和 [组织树、资源权限与登录页专项核查](20261202-03-org-permissions-and-login-review.md)。固定比较范围是共同基线 `3e22822c1`、旧定制 `77912c736` 和目标 `a40713369`。

## 1. 旧侧独有提交的处置

| 提交 | 最终定制与处置 | 归属 |
| --- | --- | --- |
| `955e17ce5` | 389 路径的基线固化。拆出组织与权限、知识库与文档、Agent/IM、解析、导出、错误体验和部署。对测试桩逐项核对契约 | M1–M8 |
| `3eb9ed6ed` | 历史方案和执行报告，已复制的 `my_docs` 可直接查阅，另外核对旧侧 `docs/` 的演练报告 | 历史资料 |
| `aebda2dae` | 侧栏区分拖拽与行菜单，撤下成员/组织添加入口，`AssignOrgDialog.vue` 最终删除 | M2、M7 |
| `98f577242` | 预览下载按钮与原件读取，工具箱调研随文档保留 | M3、历史资料 |
| `f34e7b54b` | 移除产品配置界面的官方文档外链，逐入口核对当前 UI | M7 |
| `fb6798882` | 空 Wiki 默认中文索引，生成失败时按语言回退 | M7 |
| `3b218940a` | 六语上传进度状态，对接新版任务状态 | M7 |
| `33aee4e1f` | 图片解析与对话分析文档 | 历史资料 |
| `870d618d7` | 默认服务集、端口、注册、沙箱与生产脚本，按目标部署配置适配 | M8 |
| `101f12772` | 汇合并行的部署与文档提交，按最终树核销 | M8、历史资料 |
| `f5831e908` | AnyDoc 分层构建、Go 缓存与 fast 发布 | M8 |
| `aa281c630` | 空间创建目录权限及前端能力收敛，保留目标平台 Key capability 边界 | M2 |
| `7d4f19c15` | 后端关闭 BrowserSkill 时停止心跳和预览轮询 | M7 |
| `d1ef5bf72` | Vite 代理默认 8080，与上游配置的 8081 联合校验。此路径在旧侧相对共同基线净差为零，因此在下方另记 | M8 |
| `0e2ba1620` | 租户模型和网络搜索同步脚本，重审直写和凭据映射 | M8 |
| `fa404f000` | 水厂 SCADA 方案文档 | 历史资料 |
| `fd14f0892` | 前一轮同步计划，作为历史背景 | 历史资料 |
| `d48a70312` | 汇合 SCADA 和同步计划文档 | 历史资料 |
| `77912c736` | `compose.sh logs` 默认最近 200 行，尊重显式选项 | M8 |

## 2. 使用方式

- `A` 为旧定制树相对共同基线新增，`M` 为修改。每个旧侧净差路径只列一次，按首个核对批次归档。公共文件仍需按变动块分配给相关阶段。
- 目标栏仅比较两个固定提交树。**同**表示模式与对象均相同，**有**表示目标同路径存在且内容或模式有差异，**缺**表示目标提交没有该路径。**★** 表示目标与旧侧都相对共同基线改了该路径。Git 树中的缺项可能已有改名或其他等价实现，按业务用例判定。
- `my_docs/` 的目标 Git 树标记为缺，工作树已有 45 份与旧提交一致的文件。运维文件按 M8 改造和验证。旧侧的 `frontend/src/views/admin/components/AssignOrgDialog.vue` 属于阶段间新增后删除的路径，在最终净差中消失。
- 执行时对每行登记“复用 / 补差 / 重建 / 归档”、实现提交或等价证据、测试结论。自动归类只用于分派审查，最终处置由代码及行为测试确定。
- SQLite 对应的 9 个路径用于保留盘点全貌，定制实现、升级演练和上线验收以 PostgreSQL 为准。
- 在净差之外，增加 **M8** 定向核对 `frontend/vite.config.ts`。用 `git show d1ef5bf72 -- frontend/vite.config.ts` 查看业务意图，并比对实际 Go 监听及 Compose 端口。

复算重叠路径的命令如下。

```bash
BASE=3e22822c1
OLD=77912c736
TARGET=a40713369
git diff --name-status "$BASE" "$OLD"
comm -12 <(git -c core.quotePath=false diff --name-only "$BASE" "$OLD" | LC_ALL=C sort) \
         <(git -c core.quotePath=false diff --name-only "$BASE" "$TARGET" | LC_ALL=C sort)
```

## 3. 定制净差路径

候选提交 `d79526844` 的逐路径状态按 Git 文件对象和已知接续关系核对。路径状态用于定位后续业务验证。功能与测试结果见[执行台账](20261202-05-sync-correction-log.md)。

- 与旧侧一致，132 条。
- 集成版已改，108 条。
- 沿用目标路径，按业务验收，88 条。
- 保留在基线文档目录，35 条。
- 候选分支无此路径，待核销或归档，26 条。
- 运行时未引用的发行包文件，19 条。
- 基线文档中的运维待适配，10 条。
- 由 PG 139–142 与转换脚本接续，8 条。
- 旧定制 SQLite 存量范围，8 条。

| 批次 | 路径数 | 目标有或同 | 双边净变化 |
| --- | ---: | ---: | ---: |
| M1 PostgreSQL 数据模型与迁移 | 9 | 1 | 0 |
| SQLite 历史差异 | 9 | 1 | 1 |
| M2 身份、空间和组织树 | 62 | 29 | 17 |
| M3 知识库、文档及文件 | 59 | 47 | 32 |
| M4 智能体、IM 与授权 | 58 | 51 | 30 |
| M5 解析、入库与连接器 | 20 | 17 | 9 |
| M6 对话导出 | 11 | 0 | 0 |
| M6 导出静态资源 | 85 | 0 | 0 |
| M7 前端体验、错误与本地化 | 51 | 43 | 31 |
| M8 构建、部署和运维 | 33 | 14 | 9 |
| 历史文档 | 37 | 0 | 0 |
| 合计 | 434 | 203 | 129 |

### M1 PostgreSQL 数据模型与迁移（9）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| M | 有 | `migrations/versioned/000094_memory_consistency.up.sql` | 沿用目标路径，按业务验收 |
| A | 缺 | `migrations/versioned/000119_mdev_im_channels_created_by.down.sql` | 由 PG 139–142 与转换脚本接续 |
| A | 缺 | `migrations/versioned/000119_mdev_im_channels_created_by.up.sql` | 由 PG 139–142 与转换脚本接续 |
| A | 缺 | `migrations/versioned/000120_mdev_knowledges_created_by.down.sql` | 由 PG 139–142 与转换脚本接续 |
| A | 缺 | `migrations/versioned/000120_mdev_knowledges_created_by.up.sql` | 由 PG 139–142 与转换脚本接续 |
| A | 缺 | `migrations/versioned/000121_tenant_bootstrap_operations.down.sql` | 由 PG 139–142 与转换脚本接续 |
| A | 缺 | `migrations/versioned/000121_tenant_bootstrap_operations.up.sql` | 由 PG 139–142 与转换脚本接续 |
| A | 缺 | `migrations/versioned/000122_mdev_custom_agents_visibility.down.sql` | 由 PG 139–142 与转换脚本接续 |
| A | 缺 | `migrations/versioned/000122_mdev_custom_agents_visibility.up.sql` | 由 PG 139–142 与转换脚本接续 |

</details>

### SQLite 历史差异（9，本轮不移植）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| M | 有 ★ | `internal/database/migration_sqlite_versioned_schema_test.go` | 集成版已改 |
| A | 缺 | `migrations/sqlite/000037_tenant_bootstrap_operations.down.sql` | 旧定制 SQLite 存量范围 |
| A | 缺 | `migrations/sqlite/000037_tenant_bootstrap_operations.up.sql` | 旧定制 SQLite 存量范围 |
| A | 缺 | `migrations/sqlite/000038_im_channels_created_by.down.sql` | 旧定制 SQLite 存量范围 |
| A | 缺 | `migrations/sqlite/000038_im_channels_created_by.up.sql` | 旧定制 SQLite 存量范围 |
| A | 缺 | `migrations/sqlite/000039_knowledges_created_by.down.sql` | 旧定制 SQLite 存量范围 |
| A | 缺 | `migrations/sqlite/000039_knowledges_created_by.up.sql` | 旧定制 SQLite 存量范围 |
| A | 缺 | `migrations/sqlite/000040_custom_agents_visibility.down.sql` | 旧定制 SQLite 存量范围 |
| A | 缺 | `migrations/sqlite/000040_custom_agents_visibility.up.sql` | 旧定制 SQLite 存量范围 |

</details>

### 身份、空间和组织树（62）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| M | 有 | `cli/cmd/auth/login.go` | 集成版已改 |
| M | 有 | `client/auth.go` | 集成版已改 |
| M | 有 | `frontend/src/api/auth/index.ts` | 集成版已改 |
| A | 缺 | `frontend/src/api/org-tree/index.ts` | 与旧侧一致 |
| M | 有 | `frontend/src/api/organization/index.ts` | 沿用目标路径，按业务验收 |
| M | 有 | `frontend/src/api/tenant/index.ts` | 与旧侧一致 |
| A | 缺 | `frontend/src/components/OrgTreeSelector.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/components/OrganizationSwitcher.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/components/WorkspaceSetupWizard.vue` | 与旧侧一致 |
| M | 有 | `frontend/src/config/settingsAccess.test.ts` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/config/settingsAccess.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/config/settingsRoute.test.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/stores/auth.ts` | 集成版已改 |
| A | 缺 | `frontend/src/stores/orgTree.ts` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/stores/organization.ts` | 集成版已改 |
| A | 缺 | `frontend/src/stores/workspaceSetup.ts` | 与旧侧一致 |
| A | 缺 | `frontend/src/utils/workspaceSetupRootOrg.test.ts` | 与旧侧一致 |
| A | 缺 | `frontend/src/utils/workspaceSetupRootOrg.ts` | 与旧侧一致 |
| A | 缺 | `frontend/src/views/admin/AdminLayout.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/views/admin/OrganManage.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/views/admin/components/CreateUserDialog.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/views/admin/components/EditUserDialog.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/views/admin/components/MemberTable.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/views/admin/components/OrgTreeEditor.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/views/admin/components/OrgTreeNodeItem.vue` | 与旧侧一致 |
| A | 缺 | `frontend/src/views/admin/components/ResetUserPasswordDialog.vue` | 与旧侧一致 |
| M | 有 | `frontend/src/views/auth/WorkspaceOnboarding.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/views/settings/TenantMembers.vue` | 集成版已改 |
| A | 缺 | `internal/application/repository/org_tree.go` | 集成版已改 |
| A | 缺 | `internal/application/repository/tenant_bootstrap.go` | 与旧侧一致 |
| M | 有 ★ | `internal/application/repository/user.go` | 集成版已改 |
| A | 缺 | `internal/application/service/org_tree.go` | 集成版已改 |
| A | 缺 | `internal/application/service/org_tree_duplicate_test.go` | 与旧侧一致 |
| A | 缺 | `internal/application/service/tenant_bootstrap.go` | 与旧侧一致 |
| A | 缺 | `internal/application/service/tenant_bootstrap_test.go` | 与旧侧一致 |
| M | 有 ★ | `internal/application/service/user.go` | 集成版已改 |
| A | 缺 | `internal/application/service/user_create_admin_test.go` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `internal/application/service/user_interface_test_helpers_test.go` | 候选分支无此路径，待核销或归档 |
| M | 有 | `internal/application/service/user_token_persistence_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/container/container.go` | 集成版已改 |
| M | 有 ★ | `internal/handler/auth.go` | 集成版已改 |
| A | 缺 | `internal/handler/auth_login_error_test.go` | 候选分支无此路径，待核销或归档 |
| M | 有 | `internal/handler/auth_register_by_invite.go` | 沿用目标路径，按业务验收 |
| A | 缺 | `internal/handler/org_tree.go` | 集成版已改 |
| A | 缺 | `internal/handler/org_tree_provisioning.go` | 集成版已改 |
| M | 有 | `internal/handler/rbac_lookups.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/tenant.go` | 集成版已改 |
| A | 缺 | `internal/handler/tenant_bootstrap.go` | 集成版已改 |
| A | 缺 | `internal/handler/tenant_role_authz.go` | 与旧侧一致 |
| M | 有 ★ | `internal/handler/tenant_secret_disclosure_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/tenant_self_service_policy_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/middleware/auth.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/router/rbac.go` | 集成版已改 |
| M | 有 ★ | `internal/router/router.go` | 集成版已改 |
| M | 有 ★ | `internal/router/routes_auth_tenant.go` | 集成版已改 |
| A | 缺 | `internal/types/interfaces/org_tree.go` | 与旧侧一致 |
| A | 缺 | `internal/types/interfaces/tenant_bootstrap.go` | 与旧侧一致 |
| M | 有 ★ | `internal/types/interfaces/user.go` | 集成版已改 |
| A | 缺 | `internal/types/org_tree.go` | 与旧侧一致 |
| M | 有 | `internal/types/organization.go` | 集成版已改 |
| A | 缺 | `internal/types/tenant_bootstrap.go` | 与旧侧一致 |
| M | 有 ★ | `internal/types/user.go` | 集成版已改 |

</details>

### 知识库、文档及文件（59）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| M | 有 ★ | `frontend/src/api/knowledge-base/index.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/components/ChatReferencesDrawer.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/components/doc-content.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/components/document-preview.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/components/manual-knowledge-editor.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/chat/components/docInfo.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/knowledge/KnowledgeBase.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/views/knowledge/KnowledgeBaseEditorModal.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/knowledge/components/DocumentBatchBar.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/knowledge/components/DocumentListView.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/knowledge/components/FAQEntryManager.vue` | 集成版已改 |
| M | 有 | `frontend/src/views/knowledge/components/FolderPickerMenu.vue` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/views/knowledge/components/KbFolderTree.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/views/knowledge/settings/GraphSettings.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/views/knowledge/settings/chunkingSamples.ts` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/agent/tools/query_knowledge_graph_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/application/access/knowledgebase.go` | 集成版已改 |
| A | 缺 | `internal/application/access/knowledgebase_visibility_test.go` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `internal/application/repository/knowledge.go` | 集成版已改 |
| M | 有 ★ | `internal/application/repository/knowledge_finalize_test.go` | 集成版已改 |
| M | 有 ★ | `internal/application/repository/knowledgebase.go` | 集成版已改 |
| M | 有 | `internal/application/repository/knowledgebase_sqlite_test.go` | 集成版已改 |
| A | 缺 | `internal/application/service/kb_creator_nickname.go` | 与旧侧一致 |
| A | 缺 | `internal/application/service/kb_visibility.go` | 集成版已改 |
| M | 有 ★ | `internal/application/service/knowledge.go` | 集成版已改 |
| M | 有 ★ | `internal/application/service/knowledge_create.go` | 集成版已改 |
| M | 有 | `internal/application/service/knowledge_create_folder_test.go` | 沿用目标路径，按业务验收 |
| A | 缺 | `internal/application/service/knowledge_creator.go` | 与旧侧一致 |
| A | 缺 | `internal/application/service/knowledge_creator_test.go` | 与旧侧一致 |
| M | 有 ★ | `internal/application/service/knowledge_process.go` | 集成版已改 |
| A | 缺 | `internal/application/service/knowledge_process_source_file_test.go` | 候选分支无此路径，待核销或归档 |
| M | 有 | `internal/application/service/knowledge_replace_test.go` | 集成版已改 |
| M | 有 ★ | `internal/application/service/knowledgebase.go` | 集成版已改 |
| M | 有 ★ | `internal/application/service/knowledgebase_image_config_test.go` | 沿用目标路径，按业务验收 |
| A | 缺 | `internal/application/service/knowledgebase_visibility_test_helpers_test.go` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `internal/application/service/knowledgebase_vlm_update_test.go` | 沿用目标路径，按业务验收 |
| A | 缺 | `internal/application/service/same_tenant_scope.go` | 与旧侧一致 |
| A | 缺 | `internal/application/service/same_tenant_scope_test.go` | 与旧侧一致 |
| M | 有 | `internal/handler/kb_access.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/kb_access_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/knowledge.go` | 集成版已改 |
| M | 有 | `internal/handler/knowledge_download.go` | 沿用目标路径，按业务验收 |
| A | 缺 | `internal/handler/knowledge_move_access.go` | 与旧侧一致 |
| M | 有 | `internal/handler/knowledge_move_gate_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/knowledge_transfer_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/knowledgebase.go` | 集成版已改 |
| A | 缺 | `internal/handler/knowledgebase_move_targets_test.go` | 与旧侧一致 |
| M | 有 | `internal/handler/knowledgebase_pr3_response_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/knowledgebase_vlm_update_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/middleware/kb_access.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/middleware/kb_access_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/router/files.go` | 集成版已改 |
| M | 有 ★ | `internal/router/routes_knowledge.go` | 集成版已改 |
| A | 缺 | `internal/types/interfaces/kb_visibility.go` | 与旧侧一致 |
| M | 有 ★ | `internal/types/interfaces/knowledge.go` | 集成版已改 |
| M | 有 ★ | `internal/types/interfaces/knowledgebase.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/types/knowledge.go` | 集成版已改 |
| M | 有 ★ | `internal/types/knowledge_folder.go` | 集成版已改 |
| M | 有 ★ | `internal/types/knowledgebase.go` | 集成版已改 |

</details>

### 智能体、IM 与授权（58）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| M | 有 ★ | `config/prompt_templates/agent_system_prompt.yaml` | 集成版已改 |
| M | 有 | `config/prompt_templates/fallback.yaml` | 与旧侧一致 |
| M | 有 | `config/prompt_templates/intent_prompts.yaml` | 与旧侧一致 |
| M | 有 | `config/prompt_templates/system_prompt.yaml` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/api/agent/index.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/api/model/index.ts` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/components/AgentSelector.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/components/ModelEditorDialog.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/components/SandboxConfigEditorDrawer.vue` | 沿用目标路径，按业务验收 |
| A | 缺 | `frontend/src/stores/editorResources.test.mjs` | 候选分支无此路径，待核销或归档 |
| M | 有 | `frontend/src/stores/editorResources.ts` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/views/agent/AgentEditorModal.vue` | 集成版已改 |
| A | 缺 | `frontend/src/views/agent/AgentList.test.mjs` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `frontend/src/views/agent/AgentList.vue` | 集成版已改 |
| M | 有 | `frontend/src/views/toolbox/Toolbox.vue` | 与旧侧一致 |
| M | 有 | `internal/application/repository/custom_agent.go` | 集成版已改 |
| M | 有 ★ | `internal/application/repository/model_usage_test.go` | 集成版已改 |
| A | 缺 | `internal/application/service/agent_kb_scope.go` | 与旧侧一致 |
| A | 缺 | `internal/application/service/agent_kb_scope_test.go` | 与旧侧一致 |
| A | 缺 | `internal/application/service/agent_visibility.go` | 集成版已改 |
| M | 有 ★ | `internal/application/service/custom_agent.go` | 集成版已改 |
| A | 缺 | `internal/application/service/custom_agent_builtin_visibility_test.go` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `internal/application/service/mcp_service_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/application/service/model_delete_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/application/service/question_origin_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/application/service/session.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/application/service/session_knowledge_qa.go` | 集成版已改 |
| M | 有 | `internal/application/service/session_qa_api_key_scope_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/application/service/session_qa_helpers.go` | 集成版已改 |
| M | 有 ★ | `internal/application/service/tenant_sandbox_config_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/application/service/tenant_skill_verify_python_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/custom_agent.go` | 集成版已改 |
| M | 有 | `internal/handler/custom_agent_avatar_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/custom_agent_tools_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/embed_channel.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/im.go` | 集成版已改 |
| M | 有 ★ | `internal/handler/mcp_endpoint.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/session/browserskill.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/session/sandbox_desktop_ws.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/session/sandbox_terminal_ws.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/system_model_catalog.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/im/cmd_info.go` | 集成版已改 |
| M | 有 | `internal/im/cmd_search.go` | 集成版已改 |
| M | 有 ★ | `internal/im/service.go` | 集成版已改 |
| M | 有 | `internal/im/service_lifecycle_test.go` | 与旧侧一致 |
| M | 有 | `internal/im/types.go` | 集成版已改 |
| M | 有 ★ | `internal/middleware/embed_auth.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/middleware/embed_auth_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/middleware/mcp_endpoint_auth.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/middleware/mcp_endpoint_auth_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/models/embedding/protocol_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/models/parity/parity_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/sandbox/url_guard_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/types/context_clone.go` | 集成版已改 |
| M | 有 ★ | `internal/types/context_helpers.go` | 集成版已改 |
| M | 有 ★ | `internal/types/custom_agent.go` | 集成版已改 |
| A | 缺 | `internal/types/interfaces/agent_visibility.go` | 与旧侧一致 |
| M | 有 | `internal/types/interfaces/custom_agent.go` | 沿用目标路径，按业务验收 |

</details>

### 解析、入库与连接器（20）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| M | 有 | `docreader/client/client_test.go` | 沿用目标路径，按业务验收 |
| A | 缺 | `docreader/docreader/__init__.py` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `docreader/parser/doc_parser.py` | 集成版已改 |
| M | 有 ★ | `docreader/parser/excel_convert.py` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `docreader/parser/markitdown_parser.py` | 集成版已改 |
| M | 有 ★ | `docreader/parser/pptx_media.py` | 集成版已改 |
| A | 缺 | `docreader/sitecustomize.py` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `docreader/tests/__init__.py` | 候选分支无此路径，待核销或归档 |
| M | 有 | `docreader/tests/test_ssrf_proxy.py` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/application/service/datasource_service_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/application/service/file/oss_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/application/service/vectorstore_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/datasource/connector/notion/client_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/datasource/connector/yuque/types_test.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/datasource/httpclient_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/datasource.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/datasource_test.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/infrastructure/docparser/html_table_normalizer.go` | 集成版已改 |
| M | 有 | `internal/infrastructure/docparser/html_table_normalizer_test.go` | 集成版已改 |
| M | 有 | `internal/infrastructure/docparser/markdown_image_scanner.go` | 与旧侧一致 |

</details>

### 对话导出（11）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| A | 缺 | `frontend/src/utils/exportUtils.ts` | 集成版已改 |
| A | 缺 | `frontend/src/views/chat/components/ExportDropdown.vue` | 集成版已改 |
| A | 缺 | `internal/handler/export.go` | 集成版已改 |
| A | 缺 | `internal/utils/export/assets.go` | 与旧侧一致 |
| A | 缺 | `internal/utils/export/docx_tables.go` | 与旧侧一致 |
| A | 缺 | `internal/utils/export/export.go` | 集成版已改 |
| A | 缺 | `internal/utils/export/image_assets.go` | 集成版已改 |
| A | 缺 | `internal/utils/export/markdown.go` | 与旧侧一致 |
| A | 缺 | `internal/utils/export/markdown_test.go` | 集成版已改 |
| A | 缺 | `internal/utils/export/policy.go` | 与旧侧一致 |
| A | 缺 | `internal/utils/export/xlsx.go` | 与旧侧一致 |

</details>

### M6 导出静态资源（85）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| A | 缺 | `config/export/katex/README.md` | 与旧侧一致 |
| A | 缺 | `config/export/katex/contrib/auto-render.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/auto-render.min.js` | 与旧侧一致 |
| A | 缺 | `config/export/katex/contrib/auto-render.mjs` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/copy-tex.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/copy-tex.min.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/copy-tex.mjs` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/mathtex-script-type.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/mathtex-script-type.min.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/mathtex-script-type.mjs` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/mhchem.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/mhchem.min.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/mhchem.mjs` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/render-a11y-string.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/render-a11y-string.min.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/contrib/render-a11y-string.mjs` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/fonts/KaTeX_AMS-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_AMS-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_AMS-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Caligraphic-Bold.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Caligraphic-Bold.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Caligraphic-Bold.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Caligraphic-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Caligraphic-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Caligraphic-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Fraktur-Bold.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Fraktur-Bold.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Fraktur-Bold.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Fraktur-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Fraktur-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Fraktur-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Bold.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Bold.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Bold.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-BoldItalic.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-BoldItalic.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-BoldItalic.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Italic.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Italic.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Italic.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Main-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Math-BoldItalic.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Math-BoldItalic.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Math-BoldItalic.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Math-Italic.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Math-Italic.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Math-Italic.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Bold.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Bold.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Bold.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Italic.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Italic.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Italic.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_SansSerif-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Script-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Script-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Script-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size1-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size1-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size1-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size2-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size2-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size2-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size3-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size3-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size3-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size4-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size4-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Size4-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Typewriter-Regular.ttf` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Typewriter-Regular.woff` | 与旧侧一致 |
| A | 缺 | `config/export/katex/fonts/KaTeX_Typewriter-Regular.woff2` | 与旧侧一致 |
| A | 缺 | `config/export/katex/katex-swap.css` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/katex-swap.min.css` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/katex.css` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/katex.js` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/katex/katex.min.css` | 与旧侧一致 |
| A | 缺 | `config/export/katex/katex.min.js` | 与旧侧一致 |
| A | 缺 | `config/export/katex/katex.mjs` | 运行时未引用的发行包文件 |
| A | 缺 | `config/export/pdf.css` | 与旧侧一致 |
| A | 缺 | `config/export/reference.docx` | 与旧侧一致 |

</details>

### 前端体验、错误与本地化（51）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| M | 有 ★ | `frontend/index.html` | 集成版已改 |
| M | 有 ★ | `frontend/src/App.vue` | 集成版已改 |
| A | 缺 | `frontend/src/api/errorFallbackGuard.test.ts` | 候选分支无此路径，待核销或归档 |
| M | 有 | `frontend/src/assets/dropdown-menu.less` | 与旧侧一致 |
| M | 有 | `frontend/src/assets/img/screenshot-1.svg` | 与旧侧一致 |
| M | 有 | `frontend/src/assets/img/weknora.png` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/components/Input-field.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/components/SessionSidebarRow.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/components/UserMenu.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/components/menu.vue` | 沿用目标路径，按业务验收 |
| M | 有 | `frontend/src/config/integrations.ts` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/i18n/locales/en-US.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/i18n/locales/ja-JP.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/i18n/locales/ko-KR.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/i18n/locales/ru-RU.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/i18n/locales/zh-CN.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/i18n/locales/zh-TW.ts` | 集成版已改 |
| M | 有 ★ | `frontend/src/router/index.ts` | 集成版已改 |
| M | 有 | `frontend/src/stores/browserConnection.ts` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/stores/menu.ts` | 沿用目标路径，按业务验收 |
| A | 缺 | `frontend/src/utils/errorMessage.test.ts` | 与旧侧一致 |
| A | 缺 | `frontend/src/utils/errorMessage.ts` | 与旧侧一致 |
| M | 有 | `frontend/src/utils/request.ts` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/views/auth/Login.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/chat/components/AgentStreamDisplay.vue` | 集成版已改 |
| M | 有 | `frontend/src/views/chat/components/BrowserTaskPreview.vue` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/views/chat/components/botmsg.vue` | 集成版已改 |
| M | 有 | `frontend/src/views/integrations/ApiIntegrationSettings.vue` | 与旧侧一致 |
| M | 有 | `frontend/src/views/integrations/IntegrationSettingsSection.vue` | 与旧侧一致 |
| M | 有 ★ | `frontend/src/views/platform/index.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/views/settings/BrowserConnectionSettings.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/settings/ModelSettings.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/settings/SandboxSettings.vue` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/src/views/settings/Settings.vue` | 集成版已改 |
| M | 有 ★ | `frontend/src/views/settings/SystemInfo.vue` | 集成版已改 |
| M | 有 ★ | `internal/application/service/wiki_ingest.go` | 集成版已改 |
| M | 有 ★ | `internal/application/service/wiki_page.go` | 集成版已改 |
| M | 有 ★ | `internal/errors/errors.go` | 集成版已改 |
| A | 缺 | `internal/errors/source_hygiene_test.go` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `internal/handler/http_error_helpers.go` | 与旧侧一致 |
| A | 缺 | `internal/handler/session/http_error_helpers.go` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `internal/handler/session/stream.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/system.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/wechat_qrcode.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/weknoracloud.go` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `internal/handler/wiki_page.go` | 沿用目标路径，按业务验收 |
| M | 有 | `internal/handler/wiki_page_titles_test.go` | 沿用目标路径，按业务验收 |
| A | 缺 | `internal/middleware/app_error_helpers.go` | 候选分支无此路径，待核销或归档 |
| M | 有 | `internal/middleware/ws_auth.go` | 沿用目标路径，按业务验收 |
| A | 缺 | `internal/router/http_error_helpers.go` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `internal/utils/security_test.go` | 沿用目标路径，按业务验收 |

</details>

### 构建、部署和运维（33）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| M | 有 | `.dockerignore` | 与旧侧一致 |
| M | 有 ★ | `Makefile` | 沿用目标路径，按业务验收 |
| A | 缺 | `artifacts/bsk-gw/Caddyfile` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `artifacts/bsk-gw/certs/ca.cer` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `artifacts/bsk-gw/certs/ca.srl` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `artifacts/bsk-gw/certs/cert.cer` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `artifacts/bsk-gw/certs/generate-local-ca.sh` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `artifacts/bsk-gw/certs/server.csr` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `cli/go.sum` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `config/config.yaml` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `docker-compose.dev.yml` | 集成版已改 |
| M | 有 ★ | `docker-compose.yml` | 集成版已改 |
| M | 有 ★ | `docker/Dockerfile.app` | 集成版已改 |
| M | 有 | `frontend/nginx.conf` | 沿用目标路径，按业务验收 |
| M | 有 ★ | `frontend/package.json` | 沿用目标路径，按业务验收 |
| A | 缺 | `frontend/pnpm-lock.yaml` | 候选分支无此路径，待核销或归档 |
| M | 有 ★ | `go.mod` | 集成版已改 |
| M | 有 ★ | `go.sum` | 集成版已改 |
| A | 缺 | `my_docs/prod_scripts/20260929-生产运维脚本审查报告.md` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/README.md` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/compose.sh` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/create_admin.sh` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/logs.sh` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/rebuild.sh` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/start.sh` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/status.sh` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/stop.sh` | 基线文档中的运维待适配 |
| A | 缺 | `my_docs/prod_scripts/sync_tenant_models.sh` | 基线文档中的运维待适配 |
| M | 有 | `scripts/build_frontend_dist.sh` | 沿用目标路径，按业务验收 |
| M | 有 | `scripts/dev.sh` | 与旧侧一致 |
| A | 缺 | `scripts/phase7_backup_snapshot.sh` | 与旧侧一致 |
| A | 缺 | `scripts/phase7_restore_snapshot.sh` | 与旧侧一致 |
| M | 有 | `scripts/quick-dev.sh` | 与旧侧一致 |

</details>

### 历史文档（37）

<details>
<summary>展开路径</summary>

| 旧侧 | 目标 | 路径 | 候选提交路径状态 |
| --- | --- | --- | --- |
| A | 缺 | `docs/sync-v0.8.3-rc1-report-20261017.md` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `docs/sync-v0.8.3-trial-report-20261017.md` | 候选分支无此路径，待核销或归档 |
| A | 缺 | `my_docs/20260819-02-mdev分支权限主线同步方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260819-03-mdev分支详细同步执行计划.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260819-04-mdev剩余未同步内容审查.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260820-05-mdev权限实现与dev对齐审查报告.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260820-06-mdev权限实现复验与平台权限模型审查报告.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260820-07-SystemAdmin与SuperAdmin合并性复核结论.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260820-08-SystemAdmin合并方案与开发计划.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260922-09-子组织管理员空间角色错配修正方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260923-01-知识库文件批量下载后端ZIP设计方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260924-01-聊天参考来源文档定位失效审查与修正方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260924-02-知识库目录文件夹增删改与跨目录移动能力分析.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260929-01-开发模式运行方式与项目结构梳理.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20260929-02-生产模式编译启动与运维命令方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261009-01-空间初始化与组织创建稳定性优化方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261009-02-知识库创建成功后加载失败根因分析与修复方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261012-01-错误信息硬编码排查与中文化国际化方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261012-02-知识库移动目标列表组织权限范围审查与修复方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261019-01-SearXNG部署说明.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261019-02-沙箱功能启用与后端选型.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261021-01-工具箱推荐技能检索与安装建议.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261023-01-WeKnora图片解析与对话使用链路分析.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/20261110-01-水厂SCADA实时数据接入与Agent分析方案.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-01-sync-plan-0.7.2-to-0.8.3.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-02-sync-modules-0.8.3.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-03-sync-M0-M2-checklist.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-04-sync-M3-M4-checklist.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-05-sync-M5-M7-checklist.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-06-sync-master-execution-plan.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-07-phase0-execution-report.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-08-phase1-execution-report.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-09-phase2-execution-report.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-10-phase3-substrate-execution-report.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-11-phase2-m3-execution-report.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261016-12-phase3-m2-execution-report.md` | 保留在基线文档目录 |
| A | 缺 | `my_docs/sync_0.8.3/20261024-01-upstream-main-lag-106-commits-sync-plan.md` | 保留在基线文档目录 |

</details>
