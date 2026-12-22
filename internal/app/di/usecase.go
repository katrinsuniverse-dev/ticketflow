package di

import event_usecase "ticketflow/internal/domain/event/usecase"

func (c *Container) EventUseCase() *event_usecase.UseCase {
	if c.eventUC == nil {
		c.eventUC = event_usecase.New(c.EventRepo())
	}

	return c.eventUC
}
