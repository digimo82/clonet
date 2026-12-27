# Identity and local development

## User authentication

CLONET uses OpenID Connect (OIDC) Authorization Code Flow with PKCE for iOS and Android companion clients. Keycloak is the reference self-hosted identity provider; the backend depends on the OIDC protocol, not Keycloak-specific endpoints or admin APIs.

The API accepts bearer access tokens only. The OIDC verifier discovers the configured issuer and validates token signature, issuer, time claims and the configured API audience. ID tokens are not API bearer credentials. The verified immutable `(iss, sub)` pair is mapped to an internal CLONET account UUID. Email is never used as the account key.

## Account registration policy

Registration is open: the first successful OIDC login automatically provisions an account linked to the immutable (issuer, subject) identity. Invitations are not required. Email is not an account key.

A newly created account has no access to another user's gateways or lines. Gateway enrollment is a separate authenticated ownership flow. Sharing requires an explicit grant from the gateway/line owner, scoped to the recipient and permitted capabilities, with revocation support. Open registration must be paired with rate limiting, abuse monitoring and account-recovery protections before public production launch.

## Separate trust domains

- Human users authenticate through OIDC.
- Gateways authenticate using individually issued, rotatable and revocable device credentials.
- A user token is never a gateway credential; a gateway credential is never a user session.
- Authorization is evaluated against the internal account and the requested device/line/capability.

## PostgreSQL and API wiring

The versioned schema is in `backend/api/migrations`. It creates account identity links, accounts, devices, short-lived enrollment records and owner-controlled per-gateway capability grants. Enrollment tokens and device credentials are represented only by SHA-256 digests.

When all three settings are configured, the API connects to PostgreSQL, verifies database reachability, discovers the configured OIDC issuer and enables `GET /v1/me`. This route accepts only a verified OIDC bearer access token and returns the internal account UUID; it does not expose the OIDC subject or email. In development, omitting all three settings leaves health/metadata available and `/v1/me` returns 503. Partial configuration is rejected. Production requires all three:
- `CLONET_DATABASE_URL`
- `CLONET_OIDC_ISSUER`
- `CLONET_OIDC_AUDIENCE`

The account resolver provisions a new account on first verified login, serialized for concurrent first logins of the same (issuer, subject). Apply reviewed SQL migrations before enabling the authenticated API. From `backend/api`, run `CLONET_DATABASE_URL=... go run ./cmd/migrate`. The command applies ordered `*.up.sql` files once, records them in `clonet_schema_migrations`, and uses a PostgreSQL advisory lock to prevent concurrent migration runners. Set `CLONET_MIGRATIONS_DIR` to override the default `./migrations` directory. Migrations are deliberately not executed automatically by server startup.

## Local identity provider

For local development, run a self-hosted Keycloak instance and configure:
- an OIDC issuer URL reachable by the API,
- a companion public client configured for Authorization Code + PKCE,
- a dedicated API audience,
- test users created locally (never commit real credentials).

Production must use managed secrets, TLS, hardened Keycloak configuration, durable database backups, and a reviewed account recovery/MFA policy. Do not use Keycloak development mode in production.

## Current implementation status

OIDC token verification, PostgreSQL account mapping, device enrollment and owner-scoped device routes are wired into server startup when configured. Owner-managed gateway capability grants and SIM/eSIM line inventory are persisted and exposed through owner-authenticated HTTP routes. Line-scoped sharing grants and companion command enforcement remain outstanding. Apply migrations explicitly with the migration CLI. Rate limiting, abuse controls, companion-operation authorization enforcement and authenticated WebSocket presence remain outstanding.
