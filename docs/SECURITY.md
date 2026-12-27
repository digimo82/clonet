# CLONET Security Baseline

**Status:** engineering requirements; not a completed security audit.

## Identity and authorization
- Open account registration through verified OIDC sign-in; do not treat registration as device or line authorization.
- First-login account provisioning must be unique per immutable (issuer, subject) identity.
- New accounts receive no implicit access to existing gateways or lines.
- Sharing requires an explicit owner-authorized, capability-scoped grant with revocation.
- Add sign-up/login rate limits, abuse monitoring and recovery protections before public launch.
- Unique cryptographic identity per gateway; no fleet-wide shared secret.
- Enrollment is time-limited, single-use and account-bound.
- Device credentials are rotatable and immediately revocable.
- Enforce least privilege per account, user, gateway, line and capability.
- Explicit user authorization for SMS send, voice initiation and tunnel changes.

## Transport and data
- TLS for all cloud connections; device-bound authentication (mTLS or equivalent).
- Platform-backed secure key storage where available.
- Encrypt sensitive persisted data; keep keys and credentials out of source control.
- Never log SMS bodies, activation codes, SIM secrets, private keys or tokens.
- Minimize subscriber metadata; define retention/deletion.
- Push notifications hide message content by default.

## Command safety
- Authenticate, authorize, expire and replay-protect every command.
- Use unique operation IDs and idempotency keys.
- Reject expired commands and unknown protocol versions.
- Log security metadata only, not message content.

## Device and privacy
- Define lost-device, compromise, reset and ownership-transfer flows.
- Signed updates and restricted debug interfaces for dedicated hardware.
- Obtain line-owner consent; no covert interception or unauthorized monitoring.
- Review telecom, privacy, consumer, cross-border data and emergency-call rules in every target jurisdiction.

## Threat scenarios
Stolen enrollment token; compromised gateway; over-privileged shared user; replayed SMS command; cross-account enumeration; message leakage through logs/analytics/crash reports/push; malicious update or dependency; misuse to evade carrier or legal restrictions.

## Production release gates
Documented threat model, dependency/secret scanning, access-control tests, backup/restore verification, incident response and independent security review.

## Gateway presence and capability reports

Gateway WebSocket connections require the device bearer credential. Each connection receives a server-generated session identifier and a 90-second renewable lease; updates and disconnects are conditional on that identifier so an obsolete connection cannot overwrite a newer session. Expired leases are treated as offline even if the process crashed before cleanup. Capability reports are validated availability telemetry only and never create, broaden or replace owner-authorized sharing grants. Revoking a gateway or rotating its credential clears the active presence session.
