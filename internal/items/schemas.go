package items

import (
	"errors"
	"math"
	"strings"
	"time"
)

type ItemInput struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Place   string  `json:"place"`
	Section string  `json:"section"`
	Qty     float64 `json:"qty"`
	Unit    string  `json:"unit"`
	Min     float64 `json:"min"`
	Expires *string `json:"expires"`
}

// Round2 arredonda para 2 casas decimais.
func Round2(v float64) float64 { return math.Round(v*100) / 100 }

// ValidExpires aceita nil ou uma data "YYYY-MM-DD" válida.
func ValidExpires(e *string) error {
	if e == nil {
		return nil
	}
	if _, err := time.Parse("2006-01-02", *e); err != nil {
		return errors.New("expires deve ser YYYY-MM-DD ou null")
	}
	return nil
}

func (in *ItemInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		return errors.New("name não pode ser vazio")
	case !ValidPlace(in.Place):
		return errors.New("place inválido")
	case !ValidSection(in.Section):
		return errors.New("section inválida")
	case in.Qty < 0 || in.Min < 0:
		return errors.New("qty e min devem ser >= 0")
	}
	return ValidExpires(in.Expires)
}
