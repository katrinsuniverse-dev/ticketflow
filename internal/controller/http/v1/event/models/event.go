package event_router_models

import (
	event_dto "ticketflow/internal/domain/event/models/dto"
	"time"
)

type GetEventListRequest struct {
	//TODO: В будущем тут будут фильтры
}

func (r *GetEventListRequest) ToDomain() *event_dto.GetEventListRequest {
	return (*event_dto.GetEventListRequest)(r)
}

type CreateEventRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	TotalSeats  int       `json:"total_seats"`
	Price       int       `json:"price"`
}

func (r *CreateEventRequest) ToDomain() *event_dto.CreateEventRequest {
	return (*event_dto.CreateEventRequest)(r)
}
