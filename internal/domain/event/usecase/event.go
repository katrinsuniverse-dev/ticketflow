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
	event := reqData.ToEntity()

	event, err := uc.eventRepo.CreateEvent(ctx, event)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "eventRepo.CreateEvent", err)
	}

	return event_dto.NewCreateEventResponse(event), nil
}

//MARK:GetEventbyID

func (uc *UseCase) GetEventByID(ctx context.Context, reqData *event_dto.GetEventByIDRequest) (*event_dto.GetEventByIDResponse, error) {

	const fnName = "GetEventByID"

	if err := reqData.Validate(); err != nil {
		return nil, err
	}

	event, err := uc.eventRepo.GetEventByID(ctx, reqData.ID)
	if err != nil {
		return nil, error_utils.NewWrapLogError(pkgName, fnName, "eventRepo.GetEventByID", err)
	}

	return event_dto.NewGetEventByIDResponse(event), nil
}

//MARK:DeleteEventbyID

func (uc *UseCase) DeleteEventByID(ctx context.Context, reqData *event_dto.DeleteEventByIDRequest) error {

	const fnName = "DeleteEventByID"

	if err := reqData.Validate(); err != nil {
		return err
	}

	err := uc.eventRepo.DeleteEventByID(ctx, reqData.ID)
	if err != nil {
		return error_utils.NewWrapLogError(pkgName, fnName, "eventRepo.DeleteEventByID", err)
	}

	return nil
}
