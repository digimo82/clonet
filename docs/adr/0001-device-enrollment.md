# ADR 0001: Gateway enrollment and device credentials

- **Status:** Accepted for the first backend implementation
- **Date:** 2026-12-27

## Context

A gateway must establish its own identity without exposing a permanent shared secret or accepting inbound connections from customer networks. Enrollment must be short-lived, account-bound and single-use. Credentials must be independently revocable and rotatable.

## Decision

- Generate enrollment tokens and device credentials from 256 bits of cryptographically secure randomness.
- Return plaintext secrets only at issuance/enrollment time; retain SHA-256 digests, never plaintext.
- Limit enrollment token lifetime to at most 15 minutes (10 minutes by default).
- Consume a token atomically with device creation so concurrent replays cannot create multiple devices.
- Scope device records and revocation to an account.
- Rotate by invalidating the prior credential before returning the replacement.
- Keep the registry behind a domain boundary; do not expose enrollment endpoints until authenticated account sessions and persistent storage are in place.

## Current implementation boundary

The first implementation is an in-memory registry intended for domain tests and local development only. It loses all records on process restart and is not suitable for production or multi-instance deployment. The next persistence step is PostgreSQL with transactional token consumption and hashed credential storage. Account IDs must come from a verified user session, never from an untrusted request field.

## Consequences

This provides a testable security-sensitive domain core without pretending that account authentication or durable storage already exists. The WebSocket handshake and HTTP routes remain gated on those prerequisites.
