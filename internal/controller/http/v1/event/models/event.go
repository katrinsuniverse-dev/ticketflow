package event_router_models

import event_dto "ticketflow/internal/domain/event/models/dto"

type GetEventListRequest struct {
	//TODO: В будущем тут будут фильтры
}

func (r *GetEventListRequest) ToDomain() *event_dto.GetEventListRequest {
	return (*event_dto.GetEventListRequest)(r)
}
