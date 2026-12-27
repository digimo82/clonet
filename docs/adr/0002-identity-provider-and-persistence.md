# ADR 0002: OIDC identity and PostgreSQL persistence

- **Status:** Accepted
- **Date:** 2026-12-27

## Context

CLONET needs user authentication, account identity, gateway enrollment and durable device credentials. Authentication must not be coupled to a single hosted SaaS provider, and CLONET should not invent its own password, MFA, recovery or session system.

## Decision

- Use OpenID Connect (OIDC) Authorization Code Flow with PKCE for companion clients.
- Use a self-hostable identity provider; Keycloak is the initial reference deployment.
- The API validates access tokens using issuer discovery/JWKS and strict issuer, audience, signature and time checks. It does not accept ID tokens as API bearer tokens.
- Identify an external user by the immutable pair (issuer, subject), never by email.
- Map that identity to an internal CLONET account UUID in PostgreSQL. Authorization decisions use the internal account ID.
- Keep gateway credentials separate from user OIDC credentials. Gateways authenticate as devices, not as human users.
- Use PostgreSQL as the source of truth for accounts, identity links, enrollment token hashes, device credential hashes and revocation state.
- Consume an enrollment token and create its device in one database transaction, with row locking / conditional deletion to prevent replay under concurrency.
- Keep Keycloak replaceable: OIDC is the integration contract, not a Keycloak-specific API dependency.

## Security and operational constraints

- Production requires TLS, trusted issuer configuration, an explicit API audience, secure signing-key rotation handling, and secrets outside source control.
- Disable insecure development identity-provider modes in production.
- Account creation/linking and recovery policies must be explicit. Email is profile/contact data, not a stable identity key.
- Do not expose enrollment routes until OIDC validation, account mapping, authorization and durable transactional storage are wired and tested.
- Database migrations are versioned and reviewed; destructive down migrations are for controlled rollback, not automatic startup behavior.

## Consequences

The first database migration is added as a reviewed schema baseline. The current in-memory registry remains a development/test implementation until the PostgreSQL repository and transactional integration tests replace it. No production-readiness claim is made by adding the schema alone.
