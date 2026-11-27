package events

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
	"tulha-api/internal/infra"
	"tulha-api/internal/items"
)

func CreateEventService(c *gin.Context) {
	var in EventInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}
	at := time.Now()
	if in.OccurredAt != nil {
		at = *in.OccurredAt
	}
	ev := Event{
		TypeIDMixin: infra.TypeIDMixin{ID: in.ID},
		ItemID:      in.ItemID, Name: in.Name, Section: in.Section, Unit: in.Unit,
		Kind: in.Kind, Amount: items.Round2(in.Amount), OccurredAt: at,
	}
	// Idempotente pelo id: repetir o POST não duplica nem altera o evento.
	err := infra.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&ev).Error
	if err == nil {
		err = infra.DB.First(&ev, "id = ?", in.ID).Error
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save event", err)
		return
	}
	infra.OK(c, http.StatusCreated, "Event saved successfully", ev)
}

func DeleteEventService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixEvent); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := infra.DB.Delete(&Event{}, "id = ?", id).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to delete event", err)
		return
	}
	infra.OK(c, http.StatusOK, "Event deleted", nil)
}

func GetConsumptionService(c *gin.Context) {
	period := c.Query("period")
	if period != PeriodWeek && period != PeriodMonth {
		infra.BadRequest(c, errors.New("period deve ser week ou month"))
		return
	}
	count := DefaultCount[period]
	if q := c.Query("count"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 1 {
			infra.BadRequest(c, errors.New("count deve ser um inteiro >= 1"))
			return
		}
		count = min(n, MaxCount[period]) // acima do máximo, limita
	}

	loc := Tz()
	buckets := BuildBuckets(period, count, time.Now(), loc)
	from, _ := time.ParseInLocation(dateFmt, buckets[0].Start, loc)
	to, _ := time.ParseInLocation(dateFmt, buckets[len(buckets)-1].End, loc)

	evs := []Event{}
	if err := infra.DB.Where("occurred_at >= ? AND occurred_at < ?", from, to.AddDate(0, 0, 1)).Find(&evs).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve consumption", err)
		return
	}
	b, top, totals := Aggregate(evs, buckets, loc)
	infra.OK(c, http.StatusOK, "Consumption retrieved successfully", ConsumptionOut{Period: period, Buckets: b, Top: top, Totals: totals})
}
