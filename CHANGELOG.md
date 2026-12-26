# Changelog

All notable project changes are documented here. This project is in its foundation phase.

## [Unreleased]

### Added
- Add PostgreSQL-backed gateway device repository with hashed enrollment tokens and credentials.
- Consume enrollment tokens and create devices in one transaction, preventing replay and concurrent double enrollment.
- Add persistent device authentication, credential rotation, owner-scoped lookup and revocation.
- Add PostgreSQL integration coverage for enrollment expiry, replay, concurrent enrollment, credential rotation and cross-account isolation.
- Run Go integration tests against a disposable PostgreSQL 16 service in GitHub Actions.
- Wire OIDC access-token verification and PostgreSQL account resolution into API startup when database and issuer settings are configured.
- Add protected GET /v1/me endpoint returning the authenticated internal account UUID.
- Require complete database/OIDC settings in production; reject partial authentication configuration.
- Confirm open account registration: verified first OIDC login provisions a CLONET account; gateway and line access remain separately owner-authorized and capability-scoped.
- Initial product specification, architecture, roadmap, security baseline, Go API skeleton and device identity core.

### Notes
- PostgreSQL schema migrations still require explicit application; API startup does not run SQL migrations.
- The PostgreSQL device repository is implemented and integration-tested, but it is not yet wired to authenticated HTTP enrollment/device routes.
- Authorization grants/policies, rate limiting and authenticated WebSocket presence are not yet implemented.
- SMS, voice, data tunnelling and eSIM provisioning are not implemented.
