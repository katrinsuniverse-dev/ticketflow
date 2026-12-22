package event_dto

import (
	event_entity "ticketflow/internal/domain/event/entity"
	"time"
)

type GetEventListRequest struct {
	//TODO: В будущем тут будут фильтры и что за пользователь
}

func (dto *GetEventListRequest) Validate() error {
	return nil
}

type GetEventListResponse struct {
	ID             int       `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Date           time.Time `json:"date"`
	TotalSeats     int       `json:"total_seats"`
	AvailableSeats int       `json:"available_seats"`
	Price          int       `json:"price"`
	CreatedAt      time.Time `json:"created_at"`
}

func newGetEventListResponse_Item(event *event_entity.Event) *GetEventListResponse {
	return &GetEventListResponse{
		ID:          event.ID,
		Title:       event.Title,
		Description: event.Description,
		Date:        event.Date,
		TotalSeats:  event.TotalSeats,
		Price:       event.Price,
		CreatedAt:   event.CreatedAt,
	}
}

func NewGetEventListResponse(eventList []*event_entity.Event) []*GetEventListResponse {
	result := make([]*GetEventListResponse, len(eventList))

	for ix := range eventList {
		result[ix] = newGetEventListResponse_Item(eventList[ix])
	}

	return result
}
