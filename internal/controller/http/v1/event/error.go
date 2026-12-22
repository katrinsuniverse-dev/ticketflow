package event_router

import (
	"ticketflow/internal/controller/response"

	"github.com/gin-gonic/gin"
)

func handleError(ctx *gin.Context, err error) {

	response.SendInternalServerError(ctx, err)
}
