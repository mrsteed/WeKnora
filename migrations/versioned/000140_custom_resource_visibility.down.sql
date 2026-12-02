DROP INDEX IF EXISTS idx_custom_kb_visibility;
DROP INDEX IF EXISTS idx_custom_agent_visibility;

ALTER TABLE knowledge_bases
    DROP COLUMN IF EXISTS organization_id,
    DROP COLUMN IF EXISTS visibility;

ALTER TABLE custom_agents
    DROP COLUMN IF EXISTS organization_id,
    DROP COLUMN IF EXISTS visibility;
