package identity

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeVerifier struct {
	identity ExternalIdentity
	err      error
}

func (f fakeVerifier) Verify(context.Context, string) (ExternalIdentity, error) {
	return f.identity, f.err
}

type fakeAccounts struct {
	id  string
	err error
}

func (f fakeAccounts) ResolveAccount(context.Context, string, string) (string, error) {
	return f.id, f.err
}

func TestMiddlewareRejectsMissingAndMalformedBearerTokens(t *testing.T) {
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler must not be called")
	})
	handler := Middleware(fakeVerifier{}, fakeAccounts{id: "account-1"}, next)

	for _, header := range []string{"", "Basic abc", "Bearer", "Bearer token with-spaces"} {
		req := httptest.NewRequest(http.MethodGet, "/private", nil)
		req.Header.Set("Authorization", header)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("header %q: status = %d, want %d", header, rec.Code, http.StatusUnauthorized)
		}
	}
}

func TestMiddlewareResolvesVerifiedIdentityToAccount(t *testing.T) {
	verifier := fakeVerifier{identity: ExternalIdentity{Issuer: "https://id.example/realms/clonet", Subject: "subject-123"}}
	accounts := fakeAccounts{id: "account-uuid"}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := PrincipalFromContext(r.Context())
		if !ok {
			t.Fatal("principal missing from request context")
		}
		if principal.AccountID != "account-uuid" || principal.Subject != "subject-123" {
			t.Fatalf("unexpected principal: %+v", principal)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	handler := Middleware(verifier, accounts, next)

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer signed-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func TestMiddlewareFailsClosedOnVerifierAndResolverErrors(t *testing.T) {
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler must not be called")
	})
	tests := []struct {
		name     string
		verifier TokenVerifier
		accounts AccountResolver
		want     int
	}{
		{"invalid token", fakeVerifier{err: errors.New("bad signature")}, fakeAccounts{id: "account"}, http.StatusUnauthorized},
		{"identity missing", fakeVerifier{}, fakeAccounts{id: "account"}, http.StatusUnauthorized},
		{"account lookup unavailable", fakeVerifier{identity: ExternalIdentity{Issuer: "issuer", Subject: "sub"}}, fakeAccounts{err: errors.New("database down")}, http.StatusServiceUnavailable},
		{"account id missing", fakeVerifier{identity: ExternalIdentity{Issuer: "issuer", Subject: "sub"}}, fakeAccounts{}, http.StatusServiceUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/private", nil)
			req.Header.Set("Authorization", "Bearer token")
			rec := httptest.NewRecorder()
			Middleware(tc.verifier, tc.accounts, next).ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestMiddlewareUnavailableDependenciesFailClosed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	rec := httptest.NewRecorder()
	Middleware(nil, nil, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler must not be called")
	})).ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}
