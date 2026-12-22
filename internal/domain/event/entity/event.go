package event_entity

import "time"

type Event struct {
	ID             int       `db:"id"`
	Title          string    `db:"title"`
	Description    string    `db:"description"`
	Date           time.Time `db:"date"`
	TotalSeats     int       `db:"total_seats"`
	AvailableSeats int       `db:"available_seats"`
	Price          int       `db:"price"`
	CreatedAt      time.Time `db:"created_at"`
}
