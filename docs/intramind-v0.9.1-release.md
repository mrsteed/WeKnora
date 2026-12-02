# IntraMind v0.9.1 集成交付

集成分支为 `sync/v0.9.1-custom`。目标底座为 `a40713369714d226b091cde840ebe283c8a370d1`，旧定制来源为 `77912c736b3ecd01b74e1aec0ccb1cc94b063305`。

## PostgreSQL 升级

目标 PostgreSQL 迁移尾号为 142。旧定制的 119–122 与上游同号迁移内容不同。对确认属于旧定制的干净账本，在已恢复并停写的隔离副本中运行以下命令。连接使用该副本的 PostgreSQL 客户端环境变量。

```bash
psql --single-transaction --set ON_ERROR_STOP=1 --file scripts/bridge-custom-v083-postgres.sql
```

核对账本为 142 且 `dirty=false`，检查组织路径、成员角色、知识库和智能体的可见性及组织归属。切换后如需回退，恢复升级前的整套备份并使用对应旧版应用。

## 验收状态

- 隔离 PostgreSQL 已验证旧账本转换、合成备份恢复、组织分支隔离和工作空间初始化幂等。
- 前端类型检查、生产构建和 48 项专项通过。DocReader 专项通过 37 项，1 项因缺少 ImageMagick 跳过。
- Go 全量测试仍有失败，需要在发布环境复跑。代表性的网络与模型用例已在纯上游快照复现。
- 发布仍需用真实旧备份和目标部署配置，完成镜像构建、对象存储与索引恢复，以及实际启用的 OIDC、IM 和 MCP 服务验收。
