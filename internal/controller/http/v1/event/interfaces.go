package event_router

import (
	"context"
	event_dto "ticketflow/internal/domain/event/models/dto"
)

type IEventUseCase interface {
	GetEventList(ctx context.Context, reqData *event_dto.GetEventListRequest) ([]*event_dto.GetEventListResponse, error)
}
