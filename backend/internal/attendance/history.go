package attendance

import (
	"errors"
	"time"
)

var ErrInvalidMonth = errors.New("invalid month")

type MonthlyHistory struct {
	Month        string
	TotalSeconds int64
	Entries      []Entry
}

func monthRange(month string) (time.Time, time.Time, error) {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	start, err := time.ParseInLocation("2006-01", month, loc)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidMonth
	}

	return start, start.AddDate(0, 1, 0), nil
}
