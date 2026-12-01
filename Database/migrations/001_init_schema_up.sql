-- 001_init_schema.up.sql
-- Schéma initial d'Infracontrol
-- PostgreSQL
-- Décision d'équipe : pas de table interfaces, pas de rôles (un seul compte humain).
-- Les informations réseau (mac, ipv4, ipv6) sont stockées dans machines.

-- ============================================================
-- 1. UTILISATEURS
-- ============================================================

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 2. MACHINES (inventaire + informations réseau)
-- ============================================================

CREATE TABLE machines (
    id         BIGSERIAL PRIMARY KEY,
    hostname   TEXT NOT NULL,
    os         TEXT,
    arch       TEXT,
    mac        TEXT,
    ipv4       INET,
    ipv6       INET,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_machines_hostname ON machines(hostname);
CREATE INDEX idx_machines_mac      ON machines(mac);
CREATE INDEX idx_machines_ipv4     ON machines(ipv4);

-- ============================================================
-- 3. AGENTS (identité et statut d'approbation)
-- ============================================================

CREATE TABLE agents (
    id            UUID PRIMARY KEY,
    machine_id    BIGINT NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
    status        TEXT NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'approved', 'revoked')),
    registered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    approved_at   TIMESTAMPTZ,
    approved_by   BIGINT REFERENCES users(id),
    last_seen_at  TIMESTAMPTZ
);

CREATE INDEX idx_agents_machine_id ON agents(machine_id);
CREATE INDEX idx_agents_status     ON agents(status);

-- ============================================================
-- 4. MÉTRIQUES HORODATÉES
-- ============================================================

CREATE TABLE metrics (
    id          BIGSERIAL PRIMARY KEY,
    agent_id    UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    timestamp   TIMESTAMPTZ NOT NULL,
    metric_type TEXT NOT NULL,
    value       DOUBLE PRECISION NOT NULL,
    unit        TEXT
);

CREATE INDEX idx_metrics_agent_time ON metrics(agent_id, timestamp DESC);
CREATE INDEX idx_metrics_type_time  ON metrics(metric_type, timestamp DESC);

-- ============================================================
-- 5. ALERTES
-- ============================================================

CREATE TABLE alerts (
    id          BIGSERIAL PRIMARY KEY,
    machine_id  BIGINT NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
    severity    TEXT NOT NULL CHECK (severity IN ('info', 'warning', 'critical')),
    status      TEXT NOT NULL DEFAULT 'open'
                CHECK (status IN ('open', 'acknowledged', 'resolved')),
    title       TEXT NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_alerts_status  ON alerts(status);
CREATE INDEX idx_alerts_machine ON alerts(machine_id);

-- ============================================================
-- 6. ÉVÉNEMENTS
-- ============================================================

CREATE TABLE events (
    id         BIGSERIAL PRIMARY KEY,
    machine_id BIGINT REFERENCES machines(id) ON DELETE SET NULL,
    event_type TEXT NOT NULL,
    message    TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_machine_time ON events(machine_id, created_at DESC);

-- ============================================================
-- 7. JOURNAL D'AUDIT
-- ============================================================

CREATE TABLE audit_logs (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT REFERENCES users(id) ON DELETE SET NULL,
    action     TEXT NOT NULL,
    target     TEXT,
    details    JSONB,
    ip_address INET,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_user_time ON audit_logs(user_id, created_at DESC);
CREATE INDEX idx_audit_action    ON audit_logs(action);

-- ============================================================
-- 8. COMMANDES DISTANTES
-- ============================================================

CREATE TABLE remote_commands (
    id           UUID PRIMARY KEY,
    agent_id     UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    requested_by BIGINT NOT NULL REFERENCES users(id),
    action       TEXT NOT NULL,
    parameters   JSONB,
    status       TEXT NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'sent', 'executed', 'failed', 'rejected')),
    output       TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    executed_at  TIMESTAMPTZ
);

CREATE INDEX idx_commands_agent  ON remote_commands(agent_id);
CREATE INDEX idx_commands_status ON remote_commands(status);