package auth

import "tulha-api/internal/infra"

// RoleOwner pode remover membros e excluir a tulha; RoleMember só mexe nos
// dados do dia a dia (itens, lista, eventos).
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

// Membership liga um usuário a uma tulha. UserID é uniqueIndex: um usuário
// só pode pertencer a uma tulha de cada vez.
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
