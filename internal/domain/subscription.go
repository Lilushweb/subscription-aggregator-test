package domain

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          int64      `json:"id" pg:"id,pk"`
	UserID      uuid.UUID  `json:"user_id" pg:"user_id"`
	ServiceName string     `json:"service_name" pg:"service_name"`
	Price       int        `json:"price" pg:"price"`
	StartDate   time.Time  `json:"start_date" pg:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty" pg:"end_date"`
}

func (Subscription) TableName() string {
	return "subscriptions"
}

// MonthYear — формат "MM-YYYY" для дат в API.
func FormatMonthYear(t time.Time) string {
	return t.Format("01-2006")
}

func ParseMonthYear(s string) (time.Time, error) {
	return time.Parse("01-2006", s)
}
