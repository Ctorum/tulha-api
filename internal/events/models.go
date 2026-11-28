package events

import (
	"time"

	"tulha-api/internal/auth"
	"tulha-api/internal/infra"
)

type Event struct {
	infra.TypeIDMixin
	HouseholdID string         `json:"-" gorm:"not null;index"`
	Household   auth.Household `json:"-" gorm:"foreignKey:HouseholdID;references:ID;constraint:OnDelete:CASCADE"`
	ItemID      *string        `json:"item_id" gorm:"type:text"`
	Name        string         `json:"name" gorm:"not null"`
	Section     string         `json:"section" gorm:"not null"`
	Unit        string         `json:"unit" gorm:"not null;default:''"`
	Kind        string         `json:"kind" gorm:"not null"`
	Amount      float64        `json:"amount" gorm:"type:numeric(10,2);not null"`
	OccurredAt  time.Time      `json:"occurred_at" gorm:"not null;index:idx_events_occurred_at"`
}

func (Event) TableName() string { return "events" }
