package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var ErrInvalidIdentity = errors.New("invalid identity")

const exchangeTimeout = 5 * time.Second

type OIDCConfig struct {
	Issuer                string
	ClientID              string
	ClientSecret          string
	RedirectURL           string
	PostLogoutRedirectURL string
}

type OIDC struct {
	oauth                 oauth2.Config
	verifier              *oidc.IDTokenVerifier
	logoutURL             string
	postLogoutRedirectURL string
}

type Identity struct {
	Subject string
	IDToken string
}

func NewOIDC(ctx context.Context, cfg OIDCConfig) (*OIDC, error) {
	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC provider: %w", err)
	}

	var metadata struct {
		EndSessionEndpoint string `json:"end_session_endpoint"`
	}

	if err := provider.Claims(&metadata); err != nil {
		return nil, fmt.Errorf("decode OIDC metadata: %w", err)
	}

	if metadata.EndSessionEndpoint == "" {
		return nil, fmt.Errorf("missing OIDC end_session_endpoint")
	}

	return &OIDC{
		oauth: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			Endpoint:     provider.Endpoint(),
			RedirectURL:  cfg.RedirectURL,
			Scopes:       []string{oidc.ScopeOpenID},
		},
		// The shared JWKS fetch can outlive the request that triggered it.
		verifier: provider.VerifierContext(
			oidc.ClientContext(ctx, &http.Client{Timeout: exchangeTimeout}),
			&oidc.Config{ClientID: cfg.ClientID},
		),
		logoutURL:             metadata.EndSessionEndpoint,
		postLogoutRedirectURL: cfg.PostLogoutRedirectURL,
	}, nil
}

func (o *OIDC) Exchange(
	ctx context.Context,
	code, verifier, nonce string,
) (Identity, error) {
	ctx, cancel := context.WithTimeout(ctx, exchangeTimeout)
	defer cancel()

	token, err := o.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		var response *oauth2.RetrieveError
		if errors.As(err, &response) && response.ErrorCode == "invalid_grant" {
			return Identity{}, fmt.Errorf("%w: authorization code rejected", ErrInvalidIdentity)
		}
		return Identity{}, fmt.Errorf("exchange authorization code: %w", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return Identity{}, fmt.Errorf("%w: missing ID token", ErrInvalidIdentity)
	}

	idToken, err := o.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		if ctx.Err() != nil {
			return Identity{}, ctx.Err()
		}
		return Identity{}, fmt.Errorf("%w: ID token verification failed", ErrInvalidIdentity)
	}

	if nonce == "" || idToken.Nonce != nonce {
		return Identity{}, fmt.Errorf("%w: nonce mismatch", ErrInvalidIdentity)
	}

	if idToken.Subject == "" {
		return Identity{}, fmt.Errorf("%w: missing subject", ErrInvalidIdentity)
	}

	return Identity{
		Subject: idToken.Subject,
		IDToken: rawIDToken,
	}, nil
}

func (o *OIDC) LogoutURL(idToken string) (string, error) {
	u, err := url.Parse(o.logoutURL)
	if err != nil {
		return "", fmt.Errorf("parse logout URL: %w", err)
	}

	q := u.Query()
	q.Set("id_token_hint", idToken)
	q.Set("post_logout_redirect_uri", o.postLogoutRedirectURL)
	u.RawQuery = q.Encode()

	return u.String(), nil
}
