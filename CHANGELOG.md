# Changelog

All notable project changes are documented here. This project is in its foundation phase.

## [Unreleased]

### Added
- Wire OIDC access-token verification and PostgreSQL account resolution into API startup when database and issuer settings are configured.
- Add protected GET /v1/me endpoint returning the authenticated internal account UUID.
- Require complete database/OIDC settings in production; reject partial authentication configuration.
- Add tests for startup configuration and authenticated current-user route.
- Confirmed open account registration: verified first OIDC login provisions a CLONET account; gateway and line access remain separately owner-authorized and capability-scoped.
- Initial product specification, architecture, roadmap, security baseline, Go API skeleton, device identity core and OIDC foundation.

### Notes
- PostgreSQL schema migrations still require explicit application; API startup does not run SQL migrations.
- Device registry remains in-memory; PostgreSQL device enrollment, authorization grants/policies, rate limiting and authenticated WebSocket presence are not yet implemented.
- SMS, voice, data tunnelling and eSIM provisioning are not implemented.
