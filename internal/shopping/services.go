package shopping

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"tulha-api/internal/auth"
	"tulha-api/internal/infra"
	"tulha-api/internal/items"
)

func UpsertListEntryService(c *gin.Context) {
	householdID := c.GetString(auth.CtxHouseholdID)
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
	if in.ItemID != nil {
		var count int64
		infra.DB.Model(&items.Item{}).Where("id = ? AND household_id = ?", *in.ItemID, householdID).Count(&count)
		if count == 0 {
			infra.BadRequest(c, errors.New("item_id não pertence a esta tulha"))
			return
		}
	}
	entry := ListEntry{
		TypeIDMixin: infra.TypeIDMixin{ID: id},
		HouseholdID: householdID,
		Name:        in.Name, Section: in.Section, ItemID: in.ItemID,
		Qty: items.Round2(in.Qty), Checked: in.Checked, Expires: in.Expires,
	}
	err := infra.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "section", "item_id", "qty", "checked", "expires", "updated_at"}),
		Where:     clause.Where{Exprs: []clause.Expression{clause.Eq{Column: clause.Column{Table: "list_entries", Name: "household_id"}, Value: householdID}}},
	}).Create(&entry).Error
	if err == nil {
		err = infra.DB.First(&entry, "id = ? AND household_id = ?", id, householdID).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		infra.Fail(c, http.StatusConflict, "Este id já pertence a outra tulha", nil)
		return
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save list entry", err)
		return
	}
	infra.OK(c, http.StatusOK, "List entry saved successfully", entry)
}

func DeleteListEntryService(c *gin.Context) {
	householdID := c.GetString(auth.CtxHouseholdID)
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixList); err != nil {
		infra.BadRequest(c, err)
		return
	}
	res := infra.DB.Where("household_id = ?", householdID).Delete(&ListEntry{}, "id = ?", id)
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to delete list entry", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "List entry not found", nil)
		return
	}
	infra.OK(c, http.StatusOK, "List entry deleted", nil)
}
