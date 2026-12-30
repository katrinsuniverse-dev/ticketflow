package apperrors

import (
	"fmt"
)

// MARK: ошибка по ID для отсутствующего события
type EventNotFound struct {
	ID int64
}

func (e *EventNotFound) Error() string {
	return fmt.Sprintf("Событие с ID %d не найдено", e.ID)
}
