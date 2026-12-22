package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	_errorCodeConstraint       = "23503"
	_errorCodeUniqueConstraint = "23505"
)

type ErrorsCode struct {
	CodeConstraint       string
	CodeUniqueConstraint string
}

type Postgres struct {
	*pgxpool.Pool
	Errors ErrorsCode
}

func New(dns string) (*Postgres, error) {

	pg := &Postgres{
		Errors: ErrorsCode{
			CodeConstraint:       _errorCodeConstraint,
			CodeUniqueConstraint: _errorCodeUniqueConstraint,
		},
	}

	config, err := pgxpool.ParseConfig(dns)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.ParseConfig: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.NewWithConfig: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pool.Ping: %w", err)
	}

	pg.Pool = pool

	return pg, nil
}

func (p *Postgres) Close() error {
	p.Pool.Close()
	return nil
}
