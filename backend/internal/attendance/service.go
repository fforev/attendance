package attendance

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/fforev/attendance/backend/internal/database/db"
)

var (
	ErrAlreadyClockedIn = errors.New("already clocked in")
	ErrNotClockedIn     = errors.New("not clocked in")
)

type queries interface {
	ClockIn(ctx context.Context, employeeID uuid.UUID) (db.AttendanceEntry, error)
	ClockOut(ctx context.Context, employeeID uuid.UUID) (db.AttendanceEntry, error)
	GetOpenAttendanceEntry(ctx context.Context, employeeID uuid.UUID) (db.AttendanceEntry, error)
}

type Service struct {
	queries queries
}

func NewService(q queries) *Service {
	return &Service{queries: q}
}

func (s *Service) ClockIn(ctx context.Context, employeeID uuid.UUID) (Entry, error) {
	row, err := s.queries.ClockIn(ctx, employeeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, ErrAlreadyClockedIn
	}
	if err != nil {
		return Entry{}, fmt.Errorf("clock in: %w", err)
	}

	return entryFromDB(row), nil
}

func (s *Service) ClockOut(ctx context.Context, employeeID uuid.UUID) (Entry, error) {
	row, err := s.queries.ClockOut(ctx, employeeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, ErrNotClockedIn
	}
	if err != nil {
		return Entry{}, fmt.Errorf("clock out: %w", err)
	}

	return entryFromDB(row), nil
}

func (s *Service) CurrentEntry(ctx context.Context, employeeID uuid.UUID) (*Entry, error) {
	row, err := s.queries.GetOpenAttendanceEntry(ctx, employeeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get current entry: %w", err)
	}

	entry := entryFromDB(row)
	return &entry, nil
}
