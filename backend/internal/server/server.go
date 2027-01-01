package server

import (
	"log/slog"

	"github.com/alexedwards/scs/v2"
	"github.com/fforev/attendance/backend/internal/api"
	"github.com/fforev/attendance/backend/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	pool        *pgxpool.Pool
	logger      *slog.Logger
	sessions    *scs.SessionManager
	auth        *auth.Handler
	authService *auth.Service
	apiHandlers *api.Handlers
}

func New(
	pool *pgxpool.Pool,
	logger *slog.Logger,
	sessions *scs.SessionManager,
	authHandler *auth.Handler,
	authService *auth.Service,
	apiHandlers *api.Handlers,
) *Server {
	return &Server{
		pool:        pool,
		logger:      logger,
		sessions:    sessions,
		auth:        authHandler,
		authService: authService,
		apiHandlers: apiHandlers,
	}
}
