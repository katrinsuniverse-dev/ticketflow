package event_router

import (
	event_router_models "ticketflow/internal/controller/http/v1/event/models"
	"ticketflow/internal/controller/response"

	"github.com/gin-gonic/gin"
)

type router struct {
	uc IEventUseCase
}

func New(
	handler *gin.RouterGroup,
	uc IEventUseCase,
) {
	r := router{
		uc: uc,
	}

	h := handler.Group("/events")
	{
		h.GET("", r.getEventList)
	}
}

func (r *router) getEventList(ctx *gin.Context) {

	var reqData event_router_models.GetEventListRequest
	_ = ctx.ShouldBindUri(&reqData)

	domainData := reqData.ToDomain()

	data, err := r.uc.GetEventList(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}
