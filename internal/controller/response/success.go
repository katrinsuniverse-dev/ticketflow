package response

import (
	"net/http"
	"ticketflow/pkg/httpresponse"

	"github.com/gin-gonic/gin"
)

func sendSuccessResponse(ctx *gin.Context, status int, response *httpresponse.SuccessResponse) {
	ctx.JSON(status, response)
}

func SendNoContent(ctx *gin.Context) {
	sendSuccessResponse(
		ctx,
		http.StatusNoContent,
		nil,
	)
}

func SendOk(ctx *gin.Context) {
	sendSuccessResponse(
		ctx,
		http.StatusOK,
		nil,
	)
}

func SendOkData(ctx *gin.Context, data interface{}) {
	sendSuccessResponse(
		ctx,
		http.StatusOK,
		&httpresponse.SuccessResponse{
			Data: &data,
		},
	)
}
