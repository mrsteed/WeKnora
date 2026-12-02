\set ON_ERROR_STOP on
-- Run after restoring a verified backup, with app and workers stopped:
-- psql --single-transaction --file scripts/bridge-custom-v083-postgres.sql
-- Configure the connection using the PostgreSQL client environment.
LOCK TABLE schema_migrations IN ACCESS EXCLUSIVE MODE;

DO $$
DECLARE
    legacy_version bigint;
    legacy_dirty boolean;
BEGIN
    SELECT version, dirty INTO STRICT legacy_version, legacy_dirty FROM schema_migrations;
    IF legacy_dirty OR legacy_version NOT BETWEEN 119 AND 122 THEN
        RAISE EXCEPTION 'Expected a clean custom v0.8.3 ledger at 119–122, found version %, dirty %', legacy_version, legacy_dirty;
    END IF;
    IF to_regclass(format('%I.agent_prompts', current_schema())) IS NOT NULL
       OR to_regclass(format('%I.agent_run_suspensions', current_schema())) IS NOT NULL
       OR EXISTS (SELECT 1 FROM information_schema.columns
           WHERE table_schema = current_schema() AND ((table_name = 'messages' AND column_name = 'run_state')
             OR (table_name = 'tenants' AND column_name = 'assistant_config')
             OR (table_name = 'sessions' AND column_name = 'kind'))) THEN
        RAISE EXCEPTION 'Upstream v0.9 migrations are already present; inspect the backup before proceeding';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
         WHERE table_schema = current_schema() AND table_name = 'im_channels' AND column_name = 'created_by')
       OR (legacy_version >= 120 AND NOT EXISTS (SELECT 1 FROM information_schema.columns
         WHERE table_schema = current_schema() AND table_name = 'knowledges' AND column_name = 'created_by'))
       OR (legacy_version >= 121 AND to_regclass(format('%I.tenant_bootstrap_operations', current_schema())) IS NULL)
       OR (legacy_version >= 122 AND NOT EXISTS (SELECT 1 FROM information_schema.columns
         WHERE table_schema = current_schema() AND table_name = 'custom_agents' AND column_name = 'visibility')) THEN
        RAISE EXCEPTION 'Custom v0.8.3 structural markers do not match migration version %', legacy_version;
    END IF;
END $$;

-- Replay exactly the shipped migrations. The old version number cannot be
-- used as a starting point because versions 119–122 represent different SQL.
\ir ../migrations/versioned/000119_agent_prompts.up.sql
\ir ../migrations/versioned/000120_tenant_assistant_config.up.sql
\ir ../migrations/versioned/000121_session_kind.up.sql
\ir ../migrations/versioned/000122_feishu_deep_adaptation_resync.up.sql
\ir ../migrations/versioned/000123_resource_content_hash_index.up.sql
\ir ../migrations/versioned/000124_agent_collaborations.up.sql
\ir ../migrations/versioned/000125_remove_empty_image_chunks.up.sql
\ir ../migrations/versioned/000126_mcp_tool_risk.up.sql
\ir ../migrations/versioned/000127_agent_grants.up.sql
\ir ../migrations/versioned/000128_automations.up.sql
\ir ../migrations/versioned/000129_session_owner_auth_source.up.sql
\ir ../migrations/versioned/000130_sandbox_user_allocation.up.sql
\ir ../migrations/versioned/000131_automation_execution_duration.up.sql
\ir ../migrations/versioned/000132_automation_model.up.sql
\ir ../migrations/versioned/000133_automation_assistant.up.sql
\ir ../migrations/versioned/000134_tenant_default_settings.up.sql
\ir ../migrations/versioned/000135_audit_log_actor_width.up.sql
\ir ../migrations/versioned/000136_credential_vault.up.sql
\ir ../migrations/versioned/000137_im_session_mode_indexes.up.sql
\ir ../migrations/versioned/000138_agent_prompts_principal_width.up.sql
\ir ../migrations/versioned/000139_custom_organization_tree.up.sql
\ir ../migrations/versioned/000140_custom_resource_visibility.up.sql
\ir ../migrations/versioned/000141_custom_content_creators.up.sql
\ir ../migrations/versioned/000142_tenant_bootstrap_operations.up.sql

DO $$
BEGIN
    IF to_regclass(format('%I.credential_vault_items', current_schema())) IS NULL
       OR to_regclass(format('%I.agent_run_suspensions', current_schema())) IS NULL
       OR to_regclass(format('%I.idx_custom_org_member_identity', current_schema())) IS NULL
       OR NOT EXISTS (SELECT 1 FROM information_schema.columns
           WHERE table_schema = current_schema() AND table_name = 'agent_prompts'
             AND column_name = 'user_id' AND character_maximum_length = 512) THEN
        RAISE EXCEPTION 'Target migration verification failed';
    END IF;
END $$;

UPDATE schema_migrations SET version = 142, dirty = FALSE;
