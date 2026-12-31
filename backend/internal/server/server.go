package server

import (
	"log/slog"

	"github.com/alexedwards/scs/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	pool     *pgxpool.Pool
	logger   *slog.Logger
	sessions *scs.SessionManager
}

func New(pool *pgxpool.Pool, logger *slog.Logger, sessions *scs.SessionManager) *Server {
	return &Server{
		pool:     pool,
		logger:   logger,
		sessions: sessions,
	}
}
