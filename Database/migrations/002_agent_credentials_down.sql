DROP INDEX IF EXISTS idx_agents_one_active_per_machine;
DROP INDEX IF EXISTS idx_agents_token_hash;

ALTER TABLE agents
    DROP COLUMN IF EXISTS token_hash;
