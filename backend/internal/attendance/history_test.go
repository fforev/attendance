package attendance

import (
	"errors"
	"testing"
)

func TestMonthRangeInvalidMonth(t *testing.T) {
	for _, month := range []string{
		"",
		"2027-1",
		"2027-00",
		"2027-13",
		"2027-01-01",
	} {
		t.Run(month, func(t *testing.T) {
			_, _, err := monthRange(month)
			if !errors.Is(err, ErrInvalidMonth) {
				t.Fatalf("got %v, want ErrInvalidMonth", err)
			}
		})
	}
}
