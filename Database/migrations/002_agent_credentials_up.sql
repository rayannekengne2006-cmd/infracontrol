ALTER TABLE agents
    ADD COLUMN token_hash TEXT;

CREATE UNIQUE INDEX idx_agents_token_hash
    ON agents(token_hash)
    WHERE token_hash IS NOT NULL;

CREATE UNIQUE INDEX idx_agents_one_active_per_machine
    ON agents(machine_id)
    WHERE status IN ('pending', 'approved');
