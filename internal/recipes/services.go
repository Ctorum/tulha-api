package recipes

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

func UpsertRecipeService(c *gin.Context) {
	householdID := c.GetString(auth.CtxHouseholdID)
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixRecipe); err != nil {
		infra.BadRequest(c, err)
		return
	}
	var in RecipeInput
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

	ingredients := make(Ingredients, len(in.Ingredients))
	for idx, ing := range in.Ingredients {
		if ing.ItemID != nil {
			var count int64
			infra.DB.Model(&items.Item{}).Where("id = ? AND household_id = ?", *ing.ItemID, householdID).Count(&count)
			if count == 0 {
				infra.BadRequest(c, errors.New("item_id do ingrediente não pertence a esta tulha"))
				return
			}
		}
		ingredients[idx] = Ingredient{Name: ing.Name, Qty: items.Round2(ing.Qty), Unit: ing.Unit, ItemID: ing.ItemID}
	}

	recipe := Recipe{
		TypeIDMixin:  infra.TypeIDMixin{ID: id},
		HouseholdID:  householdID,
		Name:         in.Name,
		Servings:     in.Servings,
		Instructions: in.Instructions,
		Ingredients:  ingredients,
	}

	err := infra.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "servings", "instructions", "ingredients", "updated_at"}),
		Where:     clause.Where{Exprs: []clause.Expression{clause.Eq{Column: clause.Column{Table: "recipes", Name: "household_id"}, Value: householdID}}},
	}).Create(&recipe).Error
	if err == nil {
		err = infra.DB.First(&recipe, "id = ? AND household_id = ?", id, householdID).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		infra.Fail(c, http.StatusConflict, "Este id já pertence a outra tulha", nil)
		return
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save recipe", err)
		return
	}
	infra.OK(c, http.StatusOK, "Recipe saved successfully", recipe)
}

func DeleteRecipeService(c *gin.Context) {
	householdID := c.GetString(auth.CtxHouseholdID)
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixRecipe); err != nil {
		infra.BadRequest(c, err)
		return
	}
	res := infra.DB.Where("household_id = ?", householdID).Delete(&Recipe{}, "id = ?", id)
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to delete recipe", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "Recipe not found", nil)
		return
	}
	infra.OK(c, http.StatusOK, "Recipe deleted", nil)
}
