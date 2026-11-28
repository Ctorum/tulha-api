package infra

import (
	"fmt"
	"time"

	"go.jetify.com/typeid/v2"
)

// Prefixos de TypeID (os IDs de items/list/events são gerados no cliente;
// os de auth são gerados no servidor).
const (
	PrefixItem       = "item"
	PrefixList       = "list"
	PrefixEvent      = "evt"
	PrefixUser       = "usr"
	PrefixHousehold  = "house"
	PrefixMembership = "mem"
)

type TimestampMixin struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TypeIDMixin struct {
	ID string `json:"id" gorm:"primaryKey;type:text"`
}

// ValidateTypeID confere que id é um TypeID válido com o prefixo esperado.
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
