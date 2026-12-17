// Package store implementa los repositorios SQL sobre PostgreSQL (Supabase).
// Toda consulta de datos filtra por user_id.
package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/moniq/api/internal/httpx"
)

type Store struct {
	Pool *pgxpool.Pool
	Loc  *time.Location
}

func New(pool *pgxpool.Pool, loc *time.Location) *Store { return &Store{Pool: pool, Loc: loc} }

// Connect abre el pool. Con el pooler de transacciones de Supabase (puerto 6543)
// se usa el protocolo simple para evitar prepared statements.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	if cfg.ConnConfig.Port == 6543 {
		cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func (s *Store) Ping(ctx context.Context) error { return s.Pool.Ping(ctx) }

func (s *Store) Today() string { return time.Now().In(s.Loc).Format("2006-01-02") }

// WithTx ejecuta fn en una transacción; hace rollback ante cualquier error.
func (s *Store) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// pgCode devuelve el código SQLSTATE y el nombre de la restricción, si el error viene de Postgres.
func pgCode(err error) (code, constraint string) {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		return pe.Code, pe.ConstraintName
	}
	return "", ""
}

func isUnique(err error, constraint string) bool {
	c, name := pgCode(err)
	return c == "23505" && (constraint == "" || strings.Contains(name, constraint))
}

var errNotFound = errors.New("not found")

func notFound(what string) error { return httpx.NotFound(what) }

func isNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
