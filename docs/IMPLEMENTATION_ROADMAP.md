# CLONET Implementation Roadmap

**Baseline:** 2026-12-27  
Dates are estimates; exit criteria matter more than calendar promises.

## Phase 0 — Foundation
- [x] Product direction, platform family and initial constraints.
- [x] Product, architecture, security and roadmap documents.
- [x] Repository skeleton and initial CI.
- [ ] Review and merge foundation PR.
- [x] Architecture decision records for enrollment and identity/persistence.

## Phase 1 — Identity, durable devices and presence
- [x] Testable device enrollment domain core (in-memory development implementation).
- [x] Select OIDC Authorization Code + PKCE; Keycloak is the self-hosted reference provider.
- [x] Decide open registration with automatic first-login account provisioning; invitations are not required.
- [x] Define PostgreSQL schema for accounts, external identity links, devices and enrollment records.
- [x] Implement PostgreSQL device repository: hashed enrollment tokens and credentials, transactional single-use enrollment, authentication, rotation, owner-scoped lookup and revocation.
- [x] Add PostgreSQL integration tests for replay, expiry, concurrent enrollment, credential rotation, cross-account denial and capability-grant isolation/revocation.
- [x] Run PostgreSQL integration tests in CI using a disposable PostgreSQL service.
- [x] Add an explicit, idempotent migration CLI with a migration ledger and PostgreSQL advisory lock; keep migration execution out of API startup.
- [x] Wire the PostgreSQL device repository into authenticated owner enrollment and device-management HTTP routes.
- [x] Implement owner-authorized gateway sharing grants with one explicit capability per grant (SMS, voice or data) and owner-controlled revocation at the persistence/API layer.
- [ ] Add registration/login rate limits and abuse monitoring before public launch.
- [x] Add separate device-credential middleware for gateway heartbeat; remaining device routes stay owner/OIDC-scoped.
- [ ] Add authenticated outbound WebSocket presence and capability reporting (HTTP heartbeat is implemented as an interim health endpoint).
**Exit gates:** no cross-account access; concurrent enrollment has one winner; revoked credentials fail immediately; migrations and backups are tested; no secrets or message bodies in logs.

## Phase 2 — SMS vertical slice
Select and document Android/device/carrier matrix; validate platform roles and permissions; inbound/outbound SMS prototype; event IDs, idempotency, bounded retries and delivery states; privacy-safe delivery to authorized companion.
**Exit gates:** real-device tests on named configurations, duplicate suppression and accurate uncertain states.

## Phase 3 — Companion clients
Android onboarding, gateway list, capability states and SMS workflow; iOS supported-workflow parity; privacy-safe push; account recovery, sharing and revocation.

## Phase 4 — Voice feasibility
Compare carrier call forwarding with OEM/modem voice interfaces; validate VoLTE/IMS and audio path; measure reliability/latency; document emergency-calling limitations and obtain legal review before any product claim.

## Phase 5 — Optional remote data
WireGuard prototype, key lifecycle, routing policy, DNS/IPv6/MTU tests, bandwidth limits and kill switch; prove control plane and SMS survive tunnel failure.

## Phase 6 — Dedicated Hub
Select OEM board and modem modules; validate bands, certification, thermal/power and antenna design; prove one modem before multi-modem; design secure boot, signed updates and manufacturing tests.

## Phase 7 — eSIM and commercial readiness
Choose consumer or IoT eSIM ecosystem; obtain authorized provider/operator partnership and test credentials; implement consented profile lifecycle; jurisdictional legal/privacy review; penetration test, support, billing and operations.

## Prioritization
Ship a small end-to-end tested slice. Do not build voice, data, eSIM or multi-modem breadth before the preceding milestone and its hardware/provider assumptions are proven.
