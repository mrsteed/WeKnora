# 组织树、知识库、智能体权限与登录页专项核查

日期：2026-12-02。静态核查基线为旧定制 `77912c736` 和目标 `a40713369`。本文给出 M1–M4 和 M7 的实现及验收依据，现网 PostgreSQL 结构与运行行为待按用例验证。[主执行计划](20261202-01-sync-plan-0.8.3-to-0.9.1.md)

## 1. 数据模型和授权关系

| 维度 | v0.8.3 定制行为 | v0.9.1 目标入口与处理 |
| --- | --- | --- |
| 工作空间 RBAC | `tenant_members` 表达 Owner、Admin、Contributor、Viewer。组织树人员角色部分联动空间角色 | 使用目标的 `TenantRoleFromContext`、路由守卫和 creator role floor。子组织身份在当前工作空间核定 |
| 组织树与用户成员 | `Organization.OrgTenantID` 映射 `organizations.tenant_id`，以 `parent_id/path/level/sort_order` 组织树。用户成员以 `organization_members` 的用户、组织、空间和角色为准 | 恢复同空间的组织树和用户成员查询。DDL 补齐、成员数据来源和约束按 M1 落地。组织的树归属列与上游的 `owner_tenant_id` 分开校验 |
| 跨空间组织共享 | 旧代码同时保有上游的 `organization_tenant_members`、`kb_shares`、`agent_shares` | 目标继续按当前空间、组织共享记录和权限等级解析。上游 PG `000045` 把原 `organization_members` 改名为 `organization_members_pre_plan3`，它和当前 `organization_tenant_members` 都不直接作为同空间用户授权来源 |
| 资源归属与可见性 | KB 使用 `creator_id`，Agent 使用 `created_by`，两者用 `visibility/organization_id` 挂树。文档用 `knowledges.created_by` 标识上传者 | 目标已有 KB 和 Agent 的创建者，目标的两个资源模型均缺同空间可见性字段。新增字段时保持创建者含义，旧数据按真实归属迁移 |
| 平台身份 | 同空间的旧短路通过 `IsPlatformPrivilegedUser`，创建空间另用含 `CanAccessAllTenants` 的 `HasCrossTenantAccessCapability` | 对照目标 `IsCrossTenantSuperuser`、功能开关及 API Key capability。旧 `IsSuperAdmin`、`IsSystemAdmin`、`CanAccessAllTenants` 各自按已批准语义映射，存量有效身份逐账号核对 |

旧库核查应把空间、树节点、父节点、用户成员、资源归属和软删除记录串在一套对账数据里。先核验表和字段来自旧定制分支还是历史手工 DDL，再核对父子同空间、路径可重建、成员归属同空间、组织资源引用可解析，以及旧 `users.phone/is_super_admin` 的列和数据。迁移时只导入已验证的授权记录，并将异常行送入人工复核。

- [旧组织与用户成员类型](../../../WeKnora-sync_v0.8.3_base/internal/types/organization.go)
- [旧平台身份判定](../../../WeKnora-sync_v0.8.3_base/internal/types/context_helpers.go)
- [目标上游组织迁移](../../migrations/versioned/000045_org_tenant_members.up.sql)
- [目标授权边界说明](../../internal/application/access/README.md)

## 2. M2 组织树、人员权限与空间初始化

| 核查项 | 旧代码实际入口与行为 | 移植和验收 |
| --- | --- | --- |
| 树形数据与路由 | `RegisterOrgTreeRoutes` 注册 `/api/v1/org-tree` 的读、创建、编辑、删除、移动、成员和人员操作。另有 `GET /api/v1/my-organizations` 和系统管理路由 | 保持旧前端使用的路径与响应字段；在目标 router / container 装配仓储、服务与 handler，接入独立的人员管理授权。目标 `/organizations` 的跨空间共享路由继续使用自身规则 |
| 树的读权限 | `GetTreeForUser` 生成用户可见树。父级节点可能作为导航祖先出现在树中；`GetUserOrganizations` 及仓储查询负责用户当前空间的成员和根组织投影 | 树投影和持久成员分别核对。使用组织节点 ID 的详情、成员和写入再次按当前空间解析；祖先导航节点本身不赋予成员或资源权限 |
| 根节点与子节点 | `canBootstrapRootOrg` 允许平台特权操作者建根，空树时空间 Admin/Owner 可初始化首个根。子节点创建检查父节点管理权。旧移动路径对移动到顶级单独判断 `user.IsSuperAdmin` | 为首根、后续根、子节点与移动到根分别测试。按经核对的历史权限映射接入目标身份，移动须对源与目标父节点均授权 |
| 分支管理员与协作者 | `isOrgAdminOf` 认直接组织 Admin 和祖先组织 Admin，也识别平台和空间 Admin/Owner。 `isOrgReaderOf` 另外认目标节点的直接 Editor，供成员读；资源读写另走资源规则 | 分支管理员能管理本节点及后代，兄弟分支保持隔离。协作者的组织资料读与成员写分开。测试父级继承、同级拒绝、成员撤销、跨空间同名节点和无用户主体 |
| 人员与角色联动 | `CreateUserInOrg`、`UpdateUserInOrg`、`SetOrgAdmin` 调用角色映射。旧默认组织 Viewer → 空间 Viewer，Admin/Editor/Contributor → 空间 Contributor；空间现有 Admin/Owner 在隐式同步时保持原角色 | 保留子组织管理员可操作自己分支的逻辑，核对创建、编辑、升降级及显式 `tenant_role` 授权。额外测试用户在多个分支持有不同角色时的联动，降级按业务角色一致性验收 |
| 树移动、删除与重名 | `MoveNode` 校验同空间目标和循环，并用 `MoveNodeInTx` 更新本节点、后代路径和层级；删除只允许叶子。创建用同空间名称比较，`UpdateNode` 无同等重名检查 | 复用事务约束，补并发路径一致性和改名重名测试。删除有资源绑定的叶子时明确归属处置，避免将原 `org` 资源错误改成 `global`。用父、子、孙三层对账改动结果 |
| 工作空间引导 | `POST /tenants/:id/bootstrap` 走 Owner，按幂等键记录根组织、成员、邀请和重试进度；创建权由 `auth.go` / `tenant.go` 给出 | 用新版工作空间和邀请流接回 `WorkspaceSetupWizard.vue`，验收新建和复用根、重复/冲突请求、部分完成后重试。权限测试包含跨空间目录特权、普通空间管理员和平台 Key capability |

旧 UI 的 `OrganManage.vue`、`OrgTreeEditor.vue`、`MemberTable.vue`、`stores/orgTree.ts` 和 `api/org-tree` 配合使用。目标接入管理入口与组织切换，保留旧最终版本下线的添加/分配按钮。前端显示角色及操作权限来源于服务端的当前空间数据。切换空间后更新树、成员列表和资源编辑器的组织候选，检查晚到响应。

- [旧组织树路由](../../../WeKnora-sync_v0.8.3_base/internal/router/router.go)
- [旧组织树 handler](../../../WeKnora-sync_v0.8.3_base/internal/handler/org_tree.go)
- [旧组织树服务](../../../WeKnora-sync_v0.8.3_base/internal/application/service/org_tree.go)
- [旧组织树仓储](../../../WeKnora-sync_v0.8.3_base/internal/application/repository/org_tree.go)
- [目标跨空间组织和智能体路由](../../internal/router/routes_agent.go)

## 3. M3 知识库、文档与文件权限

### 同空间资源规则

旧 `sameTenantResourceAuthorizer.resolveScope` 用当前空间的直接组织成员作为起点。读范围为直接组织及各自后代。资源管理范围为直接任 Admin 的组织及其后代。旧 `GetUserOrganizations` 还将空间 Admin/Owner 投影为根组织 Admin；`resolveScope` 据 Owner 或根节点上的管理员标记给予资源管理的全空间短路。回迁时显式区分真实根组织成员、空间角色投影及平台特权。组织 Editor 能读组织成员界面的权限，和资源管理权限单独判定。

| 可见性 | 旧资源判定 | 目标回迁验证 |
| --- | --- | --- |
| `global` | 同空间可读。创建者及资源管理特权路径可管理 | 旧空值读取兼容原全空间可见，新建省略字段默认 `private`。验证同空间读和跨空间默认拒绝 |
| `org` | 创建者或读集合中的关联组织可读。创建者、该分支的组织管理员或资源管理特权路径可管理 | 同空间目标组织校验，输入编辑与列表、详情、检索使用一致规则。普通成员读自己分支及后代，管理分支之外拒绝 |
| `private` | 普通用户仅创建者可读。旧管理判定还存在平台、Owner、根管理员短路 | 读和管理分别验收。旧管理短路不能被直接当作读取许可或资源 URL 授权。已有空创建者保持未认领 |

旧 `canReadResource` 先判断创建者，知识库和 Agent 的旧列表 SQL 则只将创建者特例写在 `private` 条件，导致创建者离开 `org` 归属分支后可能详情可读、列表不可见。目标统一同一套谓词，使列表、详情与检索按确认后的创建者规则一致。区别旧读兼容和新建默认，回填前核对旧空值和当前可见性，避免把旧库或旧 Agent 批量变成另一类资源。

- [旧同空间资源授权](../../../WeKnora-sync_v0.8.3_base/internal/application/service/same_tenant_scope.go)
- [旧知识库列表仓储](../../../WeKnora-sync_v0.8.3_base/internal/application/repository/knowledgebase.go)
- [旧智能体列表仓储](../../../WeKnora-sync_v0.8.3_base/internal/application/repository/custom_agent.go)

### 接入顺序和主要差异

1. **统一同空间判定。** 旧 route middleware 与 body-based handler 都接 `ApplySameTenantVisibility`。v0.9.1 的 `ResolveKB` 对同空间先给 Admin 基础解析，`KBPermissions.Check` 也有同空间读快捷路径。把组织权限接在共同授权入口及服务读取入口，并让同空间列表和搜索查询复用其过滤条件。为 URL/请求体、跨空间组织共享及 Agent 只读 grant 各跑测试。保留目标的原始 caller、执行空间、KB ID 与操作 permission 绑定。
2. **同时检查 CRUD 的写入侧。** 旧 KB 的 `validateKnowledgeBaseOrganization` 验证组织存在于当前空间。检查 KB 的创建、全量更新与部分更新接入字段归属校验。前端 KB editor 已有 `private/org/global`、默认组织与全空间选项显示条件。服务端检查资源现有管理权与目标组织变更范围，按旧有效角色验收。另从 `CheckOwnershipOrRole` / `OwnedKBOrAdmin` 核对路由门槛。需要允许具有 Contributor 的分支管理者管理本分支时，把分支许可接入具体运算，保留 API Key 能力和其它操作的原门槛。
3. **文档写权限要落实到每个动作。** 旧 `canMutateKnowledge` 先看文档创建者，再看父 KB 管理权；核查调用点表明该 helper 用在移动链路，旧其它写路由还有 `OwnedKnowledgeKBOrAdmin` 和 KB 写 grant 等门槛。对上传、替换、更新、删除、重解析、标签、批量、跨库移动逐个列出库管理者和上传者两种身份的预期。只允许上传者操作自己已获准操作的文档，保留父 KB 可见性、角色、批量同库/目标校验和原文件下载权限。对移动预检及实际动作同时验证来源与目标管理、Embedding 模型与类型相同、受限 Key 求交。
4. **封住并行入口的授权差异。** 对列表、详情、批量详情和搜索使用上游 `KBPermissions`、`AuthorizeKBAccess` 等入口，加入同空间可见性。检索结果、片段、FAQ/Wiki、引用与图片代理逐一回归。目标 `RequireKBWrite` 消费明确的 Editor 操作 grant，`ResolveKBFile` / `ResolveMessageFile` 核对绑定、消息所有者及共享是否仍有效。上传者权限以明确动作的授权传递，避免得到可管理整个库的长期 grant。后台任务沿用目标对指定 KB 的受限执行授权。

- [旧 KB 详情与 body 授权](../../../WeKnora-sync_v0.8.3_base/internal/handler/kb_access.go)
- [旧文档动作及移动处理](../../../WeKnora-sync_v0.8.3_base/internal/handler/knowledge.go)
- [旧移动目标授权](../../../WeKnora-sync_v0.8.3_base/internal/handler/knowledge_move_access.go)
- [目标 KB 解析](../../internal/application/access/knowledgebase.go)
- [目标服务读取授权](../../internal/application/access/context.go)
- [目标 KB 写授权](../../internal/application/access/kb_write.go)
- [目标知识库和文档路由](../../internal/router/routes_knowledge.go)

## 4. M4 智能体可见性与运行时知识范围

**先判能否使用智能体，再判本次使用能读哪些知识。** 旧 `agent_visibility.go` 处理 Agent 列表、详情、更新和删除有关的 `CanAccessAgent/CanManageAgent` 判断。内置 Agent 按空间可读，列表会合成并本地化内置覆盖记录。旧 `AgentKBScopeResolver` 处理 `none/all/selected`，并在对话、明确 KB/文档/标签目标、建议问题、IM `/search` 和 `/info` 等调用中解析知识范围。可使用某个 Agent 并不会自动获得它所配置的全部知识库。

| 入口 | 当前代码证据 | 目标接入与验证 |
| --- | --- | --- |
| Agent 新建、编辑与读管理 | 旧 `normalizeCustomAgentVisibility` 校验范围枚举和组织 ID 是否为空，旧 Agent 服务层这段没有 KB handler 那样的组织归属查询。目标 `routes_agent.go` 已有 list/detail、PUT/PATCH/DELETE、copy 与共享路由，写入口主要用 `OwnedAgentOrAdmin` | 复用 M3 的租户和组织验证，给 create/PUT/PATCH/copy 设置字段默认、组织归属和管理权。列表、详情、复制、共享、建议问题、可选 Agent 列表各跑负例。内置 Agent 的显示、使用、覆盖设置和共享分别沿目标自身入口验证 |
| 指定 Agent 启动和恢复 | 目标 `session/qa.go:resolveAgent` 同空间走 `GetAgentByID`，异空间走共享服务；`session/resume.go` 会重新解析 Agent | 让标识解析消费明确的 Agent 读取决策，后端鉴权同时覆盖直接聊天请求、恢复和会话派生。权限撤销再跑时确认无权限的 Agent 无法执行，且无默认 Agent 接替执行该请求 |
| `all/selected/none` 范围 | 旧 `all` 合并调用者可见本地库和合法共享库，`selected` 按明示配置筛选，空模式落到 `selected`；`RestrictKnowledgeTargets` 会校验指定 KB、知识 ID 和标签对应的 KB。旧无真实用户的同空间分支可直接放行 | 同空间 Agent 按调用者可见知识、配置 selection、请求目标、工具能力及 Key 白名单共同收窄。保留上游文档级和标签级约束，空结果不退化为全量。后台或服务身份单独通过经验证的授权，不能借用 Agent 所有者或当前执行空间的资格 |
| 跨空间共享 Agent | 旧解析器有按共享 Agent 配置走的单独分支。目标用 `SharedAgentKBScope`、`WithSharedAgent`、`agent_share_scope.go` 判定源空间和允许范围 | 沿用目标源空间绑定及现时分享关系，并查明哪些本地组织资源有明确的共享资格。分别验证源空间绑定、只读、已撤销的 share、授权的指定 KB 和第三空间 KB，以及 API Key 限制。范围变更不能扩大现有 share 的允许读集合 |
| IM、Assistant、协作和自动化 | 旧 IM 渠道记录创建者，命令及会话共用 Agent KB 范围。目标 IM 也有单独 `GetAgentByID` 调用，目标还新增助手、协作、自动化与持久审批恢复 | IM 先核对渠道创建者、调用人及服务主体的映射，运行时按对应主体和当前许可过滤。Assistant 写操作、协作子任务、自动化、重试和审批继续执行均核对父调用授权与当前授权。关注会话恢复后的引用和附件权限 |

- [旧 Agent 可见性服务](../../../WeKnora-sync_v0.8.3_base/internal/application/service/agent_visibility.go)
- [旧 Agent 知识范围解析](../../../WeKnora-sync_v0.8.3_base/internal/application/service/agent_kb_scope.go)
- [目标 Agent 管理路由](../../internal/router/routes_agent.go)
- [目标会话 Agent 解析](../../internal/handler/session/qa.go)
- [目标会话恢复](../../internal/handler/session/resume.go)
- [目标共享 Agent 范围检查](../../internal/application/service/agent_share_scope.go)

## 5. PostgreSQL 权限验收用例

使用两个工作空间。空间 A 配置根、两个子分支及一个孙节点，空间 B 配置独立根和跨空间共享。准备平台管理员、空间 A Owner/Admin、显式根 Admin、子组织 Admin、协作者、只读成员、他分支成员、资源创建者、文档上传者及不同作用域的 API Key。每个用例对照实际 HTTP 结果、列表项、检索或工具结果和数据库归属。旧代码存在差异的用例先记录旧表现，再按本专项的目标规则验收。

| 用例 | 通过条件 |
| --- | --- |
| 同空间读和管理 | 普通成员能读 `global`、本分支及后代 `org`。私有及旁支资源的列表、详情、搜索结论一致。Contributor 子组织 Admin 只管理获准的分支，普通空间 Admin/Owner 和根 Admin 按确认后的投影规则验收 |
| 人员和节点变化 | 从子分支调到兄弟分支、删成员、改成员角色和移动子树后，新请求依据新范围。多分支成员保持其他合法资格。软删除、错误父节点、循环和跨空间变更被拒绝 |
| 创建者和写入动作 | 旧列表与详情的创建者判定统一。Viewer 低于目标写入门槛时保持拒绝；同角色分别验证本分支 KB 管理者、文档上传者与其他操作者。批量和移动中的任一越权目标应按接口契约拒绝 |
| Agent 资源与运行 | 对 `private/org/global` 同时跑列表、详情、复制、直接对话、建议问题和恢复；对 `none/all/selected` 分别测 KB、知识 ID、标签和工具请求。成员撤销后的恢复和重试要按当时授权校验 |
| 跨空间与机器身份 | 共享 Viewer、共享 Editor、共享 Agent、未分享空间、受限 Key、IM 和授权后台任务均单独验证。撤权后共享 KB 的图片和文档以及消息引用按目标实时授权处理 |
| 存量转移 | 旧组织成员、创建者、文档上传者、可见性和内置 Agent 覆盖记录逐项抽样对账，确认软删除和无主资源没有产生新授权 |

旧侧优先复用 `TestSameTenantResourceAuthorizer_CreatorCanReadOwnOrgScopedResource`、`TestAgentKBScopeResolverResolveKnowledgeBasesAllModeUsesAccessibleAndShared`、`TestListMoveTargets_FiltersToManageableVisibleKBs`、组织重名与 bootstrap 幂等测试。目标侧扩展 `TestResolveKBPermissionMatrix`、`TestKBPermissionsOwnerShortcutOnlyGrantsRead`、`TestKBFilesRequireExactGrantAndBinding`、`TestMessageSharedKBFilesRequireLiveBinding` 及现有 API Key 作用域用例。角色联动、树事务、权限撤销和 Agent 运行路径用 PostgreSQL 端到端用例补齐。

## 6. M7 登录页与前端定制保留

| 范围 | 核查结果与移植动作 |
| --- | --- |
| 登录页整体 | 旧 `Login.vue` 的改动包含模板和多段 scoped Less。保留左侧的 IntraMind–智枢展示、品牌图形、浅色渐变、光斑和线网背景、特性标签，以及右侧登录、注册/邀请卡片的版式。核对旧生效的后置样式和各断点，确保整体样式随模板移植 |
| 顶部和静态资产 | 旧版显示文字标识 IntraMind · 智枢，右上 GitHub 与语言入口在模板中隐藏。沿用这一界面状态；保留应用其他位置的语言能力。核对 `frontend/index.html` 的 IntraMind title、description 及 `assets/img/weknora.png`、`screenshot-1.svg` 的实际使用点。页签和品牌样式作为整体验收 |
| 登录流程 | 以上游 `Login.vue` 的 script 和当前类型/API 接口为起点。把旧布局绑定到目标注册策略 `canRegister`、未登录邀请/已登录兑换、邀请过期、OIDC 回跳（使用 `getApiBaseUrl()`）、子路径以及错误和 loading 状态。按主计划 M2 恢复用户名或邮箱登录，继续接受既有 email-only 客户端请求。测试两种登录标识，以及 OIDC、注册关闭、允许邀请注册、普通注册可用各部署行为 |
| 其它定制界面 | 保留空间和组织切换、管理页、资源编辑器的组织范围、低权限用户显示与左侧菜单。对会话行菜单、预览下载、六语文案和旧版入口撤除情况按 M3/M7 分批验收 |
| 视觉验收 | 从旧版实际启动页记录桌面、窄屏和移动端截图，覆盖 CSS 的 1024/768/480 断点。集成后逐张对照字体、品牌、背景图形、表单卡、布局换行和按钮状态，再跑浏览器的本地/子路径登录及移动端操作。以旧版截图与实际交互作为样式验收基准 |

- [旧 IntraMind 登录版式与样式](../../../WeKnora-sync_v0.8.3_base/frontend/src/views/auth/Login.vue)
- [旧品牌 HTML 入口](../../../WeKnora-sync_v0.8.3_base/frontend/index.html)
- [目标登录、邀请与 OIDC 流程](../../frontend/src/views/auth/Login.vue)
- [目标注册策略](../../frontend/src/views/auth/registrationPolicy.ts)
