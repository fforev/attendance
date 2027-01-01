package server_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fforev/attendance/backend/internal/api"
	"github.com/fforev/attendance/backend/internal/auth"
	"github.com/fforev/attendance/backend/internal/server"
)

func TestHealthEndpointsWhenDatabaseUnavailable(t *testing.T) {
	pool, err := pgxpool.New(t.Context(), "postgres://localhost/test")
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()

	handler := server.New(
		pool,
		slog.New(slog.DiscardHandler),
		scs.New(),
		&auth.Handler{},
		&auth.Service{},
		api.NewHandlers(nil),
	).Routes("")

	tests := []struct {
		path       string
		wantStatus int
	}{
		{"/health", http.StatusOK},
		{"/ready", http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("GET %s: got %d, want %d",
					tt.path, rec.Code, tt.wantStatus)
			}
		})
	}
}
