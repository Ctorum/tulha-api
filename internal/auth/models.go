package auth

import "tulha-api/internal/infra"

const (
	RoleOwner  = "owner"
	RoleMember = "member"
)

type User struct {
	infra.TypeIDMixin
	Email        string `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash string `json:"-" gorm:"not null"`
	infra.TimestampMixin
}

func (User) TableName() string { return "users" }

type Household struct {
	infra.TypeIDMixin
	Name       string `json:"name" gorm:"not null"`
	InviteCode string `json:"invite_code,omitempty" gorm:"uniqueIndex;not null"`
	OwnerID    string `json:"-" gorm:"not null"`
	infra.TimestampMixin
}

func (Household) TableName() string { return "households" }

type Membership struct {
	infra.TypeIDMixin
	HouseholdID string    `json:"household_id" gorm:"not null;index"`
	Household   Household `json:"-" gorm:"foreignKey:HouseholdID;references:ID;constraint:OnDelete:CASCADE"`
	UserID      string    `json:"user_id" gorm:"not null;uniqueIndex"`
	User        User      `json:"-" gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Role        string    `json:"role" gorm:"not null"`
	infra.TimestampMixin
}

func (Membership) TableName() string { return "memberships" }
