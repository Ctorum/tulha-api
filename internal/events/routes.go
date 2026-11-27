package events

import "github.com/gin-gonic/gin"

func EventRoutes(r *gin.RouterGroup) {
	r.POST("", CreateEventService)
	r.DELETE("/:id", DeleteEventService)
}

func ConsumptionRoutes(r *gin.RouterGroup) {
	r.GET("", GetConsumptionService)
}
