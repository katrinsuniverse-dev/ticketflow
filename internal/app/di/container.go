package di

import (
	"ticketflow/config"
	event_usecase "ticketflow/internal/domain/event/usecase"
	event_repo "ticketflow/internal/infrastructure/repo/event"
	"ticketflow/pkg/httpserver"
	"ticketflow/pkg/postgres"

	"github.com/gin-gonic/gin"
)

type Container struct {
	cfg *config.Config
	infra
	repo
	uc
}

type infra struct {
	db         *postgres.Postgres
	handler    *gin.Engine
	httpserver *httpserver.Server
}

type repo struct {
	eventRepo *event_repo.Repository
}

type uc struct {
	eventUC *event_usecase.UseCase
}

func New(cfg *config.Config) *Container {
	return &Container{cfg: cfg}
}

func (c *Container) Config() *config.Config {
	return c.cfg
}
