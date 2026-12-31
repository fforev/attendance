package auth

import (
	"log/slog"
	"net/http"
)

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idToken := h.sessions.GetString(ctx, "id_token")

	if err := h.sessions.Destroy(ctx); err != nil {
		slog.ErrorContext(ctx, "destroy session", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if idToken == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	logoutURL, err := h.oidc.LogoutURL(idToken)
	if err != nil {
		slog.ErrorContext(ctx, "build logout URL", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, logoutURL, http.StatusSeeOther)
}
