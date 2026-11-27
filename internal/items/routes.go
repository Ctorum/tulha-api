package items

import "github.com/gin-gonic/gin"

func ItemRoutes(r *gin.RouterGroup) {
	r.PUT("/:id", UpsertItemService)
	r.DELETE("/:id", DeleteItemService)
}
