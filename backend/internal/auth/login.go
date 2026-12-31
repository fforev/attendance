package auth

import (
	"crypto/rand"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	state := rand.Text()
	nonce := rand.Text()
	verifier := oauth2.GenerateVerifier()

	h.sessions.Put(ctx, "oidc_state", state)
	h.sessions.Put(ctx, "oidc_nonce", nonce)
	h.sessions.Put(ctx, "oidc_verifier", verifier)

	url := h.oidc.oauth.AuthCodeURL(
		state,
		oidc.Nonce(nonce),
		oauth2.S256ChallengeOption(verifier),
	)

	http.Redirect(w, r, url, http.StatusFound)
}
