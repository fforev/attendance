package server_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexedwards/scs/v2"

	"github.com/fforev/attendance/backend/internal/api"
	"github.com/fforev/attendance/backend/internal/auth"
	"github.com/fforev/attendance/backend/internal/server"
)

func TestLogout(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{
			"issuer": "http://%s",
			"end_session_endpoint": "http://%s/logout"
		}`, r.Host, r.Host)
	}))
	defer provider.Close()

	client, err := auth.NewOIDC(t.Context(), auth.OIDCConfig{
		Issuer:                provider.URL,
		PostLogoutRedirectURL: "https://example.com/",
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name          string
		fetchSite     string
		authenticated bool
		wantStatus    int
		wantSession   bool
	}{
		{"cross-origin", "cross-site", true, 403, true},
		{"same-origin", "same-origin", true, 303, false},
		{"anonymous", "same-origin", false, 303, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sm := scs.New()
			handler := server.New(
				nil,
				slog.New(slog.DiscardHandler),
				sm,
				auth.NewHandler(client, sm, nil),
				nil,
				api.NewHandlers(nil),
			).Routes("")

			req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
			req.Header.Set("Sec-Fetch-Site", tt.fetchSite)

			var token string
			if tt.authenticated {
				ctx, err := sm.Load(t.Context(), "")
				if err != nil {
					t.Fatal(err)
				}

				sm.Put(ctx, "id_token", "test-token")

				token, _, err = sm.Commit(ctx)
				if err != nil {
					t.Fatal(err)
				}

				req.AddCookie(&http.Cookie{Name: sm.Cookie.Name, Value: token})
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if tt.authenticated {
				_, found, err := sm.Store.Find(token)
				if err != nil {
					t.Fatal(err)
				}

				if found != tt.wantSession {
					t.Errorf("session exists = %v, want %v", found, tt.wantSession)
				}
			}

			if rec.Code == http.StatusSeeOther {
				want := "/"
				if tt.authenticated {
					want = provider.URL + "/logout?id_token_hint=test-token&post_logout_redirect_uri=https%3A%2F%2Fexample.com%2F"
				}

				if got := rec.Header().Get("Location"); got != want {
					t.Errorf("redirect = %q, want %q", got, want)
				}
			}
		})
	}
}
