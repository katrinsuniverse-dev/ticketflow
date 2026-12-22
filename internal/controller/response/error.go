package response

import (
	"net/http"
	"ticketflow/pkg/httpresponse"

	"github.com/gin-gonic/gin"
)

func sendFailureResponse(ctx *gin.Context, status int, response *httpresponse.ErrorResponse) {
	ctx.AbortWithStatusJSON(status, response)
}

func SendInternalServerError(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusInternalServerError,
		httpresponse.NewErrorResponse(err),
	)
}

func SendBadRequest(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusBadRequest,
		httpresponse.NewErrorResponse(err),
	)
}

func SendForbidden(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusForbidden,
		httpresponse.NewErrorResponse(err),
	)
}

func SendUnauthorized(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusUnauthorized,
		httpresponse.NewErrorResponse(err),
	)
}

func SendNotFound(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusNotFound,
		httpresponse.NewErrorResponse(err),
	)
}

func SendValidError(ctx *gin.Context, err error) {
	sendFailureResponse(
		ctx,
		http.StatusBadRequest,
		httpresponse.NewErrorResponse(err),
	)
}
