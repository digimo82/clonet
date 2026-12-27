# CLONET Product Specification

**Status:** Draft v0.1 — foundation baseline

## Vision
CLONET lets an authorized person access selected capabilities of a cellular line installed in a trusted gateway from a companion app elsewhere. The SIM/eSIM remains provisioned on compatible gateway hardware. CLONET is not SIM cloning: it does not duplicate subscriber credentials, bypass carrier controls or promise universal compatibility.

## Product family
- **CLONET App:** iOS and Android companion clients.
- **CLONET Gateway:** Android phone initially; dedicated Linux/OEM hardware later.
- **CLONET Cloud:** identity, device registry, authorization, signalling and delivery.
- **CLONET Connect:** versioned gateway/client protocol.
- **CLONET Hub:** future multi-modem hardware.
- **CLONET eSIM:** future authorized eSIM provider/operator integrations.

## Core user jobs
1. Send and receive supported SMS remotely.
2. Place and receive supported voice calls remotely.
3. Route selected data traffic through the gateway's mobile connection.
4. Share access with named users using per-line permissions and immediate revocation.
5. Manage multiple independent cellular lines from one interface.

## Account registration and authorization

Account creation is open to anyone who completes the configured OIDC sign-in flow. The first successful sign-in provisions a CLONET account automatically; invitations are not required.

Registration grants access only to the new user's own account. It does not grant access to any gateway, SIM/eSIM line, message, call or network tunnel. Gateway enrollment requires an authenticated, single-use enrollment flow, and access to a gateway or line shared by another person requires an explicit owner-authorized grant. Grants are scoped by user, gateway, line and capability, and can be revoked.

## Capability model
Capabilities are advertised at runtime and depend on gateway, OS, modem, carrier, region and policy.

| Capability | Scope | Key dependency |
|---|---|---|
| Presence | Online state, health, last seen | Authenticated outbound connection |
| SMS receive/send | Remote message events and commands | Android role/permission, OEM and carrier support |
| Voice | Remote call experience | Validated modem/VoLTE/audio path or carrier forwarding |
| Data | Optional remote tunnel | Supported routing, modem and carrier plan |
| SIM inventory | Non-secret slot/profile metadata | Platform access |
| eSIM lifecycle | Authorized profile download/management | Compatible eUICC and provider/operator infrastructure |
| Multi-line | Multiple independent connections | Independent modem/baseband resources |

## MVP milestones
**MVP-1 — Device identity and presence:** one-time enrollment, device-bound credentials, revocation, authenticated outbound connection, heartbeat and capability report.

**MVP-2 — SMS proof of concept:** supported Android/device/carrier matrix, permitted inbound/outbound paths, idempotent commands, delivery states and privacy-safe event delivery.

**MVP-3 — Voice feasibility:** test carrier forwarding and OEM/modem voice interfaces. Do not claim generic Android apps can capture cellular call audio as VoIP.

**MVP-4 — Optional data:** independently authenticated tunnel, routing policy, bandwidth limits and kill switch. SMS/control plane must survive tunnel failure.

**MVP-5 — Hub/eSIM:** validate OEM modem hardware, RF/certification constraints, independent modem channels and compliant eSIM provisioning partnerships.

## UX requirements
- Show gateway and selected line before sensitive operations.
- Show per-capability states: available, unavailable, degraded, permission-required or unsupported.
- Per-user/per-line authorization, access sharing and immediate revocation.
- Clear offline and delivery states; do not silently claim uncertain SMS outcomes succeeded.
- Push notifications hide message content by default.

## Non-goals and constraints
- No SIM credential extraction/cloning or carrier-control bypass.
- No covert monitoring or access without line-owner consent.
- No universal VoLTE, SMS, USSD or eSIM compatibility claim.
- Multiple stored eSIM profiles do not equal multiple simultaneous active radios.
- Emergency calling must not be represented as supported without a separately validated and legally reviewed design.

## Initial acceptance criteria
- Enrollment is single-use, authenticated and revocable.
- Revoked devices cannot reconnect.
- Cross-account access tests pass.
- SMS prototype has a named compatibility matrix and deduplicates events.
- Secrets and SMS bodies are absent from logs, traces and analytics.
