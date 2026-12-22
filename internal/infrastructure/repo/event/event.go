package event_repo

import (
	"context"
	event_entity "ticketflow/internal/domain/event/entity"
	"ticketflow/pkg/postgres"

	"github.com/jackc/pgx/v5"
)

type Repository struct {
	db *postgres.Postgres
}

func New(db *postgres.Postgres) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetEventList(ctx context.Context) ([]*event_entity.Event, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, title, description, date, total_seats, available_seats, price, created_at
		FROM events
		ORDER BY date
	`)
	if err != nil {
		return nil, err
	}

	events, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[event_entity.Event])
	if err != nil {
		return nil, err
	}

	return events, nil
}
