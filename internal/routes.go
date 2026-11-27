package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"tulha-api/internal/events"
	"tulha-api/internal/infra"
	"tulha-api/internal/items"
	"tulha-api/internal/shopping"
)

func SetupRoutes(r *gin.RouterGroup) {
	items.ItemRoutes(r.Group("/items"))
	shopping.ListRoutes(r.Group("/list"))
	events.EventRoutes(r.Group("/events"))
	events.ConsumptionRoutes(r.Group("/consumption"))

	r.GET("/state", GetStateService)
	r.GET("/health", getHealth)
}

func Migrate() {
	if err := infra.DB.AutoMigrate(&items.Item{}, &shopping.ListEntry{}, &events.Event{}); err != nil {
		panic(err)
	}
	// AutoMigrate cria o índice declarado na tag (idx_events_occurred_at).
}

func GetStateService(c *gin.Context) {
	its := []items.Item{}
	list := []shopping.ListEntry{}
	if err := infra.DB.Order("name asc").Find(&its).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve state", err)
		return
	}
	if err := infra.DB.Order("created_at asc").Find(&list).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve state", err)
		return
	}
	infra.OK(c, http.StatusOK, "State retrieved successfully", gin.H{"items": its, "list": list})
}

func getHealth(c *gin.Context) {
	if err := infra.DBInterface.Ping(); err != nil {
		infra.Fail(c, http.StatusServiceUnavailable, "Database unreachable", err)
		return
	}
	infra.OK(c, http.StatusOK, "Service healthy", gin.H{"version": "0.0.1"})
}
