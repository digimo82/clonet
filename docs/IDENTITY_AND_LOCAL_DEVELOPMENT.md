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

## PostgreSQL

The initial schema is in `backend/api/migrations`. It creates account identity links, accounts, devices and short-lived enrollment records. Enrollment tokens and device credentials are represented only by SHA-256 digests.

The API now contains an OIDC verifier, fail-closed HTTP middleware and a PostgreSQL account-identity resolver. These components are not yet wired into public routes or startup configuration. The resolver serializes first-login account creation for the same (issuer, subject) identity.

## Local identity provider

For local development, run a self-hosted Keycloak instance and configure:
- an OIDC issuer URL reachable by the API,
- a companion public client configured for Authorization Code + PKCE,
- a dedicated API audience,
- test users created locally (never commit real credentials).

Production must use managed secrets, TLS, hardened Keycloak configuration, durable database backups, and a reviewed account recovery/MFA policy. Do not use Keycloak development mode in production.

## Current implementation status

OIDC token verification and account mapping components are implemented and unit-tested, but are not yet wired into the HTTP server. PostgreSQL device repository integration, migration execution, authorization policies and authenticated WebSocket presence are still outstanding. Enrollment remains unavailable through public API routes until those controls are complete.
