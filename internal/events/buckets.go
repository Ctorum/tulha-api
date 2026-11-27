package events

import (
	"math"
	"sort"
	"strings"
	"time"
)

const dateFmt = "2006-01-02"

// Tz é o fuso das agregações.
func Tz() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("BRT", -3*3600)
	}
	return loc
}

// BuildBuckets devolve count buckets cronológicos (vazios) terminando no
// período que contém now. Semana começa na segunda; mês é o calendário.
// end é inclusivo (domingo / último dia do mês).
func BuildBuckets(period string, count int, now time.Time, loc *time.Location) []BucketOut {
	n := now.In(loc)
	var cur time.Time
	if period == PeriodMonth {
		cur = time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, loc)
	} else {
		off := (int(n.Weekday()) + 6) % 7
		cur = time.Date(n.Year(), n.Month(), n.Day()-off, 0, 0, 0, 0, loc)
	}
	out := make([]BucketOut, count)
	for i := count - 1; i >= 0; i-- {
		var end time.Time
		var prev time.Time
		if period == PeriodMonth {
			end = cur.AddDate(0, 1, -1)
			prev = cur.AddDate(0, -1, 0)
		} else {
			end = cur.AddDate(0, 0, 6)
			prev = cur.AddDate(0, 0, -7)
		}
		out[i] = BucketOut{Start: cur.Format(dateFmt), End: end.Format(dateFmt)}
		cur = prev
	}
	return out
}

// Aggregate preenche os buckets (contagem de eventos por data local) e monta
// o totals e o top 10 (por lower(name)+unit) apenas com eventos dentro do intervalo.
func Aggregate(evs []Event, buckets []BucketOut, loc *time.Location) ([]BucketOut, []TopOut, TotalsOut) {
	var totals TotalsOut
	top := map[string]*TopOut{}
	last := map[string]time.Time{}
	for _, e := range evs {
		d := e.OccurredAt.In(loc).Format(dateFmt)
		i := sort.Search(len(buckets), func(i int) bool { return buckets[i].End >= d })
		if i == len(buckets) || buckets[i].Start > d {
			continue
		}
		key := strings.ToLower(e.Name) + "\x00" + e.Unit
		t := top[key]
		if t == nil {
			t = &TopOut{Unit: e.Unit}
			top[key] = t
		}
		if e.OccurredAt.After(last[key]) { // nome/seção do evento mais recente
			last[key], t.Name, t.Section = e.OccurredAt, e.Name, e.Section
		}
		if e.Kind == KindUsed {
			buckets[i].Used++
			totals.Used++
			t.UsedCount++
			t.UsedAmount += e.Amount
		} else {
			buckets[i].Discarded++
			totals.Discarded++
			t.DiscardedCount++
			t.DiscardedAmount += e.Amount
		}
	}
	list := make([]TopOut, 0, len(top))
	for _, t := range top {
		t.UsedAmount = round2(t.UsedAmount)
		t.DiscardedAmount = round2(t.DiscardedAmount)
		list = append(list, *t)
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.UsedCount != b.UsedCount {
			return a.UsedCount > b.UsedCount
		}
		if a.DiscardedCount != b.DiscardedCount {
			return a.DiscardedCount > b.DiscardedCount
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.Unit < b.Unit
	})
	if len(list) > 10 {
		list = list[:10]
	}
	return buckets, list, totals
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
