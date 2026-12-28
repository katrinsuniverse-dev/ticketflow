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
		h.POST("", r.createEvent)
	}
}

func (r *router) getEventList(ctx *gin.Context) {

	var reqData event_router_models.GetEventListRequest
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain()

	data, err := r.uc.GetEventList(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

func (r *router) createEvent(ctx *gin.Context) {

	var reqData event_router_models.CreateEventRequest
	_ = ctx.ShouldBindJSON(&reqData)

	domainData := reqData.ToDomain()

	data, err := r.uc.CreateEvent(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}