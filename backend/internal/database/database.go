package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"infracontrol/backend/internal/config"
)

func ConnectDB(cfg *config.Config) (*pgxpool.Pool, error) {

	// Construction de l'adresse de connexion
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	// Création de la configuration du pool
	poolConfig, err := pgxpool.ParseConfig(dsn)

	if err != nil {
		return nil, fmt.Errorf("erreur de configuration PostgreSQL : %w", err)
	}

	// Configuration du pool
	poolConfig.MaxConns = 10
	poolConfig.MinConns = 2

	// Création du pool
	pool, err := pgxpool.NewWithConfig(
		context.Background(),
		poolConfig,
	)

	if err != nil {
		return nil, fmt.Errorf("impossible de créer le pool PostgreSQL : %w", err)
	}

	// Vérification de la connexion
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	err = pool.Ping(ctx)

	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("connexion PostgreSQL échouée : %w", err)
	}

	return pool, nil
}
