# CLONET Technical Architecture

**Status:** Proposed baseline v0.1

## System context
```text
iOS / Android Companion
        | HTTPS + WebSocket
        v
Cloud Core: Identity | Authorization | Device Registry
            Signalling | Messaging | Audit/Telemetry
        | authenticated outbound gateway channel
        v
Android Gateway / Linux Hub
        |
Cellular modem + physical SIM or eUICC
        |
Mobile network
```

Gateways initiate outbound connections; no inbound customer-network port should be required by default. A live socket is not authorization: every operation is separately authenticated and authorized.

## Logical components
- API edge: HTTPS REST for account, device and control-plane operations.
- Identity: user sessions, device identity, credential rotation and recovery.
- Authorization: per-account, user, gateway, line and capability policy.
- Device registry: enrollment, metadata, capability snapshot and last-seen.
- Signalling: persistent WebSocket channel and request correlation.
- Messaging: SMS command/event routing, idempotency and delivery state.
- Telephony: future call setup/session coordination.
- Network: future tunnel policy and lifecycle.
- eSIM manager: future authorized provider integration.
- Audit/observability: security events and redacted health metrics.

Begin as a modular backend, not premature microservices. Split deployables only when scaling, isolation or ownership warrants it.

## Proposed stack
| Domain | Initial choice |
|---|---|
| Backend | Go |
| API/control | REST + WebSocket |
| Android gateway | Kotlin |
| Android companion | Kotlin or Flutter (validate with prototype) |
| iOS companion | Swift / SwiftUI |
| Admin UI | React + TypeScript |
| Database | PostgreSQL |
| Presence/cache | Redis only when justified |
| Voice media | WebRTC / DTLS-SRTP candidate |
| Data tunnel | WireGuard candidate |
| Deployment | Containers, managed TLS and secret storage |

## Initial device API surface
- `POST /v1/devices/enrollments` — OIDC-authenticated owner issues a short-lived single-use enrollment token; plaintext is returned only in the issuance response.
- `POST /v1/device-enrollments/consume` — gateway consumes the token and receives its device credential once; response is marked `Cache-Control: no-store`.
- `GET /v1/devices`, `GET /v1/devices/{deviceID}`, `DELETE /v1/devices/{deviceID}` — OIDC-authenticated, account-scoped device management.
- `POST /v1/device/heartbeat` — authenticated with a device credential, separate from human OIDC sessions.

Owner sharing routes: `POST /v1/devices/{deviceID}/grants`, `GET /v1/devices/{deviceID}/grants`, and `DELETE /v1/device-grants/{grantID}`. Each grant binds one recipient account to one gateway and exactly one of `sms`, `voice`, or `data`; owners can issue separate grants for multiple capabilities and revoke each independently. Capability checks are exposed in the persistence layer; companion-operation enforcement is a later release gate.

These are the initial control-plane routes, not a production-ready public service: rate limiting, abuse monitoring, companion-operation authorization enforcement, WebSocket presence, deployment TLS and endpoint-level security tests remain release gates.

## Gateway capability contract
Initial identifiers: `device.presence.v1`, `sms.receive.v1`, `sms.send.v1`, `voice.call.v1`, `data.tunnel.v1`, `sim.inventory.v1`, `esim.lifecycle.v1`.

Each gateway reports supported/available/permission-required/degraded/unsupported plus a versioned implementation descriptor. Prefer opaque line IDs; avoid exposing IMSI, authentication keys or unnecessary subscriber metadata.

## Protocol envelope
Every message carries protocol version, message ID, device ID, issued-at timestamp and typed payload; commands also carry operation/correlation ID, expiry and idempotency key. Commands are authenticated, authorized, replay-resistant and time-bounded. Unknown versions fail closed.

Initial families: `device.hello`, `device.heartbeat`, `device.capabilities`, `command.ack`, `command.result`, `sms.inbound`, `sms.send`, `sms.delivery`. Voice, network and eSIM families follow after their feasibility gates.

## SMS flow
1. Gateway receives an event through a supported OS/modem interface.
2. Gateway assigns an event ID and sends it over the authenticated channel.
3. Cloud validates device ownership, capability and user authorization.
4. Cloud deduplicates and delivers to authorized companion sessions.
5. Outbound requests are short-lived, idempotent commands; gateway reports an explicit result.

Message bodies are encrypted in transit and excluded from routine logs, traces and analytics. Ambiguous outcomes are surfaced as unknown, not fabricated success/failure.

## Voice/data isolation
Ordinary Android applications cannot be assumed to expose cellular call audio as a generic VoIP stream. Voice needs a validated modem/OEM interface, supported VoLTE/IMS integration or a carrier-supported forwarding alternative. Data tunnelling is optional and separate. Tunnel failure must not disable SMS or gateway control.

## eSIM and multi-modem
Physical SIM and eUICC are distinct inventory types. Consumer eSIM (SGP.22 ecosystem) and IoT eSIM (SGP.32 ecosystem) have different actors and flows. Remote provisioning requires compatible eUICC and authorized SM-DP+/IoT provisioning provider/operator relationships. Multiple profiles stored on one eUICC do not provide simultaneous independent cellular connections; concurrency requires independent modem/baseband resources.

## Reliability and operations
- Bounded exponential reconnect backoff with jitter.
- Heartbeat is health, not authorization.
- Idempotent retries, expiry and explicit command terminal states.
- Bounded queues and documented retention.
- Metrics for online gateways, reconnects, latency and delivery outcomes without message bodies or phone numbers.
- Key rotation, backup/restore and incident response before production.

## Deployment evolution
Start with one backend deployable, PostgreSQL and managed TLS/secrets. Add Redis/queues/domain services based on measured need. Keep gateway connections outbound-only where possible.
