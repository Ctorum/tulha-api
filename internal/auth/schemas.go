package auth

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

type RegisterInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (in *RegisterInput) Validate() error {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if _, err := mail.ParseAddress(in.Email); err != nil {
		return errors.New("email inválido")
	}
	if len(in.Password) < 8 {
		return errors.New("senha deve ter pelo menos 8 caracteres")
	}
	return nil
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateHouseholdInput struct {
	Name string `json:"name"`
}

func (in *CreateHouseholdInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return errors.New("name não pode ser vazio")
	}
	return nil
}

type JoinHouseholdInput struct {
	Code string `json:"code"`
}

func (in *JoinHouseholdInput) Validate() error {
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	if in.Code == "" {
		return errors.New("code não pode ser vazio")
	}
	return nil
}

type UserOut struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// HouseholdOut descreve a tulha atual do usuário. InviteCode só é
// preenchido para o dono (omitempty some com ele pros membros).
type HouseholdOut struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	InviteCode string `json:"invite_code,omitempty"`
}

type AuthOut struct {
	Token     string        `json:"token"`
	User      UserOut       `json:"user"`
	Household *HouseholdOut `json:"household"`
}

type MemberOut struct {
	UserID   string    `json:"user_id"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type HouseholdMeOut struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Role       string      `json:"role"`
	InviteCode string      `json:"invite_code,omitempty"`
	Members    []MemberOut `json:"members"`
}
