package api

import (
	"log"
	"math/rand"
	"os"
	"time"

	"go.jetify.com/typeid/v2"
	"gorm.io/gorm"
	"tulha-api/internal/events"
	"tulha-api/internal/infra"
	"tulha-api/internal/items"
	"tulha-api/internal/shopping"
)

type seedItem struct {
	name, place, section, unit string
	qty, min                   float64
	days                       *int // dias até vencer (relativo a hoje)
}

func d(n int) *int { return &n }

var demoItems = []seedItem{
	{"Arroz", "armario", "Mercearia", "pct", 2, 1, nil},
	{"Feijão carioca", "armario", "Mercearia", "pct", 1, 1, nil},
	{"Café", "armario", "Mercearia", "pct", 0, 1, nil},
	{"Azeite", "armario", "Mercearia", "garrafa", 1, 0, d(120)},
	{"Macarrão", "armario", "Mercearia", "pct", 3, 1, nil},
	{"Molho de tomate", "armario", "Mercearia", "cx", 4, 2, d(60)},
	{"Aveia", "armario", "Mercearia", "pct", 1, 0, d(5)},
	{"Leite integral", "geladeira", "Laticínios", "L", 3, 2, d(4)},
	{"Iogurte natural", "geladeira", "Laticínios", "pote", 2, 0, d(1)},
	{"Queijo minas", "geladeira", "Laticínios", "un", 1, 0, d(0)},
	{"Ovos", "geladeira", "Carnes e ovos", "un", 8, 6, d(12)},
	{"Alface", "geladeira", "Hortifrúti", "un", 1, 0, d(-1)},
	{"Manteiga", "geladeira", "Laticínios", "pote", 1, 0, d(25)},
	{"Peito de frango", "freezer", "Carnes e ovos", "kg", 2, 1, d(40)},
	{"Pão de queijo", "freezer", "Congelados", "pct", 1, 0, d(90)},
	{"Polpa de maracujá", "freezer", "Congelados", "pct", 0, 2, nil},
}

func newID(prefix string) string { return typeid.MustGenerate(prefix).String() }

// SeedDemo insere a casa de exemplo se SEED_DEMO=true e não há itens.
func SeedDemo() {
	if os.Getenv("SEED_DEMO") != "true" {
		return
	}
	var n int64
	if err := infra.DB.Model(&items.Item{}).Count(&n).Error; err != nil || n > 0 {
		return
	}
	loc := events.Tz()
	now := time.Now().In(loc)
	rng := rand.New(rand.NewSource(42))

	var its []items.Item
	var list []shopping.ListEntry
	for _, s := range demoItems {
		it := items.Item{
			TypeIDMixin: infra.TypeIDMixin{ID: newID(infra.PrefixItem)},
			Name:        s.name, Place: s.place, Section: s.section, Unit: s.unit, Qty: s.qty, Min: s.min,
		}
		if s.days != nil {
			e := now.AddDate(0, 0, *s.days).Format("2006-01-02")
			it.Expires = &e
		}
		its = append(its, it)
		if s.min > 0 && s.qty <= s.min {
			id := it.ID
			list = append(list, shopping.ListEntry{
				TypeIDMixin: infra.TypeIDMixin{ID: newID(infra.PrefixList)},
				Name:        s.name, Section: s.section, ItemID: &id, Qty: 1,
			})
		}
	}
	list = append(list, shopping.ListEntry{
		TypeIDMixin: infra.TypeIDMixin{ID: newID(infra.PrefixList)},
		Name:        "Bananas", Section: "Hortifrúti", Qty: 1,
	})

	// ~10 semanas de histórico (a semana atual vai até agora).
	var evs []events.Event
	// descartes saem mais de Hortifrúti/Laticínios: esses itens entram duas vezes no pool.
	var wasteCandidates []items.Item
	for _, it := range its {
		wasteCandidates = append(wasteCandidates, it)
		if it.Section == "Hortifrúti" || it.Section == "Laticínios" {
			wasteCandidates = append(wasteCandidates, it, it)
		}
	}
	mkEvent := func(it items.Item, kind string, at time.Time, amount float64) events.Event {
		id := it.ID
		return events.Event{
			TypeIDMixin: infra.TypeIDMixin{ID: newID(infra.PrefixEvent)},
			ItemID:      &id, Name: it.Name, Section: it.Section, Unit: it.Unit,
			Kind: kind, Amount: amount, OccurredAt: at,
		}
	}
	monday := events.BuildBuckets(events.PeriodWeek, 1, now, loc)[0].Start
	cur, _ := time.ParseInLocation("2006-01-02", monday, loc)
	for w := 9; w >= 0; w-- {
		start := cur.AddDate(0, 0, -7*w)
		span := 7 * 24 * time.Hour
		if w == 0 {
			span = now.Sub(start)
		}
		at := func() time.Time { return start.Add(time.Duration(rng.Int63n(int64(span)))) }
		for i, k := 0, 15+rng.Intn(21); i < k; i++ {
			evs = append(evs, mkEvent(its[rng.Intn(len(its))], events.KindUsed, at(), float64(1+rng.Intn(2))))
		}
		for i, k := 0, rng.Intn(5); i < k; i++ {
			evs = append(evs, mkEvent(wasteCandidates[rng.Intn(len(wasteCandidates))], events.KindDiscarded, at(), 1))
		}
	}

	err := infra.DB.Transaction(func(tx *gorm.DB) error {
		for _, v := range []any{&its, &list, &evs} {
			if err := tx.Create(v).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("Seed failed: %v", err)
		return
	}
	log.Printf("Seed: %d items, %d list entries, %d events", len(its), len(list), len(evs))
}
