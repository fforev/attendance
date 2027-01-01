package server_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/fforev/attendance/backend/internal/api"
	"github.com/fforev/attendance/backend/internal/auth"
	"github.com/fforev/attendance/backend/internal/database/db"
	"github.com/fforev/attendance/backend/internal/server"
)

type fakeEmployeeQueries struct {
	employee db.Employee
}

func (q *fakeEmployeeQueries) GetEmployeeByID(
	_ context.Context,
	id uuid.UUID,
) (db.Employee, error) {
	if id != q.employee.ID {
		return db.Employee{}, pgx.ErrNoRows
	}

	return q.employee, nil
}

func (q *fakeEmployeeQueries) GetEmployeeByKeycloakSub(
	_ context.Context,
	_ string,
) (db.Employee, error) {
	panic("unexpected call to GetEmployeeByKeycloakSub")
}

func TestMeSessionLifecycle(t *testing.T) {
	employee := db.Employee{
		ID:       uuid.New(),
		Username: "staff",
		Email:    "staff@example.com",
		FullName: "Test Staff",
		Role:     "staff",
		IsActive: true,
	}

	queries := &fakeEmployeeQueries{employee: employee}
	service := auth.NewService(queries)
	sm := scs.New()

	handler := server.New(
		nil,
		slog.New(slog.DiscardHandler),
		sm,
		auth.NewHandler(nil, sm, service),
		service,
		api.NewHandlers(nil),
	).Routes("")

	getMe := func(token string, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: sm.Cookie.Name, Value: token})
		}

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != wantStatus {
			t.Fatalf("status = %d, want %d", rec.Code, wantStatus)
		}

		return rec
	}

	// Anonymous request.
	getMe("", http.StatusUnauthorized)

	// Authenticated employee.
	ctx, err := sm.Load(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}

	sm.Put(ctx, "employee_id", employee.ID.String())

	token, _, err := sm.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}

	rec := getMe(token, http.StatusOK)

	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"id":        employee.ID.String(),
		"username":  employee.Username,
		"email":     employee.Email,
		"full_name": employee.FullName,
		"role":      employee.Role,
	}

	if !maps.Equal(got, want) {
		t.Errorf("profile = %v, want %v", got, want)
	}

	// Deactivation invalidates the session on the next request.
	queries.employee.IsActive = false
	getMe(token, http.StatusUnauthorized)

	// Reactivation must not restore the invalidated session.
	queries.employee.IsActive = true
	getMe(token, http.StatusUnauthorized)
}
