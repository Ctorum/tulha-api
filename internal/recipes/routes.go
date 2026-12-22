package recipes

import "github.com/gin-gonic/gin"

func RecipeRoutes(r *gin.RouterGroup) {
	r.PUT("/:id", UpsertRecipeService)
	r.DELETE("/:id", DeleteRecipeService)
}
