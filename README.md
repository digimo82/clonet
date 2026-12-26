# CLONET — One SIM. No Borders.

A secure, user-controlled platform for remotely accessing permitted capabilities of a cellular line installed in a trusted gateway.

> **Status: foundation phase.** This repository is not yet a working telephony product. Device, modem, carrier, regional and regulatory compatibility must be proven before any feature is advertised.

## Product direction
- **Gateway:** Android phone first; dedicated Linux/OEM hardware later.
- **Companions:** iOS and Android.
- **Independent services:** SMS, voice and data have separate availability, permissions and failure domains.
- **Optional data:** remote routing is not a dependency for gateway-side messaging.
- **SIM roadmap:** physical SIM, embedded eSIM and authorized remote eSIM profile management.
- **Security:** device identity, least privilege, per-user/per-line access, revocation and privacy-safe observability.

## First working milestone
1. Secure gateway enrollment and device identity.
2. Authenticated outbound connectivity, presence and capability discovery.
3. SMS receive/send proof of concept on explicitly tested Android/device/carrier combinations.
4. Companion-facing API and privacy-safe event delivery.

Voice/VoLTE, data tunnelling, eSIM provisioning and multi-modem hardware are subsequent milestones with separate feasibility gates.

## Repository map
| Path | Responsibility |
|---|---|
| `apps/android-gateway/` | Android gateway agent |
| `apps/android-companion/` | Android companion |
| `apps/ios-companion/` | iOS companion |
| `apps/admin-dashboard/` | Operations UI |
| `backend/` | Cloud API and domain modules |
| `hardware/` | Linux gateway, modem drivers and reference designs |
| `protocols/` | Versioned device/service contracts |
| `infrastructure/` | Deployment definitions |
| `docs/` | Product, architecture, security and roadmap |
| `tests/` | Contract, integration, security and performance tests |

## Documentation
- [Product specification](docs/PRODUCT_SPEC.md)
- [Technical architecture](docs/TECHNICAL_ARCHITECTURE.md)
- [Implementation roadmap](docs/IMPLEMENTATION_ROADMAP.md)
- [Security baseline](docs/SECURITY.md)
- [Changelog](CHANGELOG.md)

## Engineering principles
1. Never claim universal carrier, device, VoLTE, SMS or eSIM support.
2. Keep SMS, voice and data failure domains independent.
3. Never log message bodies, SIM secrets, eSIM activation data or credentials.
4. Make access explicit, scoped and revocable.
5. Prefer documented standards and authorized OEM/operator integrations.
6. Treat compliance and consent as release gates.
