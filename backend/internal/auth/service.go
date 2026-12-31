package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/fforev/attendance/backend/internal/database/db"
)

var ErrAccessDenied = errors.New("access denied")

type Service struct {
	lookupEmployee func(context.Context, string) (db.Employee, error)
}

func NewService(queries *db.Queries) *Service {
	return &Service{lookupEmployee: queries.GetEmployeeByKeycloakSub}
}

func (s *Service) Authenticate(ctx context.Context, subject string) (uuid.UUID, error) {
	employee, err := s.lookupEmployee(ctx, subject)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrAccessDenied
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("get employee by subject: %w", err)
	}

	if !employee.IsActive {
		return uuid.Nil, ErrAccessDenied
	}

	return employee.ID, nil
}
