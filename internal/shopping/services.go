package shopping

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
	"tulha-api/internal/infra"
	"tulha-api/internal/items"
)

func UpsertListEntryService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixList); err != nil {
		infra.BadRequest(c, err)
		return
	}
	var in ListEntryInput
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
	entry := ListEntry{
		TypeIDMixin: infra.TypeIDMixin{ID: id},
		Name:        in.Name, Section: in.Section, ItemID: in.ItemID,
		Qty: items.Round2(in.Qty), Checked: in.Checked, Expires: in.Expires,
	}
	err := infra.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "section", "item_id", "qty", "checked", "expires", "updated_at"}),
	}).Create(&entry).Error
	if err == nil {
		err = infra.DB.First(&entry, "id = ?", id).Error
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save list entry", err)
		return
	}
	infra.OK(c, http.StatusOK, "List entry saved successfully", entry)
}

func DeleteListEntryService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixList); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := infra.DB.Delete(&ListEntry{}, "id = ?", id).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to delete list entry", err)
		return
	}
	infra.OK(c, http.StatusOK, "List entry deleted", nil)
}
