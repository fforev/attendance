package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/fforev/attendance/backend/internal/database/db"
	"github.com/fforev/attendance/backend/internal/employee"
)

var ErrAccessDenied = errors.New("access denied")

type employeeQueries interface {
	GetEmployeeByID(ctx context.Context, id uuid.UUID) (db.Employee, error)
	GetEmployeeByKeycloakSub(ctx context.Context, subject string) (db.Employee, error)
}

type Service struct {
	queries employeeQueries
}

func NewService(queries employeeQueries) *Service {
	return &Service{queries: queries}
}

func (s *Service) Authenticate(ctx context.Context, subject string) (uuid.UUID, error) {
	row, err := s.queries.GetEmployeeByKeycloakSub(ctx, subject)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrAccessDenied
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("get employee by subject: %w", err)
	}

	if !row.IsActive {
		return uuid.Nil, ErrAccessDenied
	}

	return row.ID, nil
}

func (s *Service) CurrentEmployee(ctx context.Context, id uuid.UUID) (employee.Employee, error) {
	row, err := s.queries.GetEmployeeByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return employee.Employee{}, ErrAccessDenied
	}
	if err != nil {
		return employee.Employee{}, fmt.Errorf("get employee by ID: %w", err)
	}

	if !row.IsActive {
		return employee.Employee{}, ErrAccessDenied
	}

	return employee.FromDB(row), nil
}
