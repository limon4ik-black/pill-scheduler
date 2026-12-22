package model

import "time"

type Schedule struct {
	ID            int64
	UserID        string
	DrugName      string
	PeriodMinutes int
	PeriodDays    *int
	StartDate     time.Time
}
