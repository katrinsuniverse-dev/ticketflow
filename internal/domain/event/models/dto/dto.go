package event_dto

import (
	"ticketflow/internal/apperrors"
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
		ID:             event.ID,
		Title:          event.Title,
		Description:    event.Description,
		Date:           event.Date,
		TotalSeats:     event.TotalSeats,
		AvailableSeats: event.AvailableSeats,
		Price:          event.Price,
		CreatedAt:      event.CreatedAt,
	}
}

func NewGetEventListResponse(eventList []*event_entity.Event) []*GetEventListResponse {
	result := make([]*GetEventListResponse, len(eventList))

	for ix := range eventList {
		result[ix] = newGetEventListResponse_Item(eventList[ix])
	}

	return result
}

type CreateEventRequest struct {
	Title       string
	Description string
	Date        time.Time
	TotalSeats  int
	Price       int
}

func (dto *CreateEventRequest) Validate() error {
	const (
		fieldTitle      = "title"
		fieldDate       = "date"
		fieldTotalSeats = "total_seats"
		fieldPrice      = "price"
	)

	var isRequiredErr apperrors.IsRequired

	if dto.Title == "" {
		isRequiredErr.AddField(fieldTitle)
	}

	if dto.Date.IsZero() {
		isRequiredErr.AddField(fieldDate)
	}

	if dto.TotalSeats == 0 {
		isRequiredErr.AddField(fieldTotalSeats)
	}

	if dto.Price == 0 {
		isRequiredErr.AddField(fieldPrice)
	}

	if isRequiredErr.HasError() {
		return &isRequiredErr
	}
	return nil
}

func (dto *CreateEventRequest) ToEntity() *event_entity.Event {
	return &event_entity.Event{
		Title:       dto.Title,
		Description: dto.Description,
		Date:        dto.Date,
		TotalSeats:  dto.TotalSeats,
		Price:       dto.Price,
	}
}

type CreateEventResponse struct {
	ID int `json:"id"`
}

func NewCreateEventResponse(event *event_entity.Event) *CreateEventResponse {
	return &CreateEventResponse{ID: event.ID}
}

// MARK: GetEventBYIDRequest
type GetEventByIDRequest struct {
	ID int64
}

func (dto *GetEventByIDRequest) Validate() error {
	if dto.ID <= 0 {
		return &apperrors.IncorrectFormat{
			Field: "id",
		}
	}

	return nil
}

type GetEventByIDResponse struct {
	ID             int       `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Date           time.Time `json:"date"`
	TotalSeats     int       `json:"total_seats"`
	AvailableSeats int       `json:"available_seats"`
	Price          int       `json:"price"`
	CreatedAt      time.Time `json:"created_at"`
}

//Здесь мы описываем, какие данные хотим получить в результате выполнения UseCase

func NewGetEventByIDResponse(event *event_entity.Event) *GetEventByIDResponse {
	return &GetEventByIDResponse{
		ID:             event.ID,
		Title:          event.Title,
		Description:    event.Description,
		Date:           event.Date,
		TotalSeats:     event.TotalSeats,
		AvailableSeats: event.AvailableSeats,
		Price:          event.Price,
		CreatedAt:      event.CreatedAt,
	}
}

// MARK: DeleteEventBYIDRequest
type DeleteEventByIDRequest struct {
	ID int64
}

// Шаг 6.1 проверка validate
func (dto *DeleteEventByIDRequest) Validate() error {
	if dto.ID <= 0 {
		return &apperrors.IncorrectFormat{
			Field: "id",
		}
	}

	return nil
}
