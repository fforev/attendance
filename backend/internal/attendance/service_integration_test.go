//go:build integration

package attendance_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fforev/attendance/backend/internal/attendance"
	"github.com/fforev/attendance/backend/internal/database/db"
	"github.com/fforev/attendance/backend/internal/testutil"
)

func assertConcurrentOperation(t *testing.T, operation func() error, wantErr error) {
	t.Helper()

	start := make(chan struct{})
	results := make(chan error, 2)

	for range 2 {
		go func() {
			<-start
			results <- operation()
		}()
	}

	close(start)

	var succeeded, rejected int

	for range 2 {
		err := <-results

		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, wantErr):
			rejected++
		default:
			t.Errorf("unexpected error: %v", err)
		}
	}

	if succeeded != 1 || rejected != 1 {
		t.Fatalf("succeeded = %d, rejected = %d, want 1 each", succeeded, rejected)
	}
}

func TestAttendance(t *testing.T) {
	pool := testutil.NewPostgres(t)
	service := attendance.NewService(db.New(pool))

	t.Run("attendance lifecycle", func(t *testing.T) {
		ctx := t.Context()
		employeeID := createEmployee(t, pool)

		current, err := service.CurrentEntry(ctx, employeeID)
		if err != nil {
			t.Fatal(err)
		}
		if current != nil {
			t.Fatal("expected no open entry")
		}

		entry, err := service.ClockIn(ctx, employeeID)
		if err != nil {
			t.Fatal(err)
		}

		current, err = service.CurrentEntry(ctx, employeeID)
		if err != nil {
			t.Fatal(err)
		}
		if current == nil || current.ID != entry.ID {
			t.Fatal("expected current entry to match clock-in")
		}

		completed, err := service.ClockOut(ctx, employeeID)
		if err != nil {
			t.Fatal(err)
		}
		if completed.ID != entry.ID || completed.ClockOutAt == nil {
			t.Fatal("expected clock-out to complete the same entry")
		}

		next, err := service.ClockIn(ctx, employeeID)
		if err != nil {
			t.Fatal(err)
		}
		if next.ID == entry.ID {
			t.Fatal("expected a new attendance entry")
		}
	})

	t.Run("concurrent clock-in", func(t *testing.T) {
		ctx := t.Context()
		employeeID := createEmployee(t, pool)

		assertConcurrentOperation(t, func() error {
			_, err := service.ClockIn(ctx, employeeID)
			return err
		}, attendance.ErrAlreadyClockedIn)
	})

	t.Run("concurrent clock-out", func(t *testing.T) {
		ctx := t.Context()
		employeeID := createEmployee(t, pool)

		if _, err := service.ClockIn(ctx, employeeID); err != nil {
			t.Fatal(err)
		}

		assertConcurrentOperation(t, func() error {
			_, err := service.ClockOut(ctx, employeeID)
			return err
		}, attendance.ErrNotClockedIn)
	})
}

func createEmployee(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()

	id := uuid.New()

	_, err := pool.Exec(t.Context(), `
        INSERT INTO employees (
            id, keycloak_sub, username, email, full_name, role
        )
        VALUES ($1, $2, $3, $4, 'Test Staff', 'staff')
    `, id, id.String(), id.String(), id.String()+"@example.com")
	if err != nil {
		t.Fatal(err)
	}

	return id
}
