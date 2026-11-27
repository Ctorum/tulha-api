package events

import (
	"errors"
	"strings"
	"time"

	"tulha-api/internal/infra"
	"tulha-api/internal/items"
)

type EventInput struct {
	ID         string     `json:"id"`
	ItemID     *string    `json:"item_id"`
	Name       string     `json:"name"`
	Section    string     `json:"section"`
	Unit       string     `json:"unit"`
	Kind       string     `json:"kind"`
	Amount     float64    `json:"amount"`
	OccurredAt *time.Time `json:"occurred_at"`
}

func (in *EventInput) Validate() error {
	if err := infra.ValidateTypeID(in.ID, infra.PrefixEvent); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		return errors.New("name não pode ser vazio")
	case !items.ValidSection(in.Section):
		return errors.New("section inválida")
	case in.Kind != KindUsed && in.Kind != KindDiscarded:
		return errors.New("kind deve ser used ou discarded")
	case in.Amount < 0:
		return errors.New("amount deve ser >= 0")
	}
	if in.ItemID != nil {
		if err := infra.ValidateTypeID(*in.ItemID, infra.PrefixItem); err != nil {
			return errors.New("item_id: " + err.Error())
		}
	}
	return nil
}

type BucketOut struct {
	Start     string `json:"start"`
	End       string `json:"end"` // inclusivo
	Used      int    `json:"used"`
	Discarded int    `json:"discarded"`
}

type TopOut struct {
	Name            string  `json:"name"`
	Section         string  `json:"section"`
	Unit            string  `json:"unit"`
	UsedCount       int     `json:"used_count"`
	DiscardedCount  int     `json:"discarded_count"`
	UsedAmount      float64 `json:"used_amount"`
	DiscardedAmount float64 `json:"discarded_amount"`
}

type TotalsOut struct {
	Used      int `json:"used"`
	Discarded int `json:"discarded"`
}

type ConsumptionOut struct {
	Period  string      `json:"period"`
	Buckets []BucketOut `json:"buckets"`
	Top     []TopOut    `json:"top"`
	Totals  TotalsOut   `json:"totals"`
}
