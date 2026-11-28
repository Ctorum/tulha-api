package items

import (
	"tulha-api/internal/auth"
	"tulha-api/internal/infra"
)

type Item struct {
	infra.TypeIDMixin
	HouseholdID string         `json:"-" gorm:"not null;index"`
	Household   auth.Household `json:"-" gorm:"foreignKey:HouseholdID;references:ID;constraint:OnDelete:CASCADE"`
	Name        string         `json:"name" gorm:"not null"`
	Place       string         `json:"place" gorm:"not null"`
	Section     string         `json:"section" gorm:"not null"`
	Qty         float64        `json:"qty" gorm:"type:numeric(10,2);not null;default:0"`
	Unit        string         `json:"unit" gorm:"not null;default:''"`
	Min         float64        `json:"min" gorm:"type:numeric(10,2);not null;default:0"`
	Expires     *string        `json:"expires" gorm:"type:text"` // "YYYY-MM-DD"
	infra.TimestampMixin
}

func (Item) TableName() string { return "items" }
