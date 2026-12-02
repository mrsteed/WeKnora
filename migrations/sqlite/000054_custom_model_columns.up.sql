-- Keep the upstream Lite schema usable by the shared application models.
-- Existing native rows retain workspace-wide visibility.
ALTER TABLE users ADD COLUMN phone TEXT;
ALTER TABLE users ADD COLUMN is_super_admin BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE organizations ADD COLUMN tenant_id INTEGER;
ALTER TABLE organizations ADD COLUMN parent_id TEXT;
ALTER TABLE organizations ADD COLUMN path TEXT DEFAULT '';
ALTER TABLE organizations ADD COLUMN level INTEGER DEFAULT 1;
ALTER TABLE organizations ADD COLUMN sort_order INTEGER DEFAULT 0;
ALTER TABLE knowledge_bases ADD COLUMN visibility TEXT NOT NULL DEFAULT 'global';
ALTER TABLE knowledge_bases ADD COLUMN organization_id TEXT;
ALTER TABLE custom_agents ADD COLUMN visibility TEXT NOT NULL DEFAULT 'global';
ALTER TABLE custom_agents ADD COLUMN organization_id TEXT;
ALTER TABLE knowledges ADD COLUMN created_by TEXT NOT NULL DEFAULT '';
ALTER TABLE im_channels ADD COLUMN created_by TEXT NOT NULL DEFAULT '';

CREATE TABLE organization_members (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id),
    user_id TEXT NOT NULL REFERENCES users(id),
    tenant_id INTEGER NOT NULL,
    role TEXT NOT NULL DEFAULT 'viewer',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    UNIQUE (organization_id, user_id)
);

CREATE TABLE tenant_bootstrap_operations (
    id TEXT PRIMARY KEY,
    tenant_id INTEGER NOT NULL,
    idempotency_key TEXT NOT NULL,
    mode TEXT NOT NULL DEFAULT 'existing',
    status TEXT NOT NULL DEFAULT 'pending',
    request_hash TEXT NOT NULL DEFAULT '',
    request_payload TEXT,
    result_payload TEXT,
    root_org_id TEXT NOT NULL DEFAULT '',
    root_org_name TEXT NOT NULL DEFAULT '',
    user_id TEXT NOT NULL DEFAULT '',
    invite_url TEXT NOT NULL DEFAULT '',
    tenant_membership_done BOOLEAN NOT NULL DEFAULT FALSE,
    org_assignment_done BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (tenant_id, idempotency_key)
);
