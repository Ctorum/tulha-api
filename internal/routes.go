package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"tulha-api/internal/auth"
	"tulha-api/internal/events"
	"tulha-api/internal/infra"
	"tulha-api/internal/items"
	"tulha-api/internal/recipes"
	"tulha-api/internal/shopping"
)

func SetupRoutes(r *gin.RouterGroup) {
	auth.AuthRoutes(r.Group("/auth"))
	auth.TokenRoutes(r.Group("/auth/tokens"))
	auth.HouseholdRoutes(r.Group("/households"))

	data := r.Group("", auth.RequireAuth(), auth.RequireHousehold())
	items.ItemRoutes(data.Group("/items"))
	shopping.ListRoutes(data.Group("/list"))
	events.EventRoutes(data.Group("/events"))
	events.ConsumptionRoutes(data.Group("/consumption"))
	recipes.RecipeRoutes(data.Group("/recipes"))
	data.GET("/state", GetStateService)

	r.GET("/health", getHealth)
}

func Migrate() {

	if err := infra.DB.AutoMigrate(
		&auth.User{}, &auth.Household{}, &auth.Membership{}, &auth.ApiToken{},
		&items.Item{}, &shopping.ListEntry{}, &events.Event{}, &recipes.Recipe{},
	); err != nil {
		panic(err)
	}

}

func GetStateService(c *gin.Context) {
	householdID := c.GetString(auth.CtxHouseholdID)
	its := []items.Item{}
	list := []shopping.ListEntry{}
	rcs := []recipes.Recipe{}
	if err := infra.DB.Where("household_id = ?", householdID).Order("name asc").Find(&its).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve state", err)
		return
	}
	if err := infra.DB.Where("household_id = ?", householdID).Order("created_at asc").Find(&list).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve state", err)
		return
	}
	if err := infra.DB.Where("household_id = ?", householdID).Order("name asc").Find(&rcs).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve state", err)
		return
	}
	infra.OK(c, http.StatusOK, "State retrieved successfully", gin.H{"items": its, "list": list, "recipes": rcs})
}

func getHealth(c *gin.Context) {
	if err := infra.DBInterface.Ping(); err != nil {
		infra.Fail(c, http.StatusServiceUnavailable, "Database unreachable", err)
		return
	}
	infra.OK(c, http.StatusOK, "Service healthy", gin.H{"version": "0.0.1"})
}
