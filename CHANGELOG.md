# Changelog

All notable project changes are documented here. This project is in its foundation phase.

## [Unreleased]

### Added
- Add the first CLONET Owner Console static web app with OIDC Authorization Code + PKCE, state/nonce checks and tab-scoped session handling.
- Add owner workflows for Gateway listing/revocation, one-time enrollment token issuance, SIM/eSIM line inventory, and gateway-wide SMS/voice/data sharing grants.
- Add exact-origin, credential-free CORS middleware for explicitly configured browser clients.
- Add CLONET_ALLOWED_ORIGINS configuration with HTTPS-only production validation and localhost-only HTTP development exception.
- Add CORS origin parsing and preflight security tests.
- Add Android Gateway setup Activity for owner-issued one-time enrollment tokens and saved-Gateway restart.

### Notes
- The Owner Console requires deployment-specific OIDC public-client registration, API audience mapping, HTTPS hosting and CLONET_ALLOWED_ORIGINS configuration.
- Enrollment tokens are shown once in the active page; the OIDC access token is scoped to the browser tab.
- The Android application includes an initial setup/enrollment screen and service bootstrap; physical-device and deployed-API validation remain outstanding.
- Android app backup is disabled because the credential encryption key is device-bound.
- Gateway service currently reports all capabilities as unavailable. SMS, voice and data command handlers are not implemented.
- PostgreSQL schema migrations are applied explicitly with go run ./cmd/migrate; API startup does not run SQL migrations.
- Gateway presence and capability reporting are informational only and do not grant access.
- Companion command-path enforcement, SMS, voice, data tunnelling and eSIM provisioning are not implemented.
