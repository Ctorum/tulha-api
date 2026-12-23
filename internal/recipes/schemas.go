package recipes

import (
	"errors"
	"strings"

	"tulha-api/internal/infra"
)

type IngredientInput struct {
	Name   string  `json:"name"`
	Qty    float64 `json:"qty"`
	Unit   string  `json:"unit"`
	ItemID *string `json:"item_id"`
}

type RecipeInput struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Servings     int               `json:"servings"`
	Instructions string            `json:"instructions"`
	Ingredients  []IngredientInput `json:"ingredients"`
}

func (in *RecipeInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		return errors.New("name não pode ser vazio")
	case in.Servings < 1:
		return errors.New("servings deve ser >= 1")
	case len(in.Ingredients) == 0:
		return errors.New("a receita precisa de pelo menos um ingrediente")
	}
	for idx := range in.Ingredients {
		ing := &in.Ingredients[idx]
		ing.Name = strings.TrimSpace(ing.Name)
		switch {
		case ing.Name == "":
			return errors.New("ingrediente sem nome")
		case ing.Qty < 0:
			return errors.New("qty do ingrediente deve ser >= 0")
		}
		if ing.ItemID != nil {
			if err := infra.ValidateTypeID(*ing.ItemID, infra.PrefixItem); err != nil {
				return errors.New("item_id do ingrediente: " + err.Error())
			}
		}
	}
	return nil
}
