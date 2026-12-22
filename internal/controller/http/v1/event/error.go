package event_router

import (
	"ticketflow/internal/controller/response"
	"errors"
	"github.com/gin-gonic/gin"
	"ticketflow/internal/apperrors"
)

func handleError(ctx *gin.Context, err error) {
	if errType, ok := errors.AsType[*apperrors.IsRequired](err); ok {
		response.SendBadRequest(ctx, errType)
		return
	}
	response.SendInternalServerError(ctx, err)
}
