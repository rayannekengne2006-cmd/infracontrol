-- 001_init_schema.down.sql
-- Suppression dans l'ordre inverse des dépendances

DROP TABLE IF EXISTS remote_commands;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS events;
DROP TABLE IF EXISTS alerts;
DROP TABLE IF EXISTS metrics;
DROP TABLE IF EXISTS agents;
DROP TABLE IF EXISTS machines;
DROP TABLE IF EXISTS users;