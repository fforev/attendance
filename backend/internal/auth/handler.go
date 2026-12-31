package auth

import "github.com/alexedwards/scs/v2"

type Handler struct {
	oidc     *OIDC
	sessions *scs.SessionManager
}

func NewHandler(oidc *OIDC, sessions *scs.SessionManager) *Handler {
	return &Handler{
		oidc:     oidc,
		sessions: sessions,
	}
}
