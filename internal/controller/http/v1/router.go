package v1

import (
	"net/http"
	"ticketflow/internal/controller/middleware"

	event_router "ticketflow/internal/controller/http/v1/event"

	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	EventUC event_router.IEventUseCase
}

func NewRouter(handler *gin.Engine, deps *RouterDeps) {
	handler.Use(gin.Logger())
	handler.Use(gin.Recovery())
	handler.Use(middleware.InitCors())

	handler.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	h := handler.Group("/v1")
	{
		event_router.New(h, deps.EventUC)
	}
}
