package event_router

import (
	"context"
	event_dto "ticketflow/internal/domain/event/models/dto"
)

type IEventUseCase interface {
	GetEventList(ctx context.Context, reqData *event_dto.GetEventListRequest) ([]*event_dto.GetEventListResponse, error)
	CreateEvent(ctx context.Context, reqData *event_dto.CreateEventRequest) (*event_dto.CreateEventResponse, error)
	GetEventByID(ctx context.Context, reqData *event_dto.GetEventByIDRequest) (*event_dto.GetEventByIDResponse, error)
	DeleteEventByID(ctx context.Context, reqData *event_dto.DeleteEventByIDRequest) error
}

//IEventUseCase — интерфейс UseCase, с которым работает HTTP-контроллер.
