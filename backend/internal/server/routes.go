package server

import (
	"net/http"

	"github.com/fforev/attendance/backend/internal/api"
	"github.com/go-chi/chi/v5"
)

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		s.writeError(w, http.StatusForbidden, "csrf_failed", "Cross-origin request denied.")
	}))

	r.Use(csrf.Handler)

	r.Get("/health", s.health)
	r.Get("/ready", s.ready)

	r.Group(func(r chi.Router) {
		r.Use(s.sessions.LoadAndSave)

		r.Get("/auth/login", s.auth.Login)
		r.Get("/auth/callback", s.auth.Callback)
		r.Post("/auth/logout", s.auth.Logout)

		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)

			handler := api.NewStrictHandlerWithOptions(
				&api.Handlers{},
				nil,
				api.StrictHTTPServerOptions{
					ResponseErrorHandlerFunc: s.handleResponseError,
				},
			)

			api.HandlerFromMux(handler, r)
		})
	})

	return r
}
