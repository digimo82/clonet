# Identity and local development

## User authentication

CLONET uses OpenID Connect (OIDC) Authorization Code Flow with PKCE for iOS and Android companion clients. Keycloak is the reference self-hosted identity provider; the backend should depend on the OIDC protocol, not Keycloak-specific endpoints or admin APIs.

The API accepts access tokens only. It validates the configured issuer, API audience, signature and time claims through OIDC discovery/JWKS. It maps the immutable `(iss, sub)` pair to an internal CLONET account UUID. Email is never used as the account key.

## Separate trust domains

- Human users authenticate through OIDC.
- Gateways authenticate using individually issued, rotatable and revocable device credentials.
- A user token is never a gateway credential; a gateway credential is never a user session.
- Authorization is evaluated against the internal account and the requested device/line/capability.

## PostgreSQL

The initial schema is in `backend/api/migrations`. It creates account identity links, accounts, devices and short-lived enrollment records. The enrollment token and device credential are represented only by SHA-256 digests.

The migration is a schema artifact, not evidence that the API is already using PostgreSQL. The next backend step is a pgx-backed repository with transactionally consumed enrollment tokens and integration tests against a real PostgreSQL service.

## Local identity provider

For local development, run a self-hosted Keycloak instance and configure:
- an OIDC issuer URL reachable by the API,
- a companion public client configured for Authorization Code + PKCE,
- a dedicated API audience,
- test users created locally (never commit real credentials).

Production must use managed secrets, TLS, hardened Keycloak configuration, durable database backups, and a reviewed account recovery/MFA policy. Do not use Keycloak development mode in production.

## Current implementation status

OIDC validation, account provisioning, PostgreSQL repository integration and HTTP authorization middleware are not yet implemented. Enrollment remains intentionally unavailable through public API routes until those controls are complete.
