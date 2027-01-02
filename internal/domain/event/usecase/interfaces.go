package event_usecase

import (
	"context"
	event_entity "ticketflow/internal/domain/event/entity"
)

type iEventRepo interface {
	GetEventList(ctx context.Context) ([]*event_entity.Event, error)
	CreateEvent(ctx context.Context, event *event_entity.Event) (*event_entity.Event, error)
	GetEventByID(ctx context.Context, id int64) (*event_entity.Event, error)
	DeleteEventByID(ctx context.Context, id int64) error
}

//iEventRepo — интерфейс репозитория, с которым работает UseCase.
