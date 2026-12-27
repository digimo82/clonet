# CLONET Gateway Protocol v1

This document defines the first authenticated control-plane channel between an Android Gateway and the CLONET API. It covers presence and capability availability only; it does not define SMS, voice or data commands.

## Transport and authentication

- Connect to `wss://<api-host>/v1/device/ws`.
- Send the gateway's device credential in the HTTP header `Authorization: Bearer <device-credential>`.
- Never put credentials in query strings, URLs, application logs or crash reports.
- TLS is mandatory outside local development.
- The endpoint is intended for native Gateway clients. Browser-originated WebSocket requests are rejected.
- The server enforces a 4 KiB maximum message size.

## Client messages

Heartbeat:

```json
{"type":"heartbeat"}
```

Capability availability report:

```json
{
  "type": "capabilities",
  "capabilities": {
    "sms": true,
    "voice": false,
    "data": true
  }
}
```

All three capability flags are booleans. Unknown message types and unknown JSON fields are rejected. A missing capability flag is interpreted as `false`.

These flags report local availability only. They are not authorization grants, do not create sharing permissions, and do not prove that an operator or device can successfully complete an SMS, voice or data operation.

## Server messages

A successfully processed client message receives an acknowledgement:

```json
{
  "type": "ack",
  "request_type": "heartbeat",
  "server_time": "2026-12-27T00:00:00Z"
}
```

Protocol errors use:

```json
{"type":"error","message":"unsupported message type"}
```

The server also sends WebSocket ping control frames every 25 seconds. The Gateway must respond with pong frames. Pongs and valid client messages renew the 90-second presence lease. If the lease expires, the API reports the Gateway as offline even if the API process did not get a chance to clean up the socket.

## Session lifecycle and reconnect

- Each successful connection receives a new server-generated session identifier.
- A new connection replaces the active session for that Gateway.
- Heartbeats, capability reports and disconnect cleanup are fenced by the session identifier. A stale connection cannot update or mark a newer connection offline.
- Credential rotation or Gateway revocation clears the active session. The old socket is rejected on its next presence update.
- On network loss, reconnect with exponential backoff and jitter. Do not create a tight reconnect loop.
- A reconnect starts with an empty capability report; the Gateway should send a fresh report after connecting.

Malformed or unsupported messages close the connection with policy-violation status (1008). Internal presence failures close it with server-error status (1011).

## Current v1 boundary

Implemented:
- Device-bearer authentication.
- Persistent online/offline state and a renewable presence lease.
- Heartbeat and capability availability messages.
- Session replacement and stale-session fencing.

Not implemented:
- SMS send/receive commands or message content transport.
- Voice signalling, VoLTE/IMS integration or call forwarding.
- Data tunnelling or VPN lifecycle commands.
- eSIM provisioning.
- Companion-to-Gateway command delivery.

Capability availability must never be used as a substitute for the owner's per-line, per-capability sharing grant. Every future operation must independently authenticate the caller and enforce the relevant grant.
