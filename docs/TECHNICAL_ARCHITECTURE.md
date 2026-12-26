# CLONET Technical Architecture

**Status:** Proposed baseline v0.1  
**Architecture style:** Modular services, capability-driven gateways, outbound device connections.

## 1. System context

```text
 iOS Companion        Android Companion
       \                    /
        \   HTTPS / WSS    /
         +------ Cloud Core ------+
         | Identity & Authorization|
         | Device Registry         |
         | Signalling / Event API  |
         | Messaging Orchestration |
         | Audit / Observability   |
         +-----------+-------------+
                     |
             outbound mTLS/WSS
                     |
             +-------+--------+
             | CLONET Gateway |
             | Android / Linux|
             +-------+--------+
                     |
             Cellular modem + SIM/eUICC
                     |
                Mobile network
```

The gateway initiates outbound connections to avoid requiring inbound ports on customer networks. Cloud services authorize every operation; a connected socket is not itself authorization.

## 2. Logical components

### Cloud Core
- **API edge:** HTTPS REST for account, device and control-plane operations.
- **Identity:** user sessions, device identity, token rotation and recovery.
- **Authorization:** per-account, per-device, per-line and per-capability policy.
- **Device registry:** enrollment state, metadata, capability snapshot and last-seen.
- **Signalling:** persistent WebSocket control channel and request correlation.
- **Messaging orchestration:** SMS command/event routing, idempotency and delivery state.
- **Telephony orchestration:** future call setup and session coordination.
- **Network orchestration:** future tunnel configuration and routing policy.
- **eSIM manager:** future provider integration and profile lifecycle metadata.
- **Audit/observability:** security events and health metrics with sensitive-data redaction.

Start as a modular backend rather than prematurely splitting every domain into independently deployed microservices. Separate deployables only when scaling, security isolation or team ownership justifies it.

## 3. Proposed technology choices

| Area | Initial choice | Rationale / caveat |
|---|---|---|
| Backend | Go | Strong networking and deployment ergonomics |
| API | REST + WebSocket | Control plane plus persistent gateway channel |
| Android Gateway | Kotlin | Native permissions, telephony and lifecycle integration |
| Android Companion | Kotlin or Flutter | Decide after MVP UX/prototype |
| iOS Companion | Swift / SwiftUI | Native platform integration |
| Admin UI | React + TypeScript | Familiar web operations stack |
| Database | PostgreSQL | Durable identity, device and policy data |
| Presence/cache | Redis (optional) | Add when load requires it; DB remains source of truth |
| Voice media | WebRTC / DTLS-SRTP candidate | Requires validated gateway audio path |
| Data tunnel | WireGuard candidate | Independent optional data plane |
| Deployment | Containers initially | Keep secrets in managed secret storage |

These are starting decisions, not irreversible commitments. Validate with a small vertical slice before adding operational complexity.

## 4. Gateway abstraction

Define a platform-neutral capability interface. The cloud must not infer capabilities from a marketing device name.

Candidate capability identifiers:
- `device.presence.v1`
- `sms.receive.v1`
- `sms.send.v1`
- `voice.call.v1`
- `data.tunnel.v1`
- `sim.inventory.v1`
- `esim.lifecycle.v1`

Each gateway reports supported, available, permission-required, degraded or unsupported, plus a versioned implementation descriptor. Avoid sending subscriber secrets or full SIM identifiers unless strictly necessary; prefer opaque line IDs and minimal metadata.

## 5. Protocol outline

All messages include:
- protocol version
- message ID
- device ID
- issued-at timestamp
- operation/correlation ID where applicable
- typed payload

Commands must be authenticated, authorized, time-bounded and replay-resistant. Mutating operations require idempotency keys. Unknown protocol versions fail closed with a useful compatibility error.

Initial message families:
- `device.hello`, `device.heartbeat`, `device.capabilities`
- `command.ack`, `command.result`
- `sms.inbound`, `sms.send`, `sms.delivery`
- Future: `voice.session.*`, `network.tunnel.*`, `esim.profile.*`

The canonical schemas will be introduced under `protocols/` with compatibility tests in a later implementation PR.

## 6. SMS flow (target design)

1. Gateway receives an SMS event through a supported OS/modem interface.
2. Gateway assigns an event ID and records only the minimum transient state needed for reliable delivery.
3. Gateway sends the event over its authenticated outbound channel.
4. Cloud validates device ownership, capability and authorization.
5. Cloud delivers to authorized companion sessions and records delivery metadata.
6. Duplicate event IDs are safely deduplicated.

For outbound SMS, the cloud authorizes the user and line, issues a short-lived command with an idempotency key, and the gateway returns a result. Message content is encrypted in transit and excluded from routine logs, traces and analytics.

## 7. Voice and data isolation

Voice and data are independent domains. Do not make SMS depend on a data tunnel. Voice feasibility is hardware/platform/carrier-specific: an ordinary Android app cannot be assumed to expose cellular call audio as a generic VoIP stream. Carrier call forwarding may be a viable alternative in some regions but is not equivalent to direct modem control.

The data tunnel is optional and must have explicit routing, DNS, MTU, bandwidth and kill-switch behavior. Control-plane traffic must recover independently if the tunnel fails.

## 8. eSIM and multi-modem model

- Physical SIM and eUICC are distinct inventory types.
- Consumer eSIM (for example, SGP.22 ecosystem) and IoT eSIM (SGP.32 ecosystem) have different provisioning flows and actors.
- Remote provisioning requires a compatible eUICC, provisioning infrastructure and an authorized operator/provider relationship.
- Multiple profiles stored on one eUICC do not mean simultaneous active cellular connections.
- Concurrent independent lines require independent modem/baseband resources and RF design, not merely multiple profile slots.

Never store activation codes, matching IDs, private keys or profile package material in ordinary application logs or support exports.

## 9. Reliability and operations

- Gateway reconnect uses bounded exponential backoff with jitter.
- Heartbeats are health signals, not proof of user authorization.
- Commands have expiry, correlation IDs and explicit terminal states.
- Retries are idempotent; ambiguous SMS outcomes are surfaced as unknown rather than falsely marked failed/sent.
- Queue limits and retention are explicit.
- Metrics include online gateways, reconnect rate, command latency and delivery outcomes without message bodies or phone numbers.
- Use structured logs with redaction at source.

## 10. Deployment evolution

Start with one backend deployable, PostgreSQL and managed TLS/secrets. Add Redis, queue infrastructure and domain service separation only when justified by measurable needs. Keep gateway connectivity outbound-only where possible. Define backup, restore, key rotation and incident procedures before production launch.
