package events

const (
	KindUsed      = "used"
	KindDiscarded = "discarded"
)

const (
	PeriodWeek  = "week"
	PeriodMonth = "month"
)

// Defaults e máximos de buckets por período.
var (
	DefaultCount = map[string]int{PeriodWeek: 8, PeriodMonth: 6}
	MaxCount     = map[string]int{PeriodWeek: 52, PeriodMonth: 24}
)
