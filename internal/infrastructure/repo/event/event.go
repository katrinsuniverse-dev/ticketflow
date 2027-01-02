package event_repo

import (
	"context"
	"errors"
	"ticketflow/internal/apperrors"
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

//MARK:GetEventByID

func (r *Repository) GetEventByID(ctx context.Context, id int64) (*event_entity.Event, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, title, description, date, total_seats, available_seats, price, created_at
		FROM events
		WHERE id = $1
	`, id)
	if err != nil {
		return nil, err
	}

	event, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[event_entity.Event])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &apperrors.EventNotFound{ID: id}
		}
		return nil, err
	}

	return event, nil
} //добавим кастомную ошиюку в internal/apperrors на случай если события с искомым id не будет
//Например, клиент запрашивает событие с ID 15.
//PostgreSQL не находит запись.
//CollectExactlyOneRow возвращает pgx.ErrNoRows.
//Repository преобразует её в apperrors.EventNotFound.
//Ошибка передаётся выше по слоям приложения.

// MARK: DeleteEventByID
func (r *Repository) DeleteEventByID(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM events
        WHERE id = $1
    `, id)
	//Exec() возвращает CommandTag — информацию о выполненной SQL-команде

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 { // метод возвращает количество строк, затронутых SQL-командой
		return &apperrors.EventNotFound{ID: id}
	}

	return nil
}
