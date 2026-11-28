package items

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"tulha-api/internal/auth"
	"tulha-api/internal/infra"
)

func UpsertItemService(c *gin.Context) {
	householdID := c.GetString(auth.CtxHouseholdID)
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
		HouseholdID: householdID,
		Name:        in.Name, Place: in.Place, Section: in.Section,
		Qty: Round2(in.Qty), Unit: in.Unit, Min: Round2(in.Min), Expires: in.Expires,
	}
	// O WHERE no DO UPDATE impede que um id colidindo com o de outra tulha
	// sobrescreva o item dela: se o conflito for de outra tulha, a
	// atualização simplesmente não acontece (0 linhas afetadas).
	err := infra.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "place", "section", "qty", "unit", "min", "expires", "updated_at"}),
		Where:     clause.Where{Exprs: []clause.Expression{clause.Eq{Column: clause.Column{Table: "items", Name: "household_id"}, Value: householdID}}},
	}).Create(&item).Error
	if err == nil {
		err = infra.DB.First(&item, "id = ? AND household_id = ?", id, householdID).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		infra.Fail(c, http.StatusConflict, "Este id já pertence a outra tulha", nil)
		return
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save item", err)
		return
	}
	infra.OK(c, http.StatusOK, "Item saved successfully", item)
}

func DeleteItemService(c *gin.Context) {
	householdID := c.GetString(auth.CtxHouseholdID)
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixItem); err != nil {
		infra.BadRequest(c, err)
		return
	}
	res := infra.DB.Where("household_id = ?", householdID).Delete(&Item{}, "id = ?", id)
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to delete item", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "Item not found", nil)
		return
	}
	infra.OK(c, http.StatusOK, "Item deleted", nil)
}
