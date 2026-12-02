-- The tree is local to a workspace. Rows without tenant_id remain upstream
-- collaboration organizations, including those with owner_tenant_id set.
ALTER TABLE organizations
    ADD COLUMN IF NOT EXISTS tenant_id BIGINT,
    ADD COLUMN IF NOT EXISTS parent_id VARCHAR(36),
    ADD COLUMN IF NOT EXISTS path TEXT DEFAULT '',
    ADD COLUMN IF NOT EXISTS level INTEGER DEFAULT 1,
    ADD COLUMN IF NOT EXISTS sort_order INTEGER DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_custom_org_tree_tenant_parent
    ON organizations (tenant_id, parent_id, sort_order)
    WHERE tenant_id IS NOT NULL AND deleted_at IS NULL;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS phone VARCHAR(20),
    ADD COLUMN IF NOT EXISTS is_super_admin BOOLEAN NOT NULL DEFAULT FALSE;

-- Migration 45 renamed the historical collaboration table. Local per-user
-- membership has its own lifecycle and must not be backfilled from it.
CREATE TABLE IF NOT EXISTS organization_members (
    id VARCHAR(36) PRIMARY KEY,
    organization_id VARCHAR(36) NOT NULL REFERENCES organizations(id),
    user_id VARCHAR(36) NOT NULL REFERENCES users(id),
    tenant_id BIGINT NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT 'viewer',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

ALTER TABLE organization_members
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

CREATE UNIQUE INDEX IF NOT EXISTS idx_custom_org_member_identity
    ON organization_members (organization_id, user_id);
CREATE INDEX IF NOT EXISTS idx_custom_org_member_scope
    ON organization_members (tenant_id, user_id, organization_id)
    WHERE deleted_at IS NULL;
