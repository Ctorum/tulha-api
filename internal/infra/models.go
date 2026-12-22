package infra

import (
	"fmt"
	"time"

	"go.jetify.com/typeid/v2"
)

const (
	PrefixItem       = "item"
	PrefixList       = "list"
	PrefixEvent      = "evt"
	PrefixRecipe     = "recipe"
	PrefixUser       = "usr"
	PrefixHousehold  = "house"
	PrefixMembership = "mem"
	PrefixApiToken   = "tok"
)

type TimestampMixin struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TypeIDMixin struct {
	ID string `json:"id" gorm:"primaryKey;type:text"`
}

func ValidateTypeID(id, prefix string) error {
	tid, err := typeid.Parse(id)
	if err != nil {
		return fmt.Errorf("id inválido: %w", err)
	}
	if tid.Prefix() != prefix || !tid.HasSuffix() {
		return fmt.Errorf("id deve ser um TypeID com prefixo %q", prefix)
	}
	return nil
}
