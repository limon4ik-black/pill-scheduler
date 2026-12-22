package schedule

import (
	"time"

	"pill-scheduler/internal/model"
)

func DailyMinutes(periodMinutes int) []int {
	times := make([]int, 0)

	if periodMinutes <= 0 {
		return times
	}

	for minutes := 480; minutes <= 1320; minutes += periodMinutes {
		rounded := ((minutes + 14) / 15) * 15
		times = append(times, rounded)
	}

	return times
}

func IsActive(s model.Schedule, date time.Time) bool {
	loc := s.StartDate.Location()
	date = date.In(loc)

	start := time.Date(
		s.StartDate.Year(), s.StartDate.Month(), s.StartDate.Day(),
		0, 0, 0, 0, loc,
	)

	day := time.Date(
		date.Year(), date.Month(), date.Day(),
		0, 0, 0, 0, loc,
	)

	if day.Before(start) {
		return false
	}

	if s.PeriodDays == nil {
		return true
	}

	end := start.AddDate(0, 0, *s.PeriodDays)

	return day.Before(end)
}

func DailyTakings(s model.Schedule, date time.Time) []time.Time {
	takings := make([]time.Time, 0)

	if !IsActive(s, date) {
		return takings
	}

	loc := s.StartDate.Location()
	date = date.In(loc)

	for _, minutes := range DailyMinutes(s.PeriodMinutes) {
		taking := time.Date(
			date.Year(), date.Month(), date.Day(),
			minutes/60, minutes%60, 0, 0, loc,
		)

		takings = append(takings, taking)
	}

	return takings
}
