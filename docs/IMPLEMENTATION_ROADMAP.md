# CLONET Implementation Roadmap

**Baseline:** 2026-12-26  
**Status:** sequencing proposal; dates are estimates, not delivery promises.

## Phase 0 — Foundation (current)
- [x] Confirm product direction and platform family.
- [x] Establish architecture, capability model and constraints.
- [x] Add repository layout and CI baseline.
- [ ] Review and merge foundation PR.
- [ ] Add architecture decision record template and protocol versioning policy.

## Phase 1 — Device identity and presence
**Outcome:** one Android gateway can securely enroll and appear online in a companion-facing API.

- Backend service skeleton and health endpoint.
- PostgreSQL schema for accounts, devices, enrollment challenges and revocation.
- One-time enrollment flow; short-lived bootstrap credentials.
- Device credential rotation and revocation.
- Authenticated outbound WebSocket connection.
- Heartbeat, capability report and reconnect behavior.
- Contract tests and threat-model review.

**Exit gates:** replay protection; cross-account isolation tests; revoked device cannot reconnect; no secrets in logs.

## Phase 2 — SMS vertical slice
**Outcome:** supported Android gateway exchanges SMS with an authorized companion.

- Device/OS/carrier compatibility matrix.
- Android permission and default-role analysis.
- Inbound SMS capture using permitted platform APIs.
- Outbound send path and user consent.
- Event IDs, idempotency, delivery states and bounded retry.
- Privacy review and end-to-end integration tests.

**Exit gates:** documented supported configurations; duplicate suppression; redacted logs; failure states accurately represented.

## Phase 3 — Companion applications
- Android companion onboarding, gateway list, capability states and SMS UI.
- iOS companion parity for supported remote workflows.
- Push notifications with privacy-safe previews.
- Account recovery, access sharing and revocation UX.

## Phase 4 — Voice feasibility and prototype
- Test candidate Android devices and modem modules.
- Validate carrier VoLTE/IMS behavior and audio interfaces.
- Compare native modem integration with carrier call-forwarding alternatives.
- Prototype signalling and media only after a supported voice path is demonstrated.

**Exit gate:** named carrier/device support matrix, measured call quality, clear emergency-call limitations and legal review.

## Phase 5 — Optional remote data
- WireGuard-based prototype and key lifecycle.
- Explicit routing policies and per-client authorization.
- DNS/IPv6/MTU testing, bandwidth limits and kill switch.
- Verify control-plane and SMS independence during tunnel failure.

## Phase 6 — CLONET Hub hardware
- Select OEM compute board and modem modules.
- Verify band coverage, certifications, thermal/power budget and antenna design.
- Prototype one modem first, then multiple independent modem channels.
- Validate physical SIM and eUICC variants.
- Build manufacturing test, secure boot and signed update strategy.

## Phase 7 — eSIM integrations and commercial readiness
- Select compliant consumer or IoT eSIM ecosystem based on target hardware.
- Obtain provider/operator partnership and test credentials.
- Implement profile lifecycle with consent and audit trails.
- Legal review in launch and usage jurisdictions.
- Penetration test, privacy assessment, support tooling, billing and service operations.

## Prioritization rule

Prefer a small end-to-end working slice over broad scaffolding. Do not implement voice, data tunnelling, eSIM or multi-modem features until the previous milestone has a tested baseline and the relevant hardware/provider assumptions are proven.
