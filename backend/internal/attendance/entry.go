package attendance

import (
	"time"

	"github.com/google/uuid"

	"github.com/fforev/attendance/backend/internal/database/db"
)

type Entry struct {
	ID         uuid.UUID
	EmployeeID uuid.UUID
	ClockInAt  time.Time
	ClockOutAt *time.Time
}

func entryFromDB(row db.AttendanceEntry) Entry {
	return Entry{
		ID:         row.ID,
		EmployeeID: row.EmployeeID,
		ClockInAt:  row.ClockInAt,
		ClockOutAt: row.ClockOutAt,
	}
}
