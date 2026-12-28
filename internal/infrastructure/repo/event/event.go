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

func (r *Repository) CreateEvent(ctx context.Context, event *event_entity.Event) (*event_entity.Event, error) {
	rows, err := r.db.Query(ctx, `
		INSERT into events (title, description, date, total_seats, available_seats, price)
		VALUES ($1,$2,$3,$4,$4,$5)
		RETURNING id, title, description, date, total_seats, available_seats, price, created_at
	`, event.Title, event.Description, event.Date, event.TotalSeats, event.Price) 
	
	if err != nil {
		return event, err
	}

	event, err = pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[event_entity.Event])
	if err != nil {
		return event, err
	}

	return event, nil
}