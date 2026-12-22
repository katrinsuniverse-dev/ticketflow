package di

import event_repo "ticketflow/internal/infrastructure/repo/event"

func (c *Container) EventRepo() *event_repo.Repository {
	if c.eventRepo == nil {
		c.eventRepo = event_repo.New(c.DB())
	}

	return c.eventRepo
}
