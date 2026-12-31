package employee

import "github.com/fforev/attendance/backend/internal/database/db"

func FromDB(e db.Employee) Employee {
	return Employee{
		ID:       e.ID,
		Username: e.Username,
		Email:    e.Email,
		FullName: e.FullName,
		Role:     Role(e.Role),
		IsActive: e.IsActive,
	}
}
