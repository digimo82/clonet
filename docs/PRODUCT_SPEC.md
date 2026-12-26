# CLONET Product Specification

**Status:** Draft v0.1 — foundation baseline  
**Product promise:** One SIM. No Borders.

## 1. Vision

CLONET lets an authorized person access selected capabilities of a cellular line installed in a trusted gateway, from a companion app elsewhere. The gateway is the physical point of connection to the mobile network; CLONET provides secure identity, control, signalling and service delivery around it.

CLONET is not a SIM-cloning product. It does not duplicate IMSI/Ki credentials, bypass carrier controls, or promise that every SIM, phone, modem or operator supports every feature.

## 2. Product family

- **CLONET App:** iOS and Android companion clients.
- **CLONET Gateway:** Android phone-based gateway, followed by dedicated Linux/OEM hardware.
- **CLONET Cloud:** identity, device registry, authorization, signalling, delivery and operational services.
- **CLONET Connect:** versioned protocol and SDK surface for gateway/client communication.
- **CLONET Hub:** future dedicated multi-modem hardware family.
- **CLONET eSIM:** future integration for authorized eSIM profile acquisition and lifecycle management.

## 3. Users and core jobs

1. A line owner wants to receive and send supported SMS while away from the gateway.
2. A line owner wants to initiate or receive supported voice calls remotely.
3. A line owner wants to route selected data traffic through the gateway's mobile connection.
4. A household or team owner wants to share limited access with named users and revoke it immediately.
5. An advanced user wants multiple independent lines/modems managed from one interface.

## 4. Capability model

Capabilities are advertised by each gateway at runtime. A capability is available only when device, OS, modem, carrier, region and account policy permit it.

| Capability | Product behavior | Important constraint |
|---|---|---|
| Device presence | Online/offline, health and last-seen | Requires authenticated outbound connection |
| SMS receive | Deliver supported inbound messages | Android role/permission and OEM restrictions apply |
| SMS send | Send from a selected line | Requires explicit user authorization and supported platform path |
| Voice | Remote call experience | Requires validated voice/VoLTE/audio integration or carrier-supported forwarding |
| Data | Optional remote routing/tunnel | Separate from messaging and voice; bandwidth and carrier policy apply |
| SIM inventory | Show physical/eSIM slot metadata where permitted | Never expose secret authentication material |
| eSIM lifecycle | Download/manage eligible profiles | Requires compatible eUICC, SM-DP+ / IoT infrastructure and authorized provider/operator |
| Multi-line | Manage independent modem instances | Multiple stored profiles do not equal simultaneous active radios |

## 5. MVP definition

### MVP-0: Foundation
- Product/architecture/security specifications.
- Monorepo layout and automated repository checks.
- Protocol versioning and decision records.

### MVP-1: Gateway identity and presence
- Android gateway creates or imports a one-time enrollment credential.
- Backend issues a device identity and revocable credentials.
- Gateway establishes authenticated outbound connectivity.
- Companion can list authorized gateways and inspect health/capabilities.
- Re-enrollment, revoke and lost-device flows are documented and tested.

### MVP-2: SMS proof of concept
- Validate supported Android versions and hardware.
- Receive and send SMS on a test line with explicit permissions.
- Deliver events to authorized clients without logging message bodies.
- Define idempotency, delivery state, retries and offline behavior.
- Document platform/carrier limitations and test matrix.

### MVP-3: Voice feasibility
- Compare supported paths: carrier call forwarding, OEM modem voice interface, or a validated VoLTE/IMS integration.
- Measure audio latency, reliability, emergency-calling implications and carrier restrictions.
- Do not ship a voice claim until end-to-end tests pass on named device/carrier combinations.

### MVP-4: Optional data connectivity
- Establish a separately authenticated tunnel (candidate: WireGuard).
- Support explicit routing policy, bandwidth controls and kill switch.
- Ensure tunnel failure does not break gateway control or SMS delivery.

### MVP-5: Dedicated Hub and eSIM
- Evaluate OEM boards and modem modules with documented voice/data/SMS support.
- Prototype independent modem channels and SIM/eUICC per channel.
- Integrate remote eSIM provisioning only through compliant provider/operator infrastructure.

## 6. Non-goals and prohibited assumptions

- No SIM credential extraction, cloning, or bypassing operator authentication.
- No promise of universal VoLTE, SMS, USSD or eSIM support.
- No hidden interception, covert monitoring or access without line-owner consent.
- No emergency-call substitution or guarantee that remote voice supports emergency services.
- No claim that a consumer eSIM profile can be remotely transferred or activated without provider support.

## 7. UX requirements

- Setup must explain gateway placement, network requirements and supported capabilities.
- Show per-capability state: available, unavailable, degraded, permission-required or unsupported.
- Show which gateway and line are being used before a sensitive action.
- Provide per-user and per-line permissions.
- Provide immediate access revocation and device removal.
- Display delivery status without exposing message content in notifications by default.
- Make offline behavior clear; queue only operations with safe, explicit semantics.

## 8. Initial success criteria

- Device enrollment is authenticated, one-time and revocable.
- Presence recovers after transient network loss without duplicate device identities.
- Unauthorized clients cannot enumerate or operate another user's gateway.
- SMS proof of concept passes a documented device/carrier test matrix.
- Message bodies and secrets are absent from application logs and analytics.
- CI validates formatting, documentation links/basic structure and protocol schema when introduced.
