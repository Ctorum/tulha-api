package infra

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type BaseResponseEnveloper struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

func OK(c *gin.Context, status int, message string, data any) {
	c.JSON(status, BaseResponseEnveloper{Success: true, Message: message, Data: data})
}

func Fail(c *gin.Context, status int, message string, err error) {
	r := BaseResponseEnveloper{Success: false, Message: message}
	if err != nil {
		r.Detail = err.Error()
	}
	c.JSON(status, r)
}

func BadRequest(c *gin.Context, err error) {
	Fail(c, http.StatusBadRequest, "Invalid request", err)
}
