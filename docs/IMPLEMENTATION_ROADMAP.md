# CLONET Implementation Roadmap

**Baseline:** 2026-12-26  
Dates are estimates; exit criteria matter more than calendar promises.

## Phase 0 — Foundation
- [x] Product direction, platform family and initial constraints.
- [x] Product, architecture, security and roadmap documents.
- [x] Repository skeleton and initial CI.
- [ ] Review and merge foundation PR.
- [ ] Add protocol schema and architecture decision record conventions.

## Phase 1 — Device identity and presence
Backend health/API skeleton; PostgreSQL account/device/enrollment model; single-use enrollment; device-bound credentials and rotation; revocation; authenticated outbound WebSocket; heartbeat and capability reporting; reconnect behavior.
**Exit gates:** replay protection, cross-account isolation, revoked-device rejection and zero secrets in logs.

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
