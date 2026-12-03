package main

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store keeps the last good snapshot in Postgres, so a restart or a BKN
// outage never empties the page. The table is created on start-up.
type Store struct {
	pool *pgxpool.Pool
}

const cacheKey = "cpns-2026"

func openStore(ctx context.Context, url string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 4
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	_, err = pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS cpns_formasi_cache (
    cache_key   VARCHAR(50)  PRIMARY KEY,
    version     VARCHAR(32)  NOT NULL,
    row_count   INTEGER      NOT NULL DEFAULT 0,
    fetched_at  TIMESTAMPTZ  NOT NULL,
    payload     BYTEA        NOT NULL,
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
)`)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

// Load returns the saved snapshot (gzip JSON), or nil when there is none.
func (s *Store) Load(ctx context.Context) (payload []byte, fetchedAt time.Time, err error) {
	err = s.pool.QueryRow(ctx, `SELECT payload, fetched_at FROM cpns_formasi_cache WHERE cache_key = $1`, cacheKey).Scan(&payload, &fetchedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, time.Time{}, nil
	}
	return payload, fetchedAt, err
}

// Save replaces the saved snapshot.
func (s *Store) Save(ctx context.Context, version string, rows int, fetchedAt time.Time, payload []byte) error {
	_, err := s.pool.Exec(ctx, `
INSERT INTO cpns_formasi_cache (cache_key, version, row_count, fetched_at, payload, updated_at)
VALUES ($1, $2, $3, $4, $5, NOW())
ON CONFLICT (cache_key) DO UPDATE SET version = EXCLUDED.version, row_count = EXCLUDED.row_count,
    fetched_at = EXCLUDED.fetched_at, payload = EXCLUDED.payload, updated_at = NOW()`,
		cacheKey, version, rows, fetchedAt, payload)
	return err
}

// Ping is used by the health check.
func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }
