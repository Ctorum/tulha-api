package events

import (
	"testing"
	"time"
)

var brt = time.FixedZone("BRT", -3*3600)

func TestBuildBucketsWeek(t *testing.T) {
	// Quarta 2026-11-25 10:00 BRT -> semana de seg 2026-11-23.
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, brt)
	b := BuildBuckets(PeriodWeek, 3, now, brt)
	want := [][2]string{{"2026-11-09", "2026-11-15"}, {"2026-11-16", "2026-11-22"}, {"2026-11-23", "2026-11-29"}}
	for i, w := range want {
		if b[i].Start != w[0] || b[i].End != w[1] {
			t.Errorf("bucket %d = %v, quer %v", i, b[i], w)
		}
	}
}

func TestBuildBucketsWeekSundayAndTz(t *testing.T) {
	// Domingo 2026-11-29 22:00 BRT = segunda 01:00 UTC; ainda é a semana que começou em 23/11.
	now := time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC)
	b := BuildBuckets(PeriodWeek, 1, now, brt)
	if b[0].Start != "2026-11-23" || b[0].End != "2026-11-29" {
		t.Errorf("got %v", b[0])
	}
}

func TestBuildBucketsMonth(t *testing.T) {
	now := time.Date(2026, 2, 10, 12, 0, 0, 0, brt)
	b := BuildBuckets(PeriodMonth, 3, now, brt)
	want := [][2]string{{"2025-12-01", "2025-12-31"}, {"2026-01-01", "2026-01-31"}, {"2026-02-01", "2026-02-28"}}
	for i, w := range want {
		if b[i].Start != w[0] || b[i].End != w[1] {
			t.Errorf("bucket %d = %v, quer %v", i, b[i], w)
		}
	}
}

func TestAggregate(t *testing.T) {
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, brt)
	b := BuildBuckets(PeriodWeek, 3, now, brt) // 09/11 .. 29/11, bucket do meio vazio
	ev := func(name, kind string, at time.Time) Event {
		return Event{Name: name, Section: "Mercearia", Unit: "un", Kind: kind, Amount: 1, OccurredAt: at}
	}
	evs := []Event{
		ev("Arroz", KindUsed, time.Date(2026, 11, 10, 9, 0, 0, 0, brt)),
		ev("arroz", KindUsed, time.Date(2026, 11, 24, 9, 0, 0, 0, brt)),
		ev("Leite", KindDiscarded, time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC)), // dom 22h BRT, semana atual
		ev("Velho", KindUsed, time.Date(2026, 11, 8, 20, 0, 0, 0, brt)),           // fora do intervalo
	}
	b, top, tot := Aggregate(evs, b, brt)
	if b[0].Used != 1 || b[1].Used != 0 || b[1].Discarded != 0 || b[2].Used != 1 || b[2].Discarded != 1 {
		t.Errorf("buckets = %+v", b)
	}
	if tot.Used != 2 || tot.Discarded != 1 {
		t.Errorf("totals = %+v", tot)
	}
	if len(top) != 2 || top[0].UsedCount != 2 || top[0].UsedAmount != 2 {
		t.Errorf("top = %+v", top)
	}
}
