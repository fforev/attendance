package api

import (
	"context"
	"errors"

	"github.com/fforev/attendance/backend/internal/attendance"
	"github.com/fforev/attendance/backend/internal/auth"
	"github.com/fforev/attendance/backend/internal/employee"
)

type Handlers struct {
	attendance *attendance.Service
}

func NewHandlers(attendanceService *attendance.Service) *Handlers {
	return &Handlers{attendance: attendanceService}
}

func currentEmployee(ctx context.Context) (employee.Employee, error) {
	e, ok := auth.EmployeeFromContext(ctx)
	if !ok {
		return employee.Employee{}, errors.New("missing employee in request context")
	}

	return e, nil
}
