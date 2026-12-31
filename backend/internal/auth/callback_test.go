package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/fforev/attendance/backend/internal/database/db"
)

func TestCallback(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("code_verifier") != "verifier" {
			http.Error(w, "missing verifier", http.StatusBadRequest)
			return
		}
		switch r.FormValue("code") {
		case "expired":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprint(w, `{"error":"invalid_grant"}`)
		case "unavailable":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			_, _ = fmt.Fprint(w, `{"access_token":"test","id_token":"eyJhbGciOiJSUzI1NiJ9.e30.AA"}`)
		}
	}))
	defer provider.Close()
	client := &OIDC{
		oauth:    oauth2.Config{Endpoint: oauth2.Endpoint{TokenURL: provider.URL}},
		verifier: oidc.NewVerifier("test", testKeys{}, &oidc.Config{ClientID: "app"}),
	}

	for _, tt := range []struct {
		name, state, nonce, code string
		active                   bool
		want                     int
	}{
		{"wrong state", "other", "nonce", "ok", true, 400},
		{"wrong nonce", "state", "other", "ok", true, 401},
		{"expired code", "state", "nonce", "expired", true, 401},
		{"provider unavailable", "state", "nonce", "unavailable", true, 500},
		{"inactive employee", "state", "nonce", "ok", false, 403},
		{"active employee", "state", "nonce", "ok", true, 303},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sm := scs.New()
			ctx, err := sm.Load(t.Context(), "")
			if err != nil {
				t.Fatal(err)
			}
			sm.Put(ctx, "oidc_state", "state")
			sm.Put(ctx, "oidc_nonce", tt.nonce)
			sm.Put(ctx, "oidc_verifier", "verifier")
			old, _, err := sm.Commit(ctx)
			if err != nil {
				t.Fatal(err)
			}

			employee := db.Employee{
				ID:          uuid.New(),
				KeycloakSub: "staff",
				IsActive:    tt.active,
			}

			service := NewService(fakeEmployeeQueries{employee: employee})

			handler := NewHandler(client, sm, service)
			req := httptest.NewRequest("GET", "/auth/callback?state="+tt.state+"&code="+tt.code, nil)
			req.AddCookie(&http.Cookie{Name: sm.Cookie.Name, Value: old})
			rec := httptest.NewRecorder()
			sm.LoadAndSave(http.HandlerFunc(handler.Callback)).ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}

			token := old
			for _, cookie := range rec.Result().Cookies() {
				if cookie.Name == sm.Cookie.Name {
					token = cookie.Value
				}
			}
			ctx, err = sm.Load(t.Context(), token)
			if err != nil {
				t.Fatal(err)
			}
			if tt.want == http.StatusSeeOther {
				_, exists, err := sm.Store.Find(old)
				if err != nil || exists || token == old {
					t.Fatalf("session did not rotate: %v", err)
				}
				if sm.GetString(ctx, "employee_id") != employee.ID.String() || !sm.Exists(ctx, "id_token") {
					t.Fatal("missing authenticated session")
				}
			} else if sm.Exists(ctx, "employee_id") || sm.Exists(ctx, "id_token") {
				t.Fatal("failed login authenticated the session")
			}
			keepLoginState := tt.state != "state"
			for _, key := range []string{"oidc_state", "oidc_nonce", "oidc_verifier"} {
				if sm.Exists(ctx, key) != keepLoginState {
					t.Errorf("unexpected session state for %s", key)
				}
			}
		})
	}
}

type testKeys struct{}

func (testKeys) VerifySignature(context.Context, string) ([]byte, error) {
	return []byte(`{"iss":"test","aud":"app","sub":"staff","nonce":"nonce","exp":4102444800}`), nil
}

type fakeEmployeeQueries struct {
	employee db.Employee
}

func (f fakeEmployeeQueries) GetEmployeeByID(_ context.Context, id uuid.UUID) (db.Employee, error) {
	if f.employee.ID != id {
		return db.Employee{}, pgx.ErrNoRows
	}

	return f.employee, nil
}

func (f fakeEmployeeQueries) GetEmployeeByKeycloakSub(_ context.Context, sub string) (db.Employee, error) {
	if f.employee.KeycloakSub != sub {
		return db.Employee{}, pgx.ErrNoRows
	}

	return f.employee, nil
}
