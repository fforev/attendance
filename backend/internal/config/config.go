package config

import (
	"fmt"
	"log/slog"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	HTTPAddr         string     `env:"HTTP_ADDR,notEmpty" envDefault:":8080"`
	LogLevel         slog.Level `env:"LOG_LEVEL" envDefault:"INFO"`
	LogFormat        string     `env:"LOG_FORMAT" envDefault:"text"`
	DatabaseURL      string     `env:"DATABASE_URL,notEmpty"`
	CookieSecure     bool       `env:"COOKIE_SECURE" envDefault:"true"`
	AppURL           string     `env:"APP_URL,notEmpty"`
	OIDCIssuer       string     `env:"OIDC_ISSUER,notEmpty"`
	OIDCClientID     string     `env:"OIDC_CLIENT_ID,notEmpty"`
	OIDCClientSecret string     `env:"OIDC_CLIENT_SECRET,notEmpty"`
	OpenAPISpecPath  string     `env:"OPENAPI_SPEC_PATH"`
}

func Load() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, err
	}

	if cfg.LogFormat != "text" && cfg.LogFormat != "json" {
		return Config{}, fmt.Errorf("invalid LOG_FORMAT: %q", cfg.LogFormat)
	}

	return cfg, nil
}
