# CLONET Implementation Roadmap

**Baseline:** 2026-12-27  
Dates are estimates; exit criteria matter more than calendar promises.

## Phase 0 — Foundation
- [x] Product direction, platform family and initial constraints.
- [x] Product, architecture, security and roadmap documents.
- [x] Repository skeleton and initial CI.
- [ ] Review and merge foundation PR.
- [x] Architecture decision records for enrollment and identity/persistence.

## Phase 1 — Identity, durable devices, line inventory and presence
- [x] OIDC identity, PostgreSQL accounts, durable gateway enrollment and revocation.
- [x] Explicit idempotent migration CLI with ledger and advisory lock.
- [x] Owner-authorized gateway sharing grants for independent SMS, voice and data capabilities.
- [x] PostgreSQL SIM/eSIM line inventory with opaque internal UUIDs, owner/gateway isolation, active/disabled lifecycle and audit timestamps.
- [x] Database-enforced line-to-gateway ownership relation; line metadata deliberately excludes IMSI/ICCID and subscriber secrets.
- [x] Line capability authorization recognizes active gateway-wide grants and rejects disabled lines.
- [x] Add owner-facing HTTP routes to create, list and activate/disable SIM/eSIM line inventory.
- [x] Add line-scoped grant creation/listing, with owner-only management and line isolation in capability checks.
- [x] Revoke line-scoped grants through the existing owner-scoped grant revocation endpoint.
- [ ] Enforce line-scoped grants in companion command paths.
- [ ] Add registration/login rate limits and abuse monitoring before public launch.
- [x] Add authenticated outbound WebSocket presence and capability reporting with session fencing; HTTP heartbeat remains available as a fallback.
- [x] Publish the Gateway WebSocket v1 message contract and JSON Schema.
- [x] Add a JVM-testable Kotlin core for protocol v1 messages, secure endpoint validation and bounded reconnect backoff.
- [x] Add OkHttp WebSocket transport with bearer-header authentication, initial capability reporting, heartbeat methods and MockWebServer tests.
- [x] Add a lifecycle-independent reconnect supervisor with injectable scheduling, stale callback fencing and deterministic tests.
- [x] Add an Android connected-device foreground service with persistent notification and explicit stop action.
- [x] Store device credentials as AES-GCM ciphertext under a non-exportable Android Keystore key.
- [x] Add an Android setup Activity that consumes owner-issued one-time enrollment tokens over HTTPS and bootstraps the Gateway service.
- [x] Add Android 13+ notification permission onboarding before service start.
- [ ] Add real Android capability probes with explicit permission and OS-version handling.
- [x] Add initial owner console for authenticated Gateway enrollment, device listing/revocation, line inventory and gateway-wide sharing grants.
- [x] Add exact-origin, credential-free CORS support for the owner console browser client.
- [ ] Add recipient search/invitation and explicit grant-revocation UI.
**Exit gates:** no cross-account or cross-gateway access; disabled/revoked lines fail closed; stale WebSocket sessions cannot override current presence; capability reports are informational only; migrations/backups are tested; no subscriber identifiers or secrets in logs.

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
