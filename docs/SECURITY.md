# CLONET Security Baseline

**Status:** minimum engineering requirements; not a completed security audit.

## Identity and access
- Every gateway has a unique cryptographic identity.
- Enrollment is time-limited, single-use and bound to the intended account.
- Device credentials are rotatable and immediately revocable.
- Enforce least privilege at account, user, gateway, line and capability level.
- Require explicit authorization for SMS send, voice initiation and tunnel changes.
- Do not use a shared fleet-wide secret.

## Transport and data
- TLS for all cloud connections; use mutual TLS or equivalent device-bound authentication for gateway identity.
- Encrypt sensitive persisted data and manage keys outside source control.
- Never log SMS bodies, activation codes, SIM authentication secrets, private keys or session tokens.
- Minimize phone-number and subscriber metadata; define retention and deletion policies.
- Push notifications should not reveal message contents by default.

## Command safety
- Commands are authenticated, authorized, time-bounded and replay-resistant.
- Use unique operation IDs and idempotency keys for mutations.
- Reject expired commands and unknown protocol versions.
- Record security-relevant metadata without recording message content.

## Device security
- Store device keys in platform-backed secure storage where available.
- Verify signed updates for dedicated hardware.
- Define lost-device, compromise, factory-reset and ownership-transfer flows.
- Restrict debug interfaces in production builds.

## Privacy and compliance
- Obtain line-owner consent and make access visible to the account owner.
- No covert interception, unauthorized monitoring or SIM credential cloning.
- Review telecommunications, privacy, consumer protection, cross-border data and emergency-calling requirements in each target jurisdiction.
- Complete threat modelling and independent security testing before public launch.

## Initial threat scenarios
- Stolen enrollment token.
- Compromised or lost gateway.
- Malicious or over-privileged shared user.
- Replayed SMS-send command.
- Cross-account device enumeration.
- Message body leakage through logs, analytics, crash reports or push payloads.
- Malicious gateway update or compromised dependency.
- Abuse of remote access to evade carrier or legal restrictions.

## Release gates
A production release requires documented threat model, dependency scanning, secret scanning, access-control tests, backup/restore verification, incident response contacts and a security review.
