package server

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func New(pool *pgxpool.Pool, logger *slog.Logger) *Server {
	return &Server{
		pool:   pool,
		logger: logger,
	}
}
