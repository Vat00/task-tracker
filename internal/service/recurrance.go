package service

import (
	"task-tracker/internal/model"
	"time"
)

type RecurrenceRule interface {
	OccursOn(date time.Time) bool
}

func NewRecurrenceRule(task model.Task) RecurrenceRule {
	switch task.RecurrenceType {
	case model.RecurrenceDaily:
		return &DailyRule{Interval: task.RecurrenceInterval, StartDate: task.RecurrenceStartDate}
	case model.RecurrenceMonthly:
		return &MonthlyRule{Day: task.RecurrenceMonthDay, StartDate: task.RecurrenceStartDate}
	case model.RecurrenceSpecificDates:
		return &SpecificDatesRule{Dates: parseDates(task.RecurrenceSpecificDates)}
	case model.RecurrenceEvenOdd:
		return &EvenOddRule{Even: task.RecurrenceEvenOdd == "even", StartDate: task.RecurrenceStartDate}
	default:
		return &NoneRule{}
	}
}

// NoneRule
type NoneRule struct{}

func (r NoneRule) OccursOn(date time.Time) bool { return false }

// DailyRule
type DailyRule struct {
	Interval  int
	StartDate *time.Time
}

func (r DailyRule) OccursOn(date time.Time) bool {
	if r.StartDate == nil {
		return true
	}
	start := r.StartDate.Truncate(24 * time.Hour)
	if date.Before(start) {
		return false
	}
	days := int(date.Sub(start).Hours() / 24)
	return days%r.Interval == 0
}

// MonthlyRule
type MonthlyRule struct {
	Day       int
	StartDate *time.Time
}

func (r MonthlyRule) OccursOn(date time.Time) bool {
	if date.Day() != r.Day {
		return false
	}
	if r.StartDate == nil {
		return true
	}
	start := *r.StartDate
	return !date.Before(start)
}

// SpecificDatesRule
type SpecificDatesRule struct {
	Dates map[string]bool // set of "YYYY-MM-DD"
}

func (r SpecificDatesRule) OccursOn(date time.Time) bool {
	return r.Dates[date.Format("2006-01-02")]
}

// EvenOddRule
type EvenOddRule struct {
	Even      bool
	StartDate *time.Time
}

func (r EvenOddRule) OccursOn(date time.Time) bool {
	isEven := date.Day()%2 == 0
	if (r.Even && !isEven) || (!r.Even && isEven) {
		return false
	}
	if r.StartDate == nil {
		return true
	}
	return !date.Before(*r.StartDate)
}

func parseDates(dates []string) map[string]bool {
	res := make(map[string]bool)
	for _, d := range dates {
		res[d] = true
	}
	return res
}

// GenerateDatesForPeriod генерирует все даты задачи в заданном периоде, учитывая start/end задачи
func GenerateDatesForPeriod(task model.Task, periodStart, periodEnd time.Time) []time.Time {
	rule := NewRecurrenceRule(task)
	if task.RecurrenceType == model.RecurrenceNone {
		return nil // обычные задачи без повторений обрабатываются отдельно
	}

	// определяем реальный диапазон с учетом start/end задачи
	start := periodStart
	if task.RecurrenceStartDate != nil && task.RecurrenceStartDate.After(periodStart) {
		start = *task.RecurrenceStartDate
	}
	end := periodEnd
	if task.RecurrenceEndDate != nil && task.RecurrenceEndDate.Before(periodEnd) {
		end = *task.RecurrenceEndDate
	}

	var dates []time.Time
	current := start
	for !current.After(end) {
		if rule.OccursOn(current) {
			dates = append(dates, current)
		}
		current = current.AddDate(0, 0, 1)
	}
	return dates
}
