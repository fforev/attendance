package auth

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type OIDCConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type OIDC struct {
	oauth     oauth2.Config
	verifier  *oidc.IDTokenVerifier
	logoutURL string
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
		verifier:  provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		logoutURL: metadata.EndSessionEndpoint,
	}, nil
}
