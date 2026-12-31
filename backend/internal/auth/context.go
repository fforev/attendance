package auth

import (
	"context"

	"github.com/fforev/attendance/backend/internal/employee"
)

type employeeKey struct{}

func WithEmployee(ctx context.Context, e employee.Employee) context.Context {
	return context.WithValue(ctx, employeeKey{}, e)
}

func EmployeeFromContext(ctx context.Context) (employee.Employee, bool) {
	e, ok := ctx.Value(employeeKey{}).(employee.Employee)
	return e, ok
}
