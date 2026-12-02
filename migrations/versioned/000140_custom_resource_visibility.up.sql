-- Existing upstream resources retain workspace visibility. New application
-- writes default to private and set an organization explicitly when required.
ALTER TABLE knowledge_bases
    ADD COLUMN IF NOT EXISTS visibility VARCHAR(20) NOT NULL DEFAULT 'global',
    ADD COLUMN IF NOT EXISTS organization_id VARCHAR(36);

ALTER TABLE custom_agents
    ADD COLUMN IF NOT EXISTS visibility VARCHAR(20) NOT NULL DEFAULT 'global',
    ADD COLUMN IF NOT EXISTS organization_id VARCHAR(36);

ALTER TABLE knowledge_bases ALTER COLUMN visibility SET DEFAULT 'private';
ALTER TABLE custom_agents ALTER COLUMN visibility SET DEFAULT 'private';

UPDATE custom_agents
   SET visibility = 'global', organization_id = NULL
 WHERE is_builtin AND deleted_at IS NULL
   AND (visibility IS DISTINCT FROM 'global' OR organization_id IS NOT NULL);

CREATE INDEX IF NOT EXISTS idx_custom_kb_visibility
    ON knowledge_bases (tenant_id, visibility, organization_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_custom_agent_visibility
    ON custom_agents (tenant_id, visibility, organization_id) WHERE deleted_at IS NULL;
