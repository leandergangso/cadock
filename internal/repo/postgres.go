package repo

import (
	"app/internal/repo/migrations"
	"app/internal/repo/queries"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*30)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	cfg.MaxConns = 20
	cfg.MinConns = 5
	cfg.MaxConnLifetime = 1 * time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute
	cfg.HealthCheckPeriod = 5 * time.Minute

	dbPool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open DB connection: %w", err)
	}
	err = dbPool.Ping(ctx)
	if err != nil {
		dbPool.Close()
		return nil, fmt.Errorf("ping DB: %w", err)
	}
	err = migrations.MigrateUP(ctx, dbPool)
	if err != nil {
		dbPool.Close()
		return nil, fmt.Errorf("migrate DB: %w", err)
	}

	return &Postgres{
		Pool:    dbPool,
		Queries: queries.New(dbPool),
	}, nil
}

type Postgres struct {
	*pgxpool.Pool
	*queries.Queries
}
