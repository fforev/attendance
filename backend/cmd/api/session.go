package main

import (
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
)

func newSessionManager(store scs.Store, secure bool) *scs.SessionManager {
	sm := scs.New()
	sm.Store = store

	sm.Lifetime = 12 * time.Hour
	sm.IdleTimeout = 2 * time.Hour

	sm.Cookie.Name = "session"
	sm.Cookie.HttpOnly = true
	sm.Cookie.Secure = secure
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Path = "/"

	return sm
}
