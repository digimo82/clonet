package identity

import (
	"context"
	"fmt"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
)

type OIDCVerifier struct {
	verifier *oidc.IDTokenVerifier
}

func NewOIDCVerifier(ctx context.Context, issuer, audience string) (*OIDCVerifier, error) {
	issuer = strings.TrimRight(strings.TrimSpace(issuer), "/")
	audience = strings.TrimSpace(audience)
	if issuer == "" || audience == "" {
		return nil, fmt.Errorf("OIDC issuer and API audience are required")
	}
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC issuer: %w", err)
	}
	return &OIDCVerifier{
		verifier: provider.Verifier(&oidc.Config{ClientID: audience}),
	}, nil
}

func (v *OIDCVerifier) Verify(ctx context.Context, rawToken string) (ExternalIdentity, error) {
	if v == nil || v.verifier == nil || strings.TrimSpace(rawToken) == "" {
		return ExternalIdentity{}, ErrUnauthenticated
	}
	token, err := v.verifier.Verify(ctx, rawToken)
	if err != nil {
		return ExternalIdentity{}, fmt.Errorf("verify OIDC access token: %w", err)
	}
	identity := ExternalIdentity{Issuer: token.Issuer, Subject: token.Subject}
	if strings.TrimSpace(identity.Issuer) == "" || strings.TrimSpace(identity.Subject) == "" {
		return ExternalIdentity{}, ErrInvalidIdentity
	}
	return identity, nil
}
