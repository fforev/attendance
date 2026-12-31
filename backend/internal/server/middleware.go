package server

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/fforev/attendance/backend/internal/auth"
)

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		id := s.sessions.GetString(ctx, "employee_id")
		if id == "" {
			s.unauthorized(w)
			return
		}

		employeeID, err := uuid.Parse(id)
		if err != nil {
			s.logger.ErrorContext(ctx, "invalid employee ID in session", "error", err)
			s.internalError(w)
			return
		}

		e, err := s.authService.CurrentEmployee(ctx, employeeID)
		if errors.Is(err, auth.ErrAccessDenied) {
			if err := s.sessions.Destroy(ctx); err != nil {
				s.logger.ErrorContext(ctx, "destroy session", "error", err)
				s.internalError(w)
				return
			}

			s.unauthorized(w)
			return
		}
		if err != nil {
			s.logger.ErrorContext(ctx, "get current employee", "error", err)
			s.internalError(w)
			return
		}

		ctx = auth.WithEmployee(ctx, e)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
