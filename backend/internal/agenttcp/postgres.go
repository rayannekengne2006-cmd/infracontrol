package agenttcp

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRecorder struct {
	DB *pgxpool.Pool
}

func (recorder PostgresRecorder) Enroll(ctx context.Context, agentID, tokenHash, hostname string) error {
	tx, err := recorder.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var (
		machineID  int64
		storedHash string
		status     string
	)
	err = tx.QueryRow(
		ctx,
		`SELECT machine_id, token_hash, status
		 FROM agents
		 WHERE id = $1
		 FOR UPDATE`,
		agentID,
	).Scan(&machineID, &storedHash, &status)
	if err == nil {
		if storedHash != tokenHash || status != "approved" {
			return ErrUnauthorized
		}
		if _, err := tx.Exec(
			ctx,
			`UPDATE machines SET hostname = $1, updated_at = NOW() WHERE id = $2`,
			hostname,
			machineID,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(
			ctx,
			`UPDATE agents SET last_seen_at = NOW() WHERE id = $1`,
			agentID,
		); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	err = tx.QueryRow(
		ctx,
		`INSERT INTO machines (hostname)
		 VALUES ($1)
		 RETURNING id`,
		hostname,
	).Scan(&machineID)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(
		ctx,
		`INSERT INTO agents (id, machine_id, status, approved_at, last_seen_at, token_hash)
		 VALUES ($1, $2, 'approved', NOW(), NOW(), $3)`,
		agentID,
		machineID,
		tokenHash,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (recorder PostgresRecorder) RecordBattery(ctx context.Context, agentID, tokenHash string, percent int) error {
	var metricID int64
	err := recorder.DB.QueryRow(
		ctx,
		`WITH approved_agent AS (
		     UPDATE agents
		     SET last_seen_at = NOW()
		     WHERE id = $1 AND token_hash = $2 AND status = 'approved'
		     RETURNING id
		 )
		 INSERT INTO metrics (agent_id, timestamp, metric_type, value, unit)
		 SELECT id, NOW(), 'battery', $3, '%'
		 FROM approved_agent
		 RETURNING id`,
		agentID,
		tokenHash,
		float64(percent),
	).Scan(&metricID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUnauthorized
	}
	return err
}
