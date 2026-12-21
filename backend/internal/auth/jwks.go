package auth

import (
	"context"
	"os"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/rotisserie/eris"
)

type Config struct {
	JWKSURL  string
	Audience string
	Issuer   string
}

func (c Config) Validate() error {
	if c.JWKSURL == "" {
		return eris.New("auth: SUPABASE_JWKS_URL is required")
	}
	if c.Audience == "" {
		return eris.New("auth: SUPABASE_JWT_AUDIENCE is required")
	}
	if c.Issuer == "" {
		return eris.New("auth: SUPABASE_JWT_ISSUER is required")
	}
	return nil
}

func ConfigFromEnv() (Config, error) {
	cfg := Config{
		JWKSURL:  os.Getenv("SUPABASE_JWKS_URL"),
		Audience: os.Getenv("SUPABASE_JWT_AUDIENCE"),
		Issuer:   os.Getenv("SUPABASE_JWT_ISSUER"),
	}
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func NewJWKSKeyfunc(ctx context.Context, cfg Config) (keyfunc.Keyfunc, error) {
	// The default suppresses initial fetch failures, so override it to surface bad URLs at boot.
	kf, err := keyfunc.NewDefaultOverrideCtx(ctx, []string{cfg.JWKSURL}, keyfunc.Override{
		NoErrorReturnFirstHTTPReq: new(bool),
	})
	if err != nil {
		return nil, eris.Wrap(err, "auth: JWKS initial fetch failed")
	}
	return kf, nil
}
