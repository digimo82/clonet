package identity

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

var (
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrInvalidIdentity = errors.New("identity token has no issuer or subject")
)

type ExternalIdentity struct {
	Issuer  string
	Subject string
}

type Principal struct {
	AccountID string
	Issuer    string
	Subject   string
}

type TokenVerifier interface {
	Verify(ctx context.Context, rawToken string) (ExternalIdentity, error)
}

type AccountResolver interface {
	ResolveAccount(ctx context.Context, issuer, subject string) (string, error)
}

type contextKey struct{}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(contextKey{}).(Principal)
	return principal, ok
}

// Middleware accepts only verified bearer access tokens and resolves their
// immutable (issuer, subject) pair to an internal CLONET account.
func Middleware(verifier TokenVerifier, accounts AccountResolver, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if verifier == nil || accounts == nil {
			http.Error(w, "authentication unavailable", http.StatusServiceUnavailable)
			return
		}
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		scheme, token, found := strings.Cut(header, " ")
		if !found || !strings.EqualFold(scheme, "Bearer") || token == "" || strings.ContainsAny(token, " \t\r\n") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		external, err := verifier.Verify(r.Context(), token)
		if err != nil || strings.TrimSpace(external.Issuer) == "" || strings.TrimSpace(external.Subject) == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		accountID, err := accounts.ResolveAccount(r.Context(), external.Issuer, external.Subject)
		if err != nil || strings.TrimSpace(accountID) == "" {
			http.Error(w, "identity service unavailable", http.StatusServiceUnavailable)
			return
		}
		principal := Principal{AccountID: accountID, Issuer: external.Issuer, Subject: external.Subject}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, principal)))
	})
}
