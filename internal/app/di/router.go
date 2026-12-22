package di

import (
	v1 "ticketflow/internal/controller/http/v1"
)

func (c *Container) InitRouter() {
	v1.NewRouter(c.Gin(), c.RouterDeps())
}

func (c *Container) RouterDeps() *v1.RouterDeps {
	return &v1.RouterDeps{
		EventUC: c.EventUseCase(),
	}
}
