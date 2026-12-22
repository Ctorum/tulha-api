package recipes

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"tulha-api/internal/auth"
	"tulha-api/internal/infra"
)

type Ingredient struct {
	Name   string  `json:"name"`
	Qty    float64 `json:"qty"`
	Unit   string  `json:"unit"`
	ItemID *string `json:"item_id"`
}

type Ingredients []Ingredient

func (i Ingredients) Value() (driver.Value, error) {
	if i == nil {
		return "[]", nil
	}
	return json.Marshal(i)
}

func (i *Ingredients) Scan(v any) error {
	if v == nil {
		*i = Ingredients{}
		return nil
	}
	switch b := v.(type) {
	case []byte:
		return json.Unmarshal(b, i)
	case string:
		return json.Unmarshal([]byte(b), i)
	default:
		return fmt.Errorf("tipo inesperado para ingredients: %T", v)
	}
}

type Recipe struct {
	infra.TypeIDMixin
	HouseholdID  string         `json:"-" gorm:"not null;index"`
	Household    auth.Household `json:"-" gorm:"foreignKey:HouseholdID;references:ID;constraint:OnDelete:CASCADE"`
	Name         string         `json:"name" gorm:"not null"`
	Servings     int            `json:"servings" gorm:"not null;default:2"`
	Instructions string         `json:"instructions" gorm:"not null;default:''"`
	Ingredients  Ingredients    `json:"ingredients" gorm:"type:jsonb;not null;default:'[]'"`
	infra.TimestampMixin
}

func (Recipe) TableName() string { return "recipes" }
