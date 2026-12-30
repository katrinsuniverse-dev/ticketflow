package event_router

import (
	"net/http"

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
		h.GET("/:id", r.getEventByID)
		h.DELETE("/:id", r.deleteEventByID)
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

func (r *router) getEventByID(ctx *gin.Context) {

	var reqData event_router_models.GetEventByIDRequest
	//_ = ctx.ShouldBindUri(&reqData)

	if err := ctx.ShouldBindUri(&reqData); err != nil {
		response.SendBadRequest(ctx, err)
		return
	}

	domainData := reqData.ToDomain()

	data, err := r.uc.GetEventByID(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response.SendOkData(ctx, data)
}

// MARK:
func (r *router) deleteEventByID(ctx *gin.Context) {
	var reqData event_router_models.DeleteEventByIDRequest

	if err := ctx.ShouldBindUri(&reqData); err != nil {
		response.SendBadRequest(ctx, err)
		return
	}

	domainData := reqData.ToDomain()

	err := r.uc.DeleteEventByID(ctx, domainData)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
