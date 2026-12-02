DROP TABLE IF EXISTS organization_members;
DROP INDEX IF EXISTS idx_custom_org_tree_tenant_parent;

ALTER TABLE organizations
    DROP COLUMN IF EXISTS sort_order,
    DROP COLUMN IF EXISTS level,
    DROP COLUMN IF EXISTS path,
    DROP COLUMN IF EXISTS parent_id,
    DROP COLUMN IF EXISTS tenant_id;

ALTER TABLE users
    DROP COLUMN IF EXISTS is_super_admin,
    DROP COLUMN IF EXISTS phone;
