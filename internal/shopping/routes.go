package shopping

import "github.com/gin-gonic/gin"

func ListRoutes(r *gin.RouterGroup) {
	r.PUT("/:id", UpsertListEntryService)
	r.DELETE("/:id", DeleteListEntryService)
}
