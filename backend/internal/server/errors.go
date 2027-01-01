package server

import (
	"encoding/json"
	"net/http"

	"github.com/fforev/attendance/backend/internal/api"
)

func (s *Server) handleRequestError(
	w http.ResponseWriter,
	_ *http.Request,
	_ error,
) {
	s.writeError(w, http.StatusBadRequest, "invalid_request", "Invalid request.")
}

func (s *Server) handleResponseError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.ErrorContext(r.Context(), "handle API response", "error", err)
	s.internalError(w)
}

func (s *Server) writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(api.Error{
		Code:    code,
		Message: message,
	})
	if err != nil {
		s.logger.Error("write error response", "error", err)
	}
}

func (s *Server) unauthorized(w http.ResponseWriter) {
	s.writeError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required.")
}

func (s *Server) internalError(w http.ResponseWriter) {
	s.writeError(w, http.StatusInternalServerError, "internal_error", "Internal server error.")
}
