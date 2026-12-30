package event_router

import (
	"errors"
	"ticketflow/internal/apperrors"
	"ticketflow/internal/controller/response"

	"github.com/gin-gonic/gin"
)

func handleError(ctx *gin.Context, err error) {
	if errType, ok := errors.AsType[*apperrors.IsRequired](err); ok {
		response.SendBadRequest(ctx, errType)
		return
	}

	//добавили еще одну ошибку по GetID EventNotFound
	if errType, ok := errors.AsType[*apperrors.EventNotFound](err); ok {
		response.SendNotFound(ctx, errType)
		return
	}

	response.SendInternalServerError(ctx, err)
}
