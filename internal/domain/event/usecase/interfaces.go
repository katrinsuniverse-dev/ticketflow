package event_usecase

import (
	"context"
	event_entity "ticketflow/internal/domain/event/entity"
)

type iEventRepo interface {
	GetEventList(ctx context.Context) ([]*event_entity.Event, error)
}
