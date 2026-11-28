package shopping

import (
	"tulha-api/internal/auth"
	"tulha-api/internal/infra"
)

type ListEntry struct {
	infra.TypeIDMixin
	HouseholdID string         `json:"-" gorm:"not null;index"`
	Household   auth.Household `json:"-" gorm:"foreignKey:HouseholdID;references:ID;constraint:OnDelete:CASCADE"`
	Name        string         `json:"name" gorm:"not null"`
	Section     string         `json:"section" gorm:"not null"`
	ItemID      *string        `json:"item_id" gorm:"type:text"`
	Qty         float64        `json:"qty" gorm:"type:numeric(10,2);not null;default:1"`
	Checked     bool           `json:"checked" gorm:"not null;default:false"`
	Expires     *string        `json:"expires" gorm:"type:text"`
	infra.TimestampMixin
}

func (ListEntry) TableName() string { return "list_entries" }
