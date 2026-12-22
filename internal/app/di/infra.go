package di

import (
	"log"
	"ticketflow/pkg/httpserver"
	"ticketflow/pkg/postgres"

	"github.com/gin-gonic/gin"
)

func (c *Container) DB() *postgres.Postgres {
	if c.db == nil {
		db, err := postgres.New(c.cfg.Pg.GetDSN())
		if err != nil {
			log.Fatal(err)
		}

		c.db = db
	}

	return c.db
}

func (c *Container) Gin() *gin.Engine {
	if c.handler == nil {
		c.handler = gin.New()
	}

	return c.handler
}

func (c *Container) HTTPServer() *httpserver.Server {
	if c.httpserver == nil {
		c.httpserver = httpserver.NewHttpServer(c.cfg.Http.Host, c.cfg.Http.Port, c.Gin())
	}

	return c.httpserver
}
