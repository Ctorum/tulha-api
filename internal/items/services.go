package items

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
	"tulha-api/internal/infra"
)

func UpsertItemService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixItem); err != nil {
		infra.BadRequest(c, err)
		return
	}
	var in ItemInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if in.ID != "" && in.ID != id {
		infra.BadRequest(c, errors.New("id do corpo difere do id do path"))
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}
	item := Item{
		TypeIDMixin: infra.TypeIDMixin{ID: id},
		Name:        in.Name, Place: in.Place, Section: in.Section,
		Qty: Round2(in.Qty), Unit: in.Unit, Min: Round2(in.Min), Expires: in.Expires,
	}
	err := infra.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "place", "section", "qty", "unit", "min", "expires", "updated_at"}),
	}).Create(&item).Error
	if err == nil {
		err = infra.DB.First(&item, "id = ?", id).Error
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save item", err)
		return
	}
	infra.OK(c, http.StatusOK, "Item saved successfully", item)
}

func DeleteItemService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixItem); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := infra.DB.Delete(&Item{}, "id = ?", id).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to delete item", err)
		return
	}
	infra.OK(c, http.StatusOK, "Item deleted", nil)
}
