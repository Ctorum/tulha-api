package shopping

import (
	"errors"
	"strings"

	"tulha-api/internal/infra"
	"tulha-api/internal/items"
)

type ListEntryInput struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Section string  `json:"section"`
	ItemID  *string `json:"item_id"`
	Qty     float64 `json:"qty"`
	Checked bool    `json:"checked"`
	Expires *string `json:"expires"`
}

func (in *ListEntryInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		return errors.New("name não pode ser vazio")
	case !items.ValidSection(in.Section):
		return errors.New("section inválida")
	case in.Qty < 0:
		return errors.New("qty deve ser >= 0")
	}
	if in.ItemID != nil {
		if err := infra.ValidateTypeID(*in.ItemID, infra.PrefixItem); err != nil {
			return errors.New("item_id: " + err.Error())
		}
	}
	return items.ValidExpires(in.Expires)
}
