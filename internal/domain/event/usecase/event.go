package event_usecase

import (
	"context"
	event_dto "ticketflow/internal/domain/event/models/dto"
	error_utils "ticketflow/utils/error"
)

const pkgName = "event_usecase"

type UseCase struct {
	eventRepo iEventRepo
}

func New(
	eventRepo iEventRepo,
) *UseCase {
	return &UseCase{
		eventRepo: eventRepo,
	}
}

func (uc *UseCase) GetEventList(ctx context.Context, reqData *event_dto.GetEventListRequest) ([]*event_dto.GetEventListResponse, error) {

	const fnName = "GetEventList"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	eventList, err := uc.eventRepo.GetEventList(ctx)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "eventRepo.GetEventList", err)
	}

	return event_dto.NewGetEventListResponse(eventList), nil
}

func (uc *UseCase) CreateEvent(ctx context.Context, reqData *event_dto.CreateEventRequest) (*event_dto.CreateEventResponse, error) {

	const fnName = "CreateEvent"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}
	event:=reqData.ToEntity()

	event, err := uc.eventRepo.CreateEvent(ctx, event)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "eventRepo.CreateEvent", err)
	}

	return event_dto.NewCreateEventResponse(event), nil
}

