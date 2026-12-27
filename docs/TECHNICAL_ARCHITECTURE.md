# CLONET Technical Architecture

**Status:** Proposed baseline v0.2

## System context
```text
iOS / Android Companion
        | HTTPS + WebSocket
        v
Cloud Core: Identity | Authorization | Device Registry | Line Inventory
            Signalling | Messaging | Audit/Telemetry
        | authenticated outbound gateway channel
        v
Android Gateway / Linux Hub
        |
Cellular modem + physical SIM or eUICC
        |
Mobile network
```

Gateways initiate outbound connections; no inbound customer-network port should be required by default. A live socket is not authorization: every operation is separately authenticated and authorized. Reported gateway capabilities describe availability only; they never grant user access or bypass owner-issued grants.

## Logical components
- API edge: HTTPS REST for account, device and control-plane operations.
- Identity: user sessions, device identity, credential rotation and recovery.
- Authorization: per-account, user, gateway, line and capability policy.
- Device registry: enrollment, metadata, capability snapshot and last-seen.
- Line inventory: opaque line IDs, gateway association, physical-SIM/eSIM kind and enabled/disabled lifecycle. Do not persist IMSI, ICCID, authentication keys or activation secrets in this inventory.
- Signalling: authenticated device-bearer WebSocket channel, heartbeat, capability availability reporting and reconnect/session fencing.
- Messaging: SMS command/event routing, idempotency and delivery state.
- Telephony: future call setup/session coordination.
- Network: future tunnel policy and lifecycle.
- eSIM manager: future authorized provider integration.
- Audit/observability: security events and redacted health metrics.

Begin as a modular backend, not premature microservices. Split deployables only when scaling, isolation or ownership warrants it.

## Authorization and line scope
The PostgreSQL line inventory binds each line to the same owner and gateway through a composite foreign key. Line capability evaluation requires an active, non-revoked gateway, active owner and grantee accounts, an active line, and a matching capability grant. Existing gateway-wide grants can authorize active lines; the schema also reserves an optional line-specific grant relation. Line-specific grant creation and listing are exposed through owner-authenticated routes; grant revocation uses the existing owner-scoped grant revocation endpoint. Companion command-path enforcement remains outstanding.

## Initial control-plane API
- `POST /v1/devices/enrollments` — OIDC-authenticated owner issues a short-lived single-use enrollment token.
- `POST /v1/device-enrollments/consume` — gateway consumes token and receives credential once.
- `GET /v1/devices`, `GET /v1/devices/{deviceID}`, `DELETE /v1/devices/{deviceID}` — account-scoped gateway management.
- `POST /v1/device/heartbeat` — device-bearer-authenticated heartbeat fallback.
- `GET /v1/device/ws` — device-bearer-authenticated persistent WebSocket for heartbeat and capability availability reports.
- Protocol v1 message contract and JSON Schema: `docs/GATEWAY_PROTOCOL.md` and `protocols/gateway-v1.schema.json`.
- `POST/GET /v1/devices/{deviceID}/grants`, `DELETE /v1/device-grants/{grantID}` — owner-managed gateway and line-scoped capability grant revocation.
- `POST/GET /v1/devices/{deviceID}/lines`, `PATCH /v1/devices/{deviceID}/lines/{lineID}` — owner-managed line inventory and active/disabled lifecycle.
- `POST/GET /v1/devices/{deviceID}/lines/{lineID}/grants` — create and list capability grants scoped to one line.

These are control-plane foundations, not production-ready telephony features. SMS, voice, data tunnelling, eSIM provisioning, companion clients, WebSocket presence and operational security gates remain outstanding.

## Reliability and security
- Bounded exponential reconnect backoff with jitter.
- Heartbeat is health, not authorization.
- Idempotent retries, expiry and explicit command terminal states.
- Bounded queues and documented retention.
- Metrics without message bodies, phone numbers or subscriber identifiers.
- Key rotation, backup/restore and incident response before production.
