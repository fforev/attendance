package auth

import "github.com/alexedwards/scs/v2"

type Handler struct {
	oidc     *OIDC
	sessions *scs.SessionManager
	service  *Service
}

func NewHandler(oidc *OIDC, sessions *scs.SessionManager, service *Service) *Handler {
	return &Handler{
		oidc:     oidc,
		sessions: sessions,
		service:  service,
	}
}
