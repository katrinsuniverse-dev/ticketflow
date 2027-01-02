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

// MARK: GetEventByIDRequest
type GetEventByIDRequest struct {
	ID int64 `uri:"id" binding:"required"`
}

//uri:"id" — Gin должен взять значение из параметра URL с именем id

func (r *GetEventByIDRequest) ToDomain() *event_dto.GetEventByIDRequest {
	return (*event_dto.GetEventByIDRequest)(r)
}

// MARK: DELETE EventByID
type DeleteEventByIDRequest struct {
	ID int64 `uri:"id" binding:"required"`
}

func (r *DeleteEventByIDRequest) ToDomain() *event_dto.DeleteEventByIDRequest {
	return (*event_dto.DeleteEventByIDRequest)(r)
}
