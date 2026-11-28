package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"tulha-api/internal/auth"
	"tulha-api/internal/events"
	"tulha-api/internal/infra"
	"tulha-api/internal/items"
	"tulha-api/internal/shopping"
)

func SetupRoutes(r *gin.RouterGroup) {
	auth.AuthRoutes(r.Group("/auth"))
	auth.HouseholdRoutes(r.Group("/households"))

	// Toda rota de dados exige um token válido com tulha associada; cada
	// handler lê o household_id do contexto, nunca de entrada do cliente.
	data := r.Group("", auth.RequireAuth(), auth.RequireHousehold())
	items.ItemRoutes(data.Group("/items"))
	shopping.ListRoutes(data.Group("/list"))
	events.EventRoutes(data.Group("/events"))
	events.ConsumptionRoutes(data.Group("/consumption"))
	data.GET("/state", GetStateService)

	r.GET("/health", getHealth)
}

func Migrate() {
	// auth antes dos modelos de dados: items/list/events têm FK pra households.
	if err := infra.DB.AutoMigrate(
		&auth.User{}, &auth.Household{}, &auth.Membership{},
		&items.Item{}, &shopping.ListEntry{}, &events.Event{},
	); err != nil {
		panic(err)
	}
	// AutoMigrate cria o índice declarado na tag (idx_events_occurred_at).
}

func GetStateService(c *gin.Context) {
	householdID := c.GetString(auth.CtxHouseholdID)
	its := []items.Item{}
	list := []shopping.ListEntry{}
	if err := infra.DB.Where("household_id = ?", householdID).Order("name asc").Find(&its).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve state", err)
		return
	}
	if err := infra.DB.Where("household_id = ?", householdID).Order("created_at asc").Find(&list).Error; err != nil {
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
