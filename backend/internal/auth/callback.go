package auth

import (
	"errors"
	"log/slog"
	"net/http"
)

func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()

	state := h.sessions.GetString(ctx, "oidc_state")
	if state == "" || state != query.Get("state") {
		http.Error(w, "invalid state", http.StatusBadRequest)
		return
	}

	h.sessions.Remove(ctx, "oidc_state")
	nonce := h.sessions.PopString(ctx, "oidc_nonce")
	verifier := h.sessions.PopString(ctx, "oidc_verifier")

	if providerError := query.Get("error"); providerError != "" {
		if providerError == "server_error" || providerError == "temporarily_unavailable" {
			slog.ErrorContext(ctx, "OIDC provider unavailable")
			http.Error(w, "login unavailable", http.StatusInternalServerError)
			return
		}
		http.Error(w, "login failed", http.StatusUnauthorized)
		return
	}

	code := query.Get("code")
	if code == "" || nonce == "" || verifier == "" {
		http.Error(w, "invalid login request", http.StatusBadRequest)
		return
	}

	identity, err := h.oidc.Exchange(ctx, code, verifier, nonce)
	if errors.Is(err, ErrInvalidIdentity) {
		http.Error(w, "login failed", http.StatusUnauthorized)
		return
	}
	if err != nil {
		// Provider errors can contain tokens or other sensitive response data.
		slog.ErrorContext(ctx, "OIDC exchange failed")
		http.Error(w, "login unavailable", http.StatusInternalServerError)
		return
	}

	employeeID, err := h.service.Authenticate(ctx, identity.Subject)
	if errors.Is(err, ErrAccessDenied) {
		http.Error(w, "access denied", http.StatusForbidden)
		return
	}
	if err != nil {
		slog.ErrorContext(ctx, "authenticate employee", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := h.sessions.RenewToken(ctx); err != nil {
		slog.ErrorContext(ctx, "renew session token", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.sessions.Put(ctx, "employee_id", employeeID.String())
	h.sessions.Put(ctx, "id_token", identity.IDToken)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
