# CLONET Owner Console

A static, dependency-free browser application for the Gateway owner. It is not an operations super-admin panel. It uses the existing owner-authenticated API routes and the configured OIDC provider.

## Configure

Edit `config.js`:

- `apiBaseUrl`: public HTTPS origin of the CLONET API (no path).
- `oidcIssuer`: exact OIDC issuer URL.
- `oidcClientId`: public OIDC client ID registered for this dashboard.
- `redirectUri` and `postLogoutRedirectUri`: exact URLs registered at the identity provider.

Register a **public browser client** with Authorization Code + PKCE (S256), no client secret, and the exact redirect/logout URLs. Add the CLONET API audience to issued access tokens using the identity provider's supported audience mapper/client scope. The access token's audience must match `CLONET_OIDC_AUDIENCE`. Enable the dashboard origin in the identity provider's browser-client web origins/CORS settings so the browser can call discovery and token endpoints. Do not put a client secret in this repository.

Configure the API:

```sh
CLONET_ALLOWED_ORIGINS=https://console.example.com
CLONET_DATABASE_URL=postgres://...
CLONET_OIDC_ISSUER=https://identity.example.com/realms/clonet
CLONET_OIDC_AUDIENCE=clonet-api
```

The API allows credential-free CORS only for exact configured origins. It does not reflect unknown origins or enable cookie credentials. In local development, `http://localhost` origins are allowed by configuration validation; never use HTTP origins in production.

Serve this directory as static files over HTTPS. For local development, any static HTTP server is sufficient on localhost. No build step or third-party runtime CDN is required.

## Included owner workflows

- OIDC sign-in with Authorization Code + PKCE, state and nonce checks.
- Account identity lookup via `GET /v1/me`.
- List, refresh and revoke account-owned Gateways.
- Create short-lived enrollment tokens (5, 10 or 15 minutes) and copy them into the Android Gateway setup screen.
- View reported SMS/voice/data capability flags without presenting them as permissions.
- Create and list SIM/eSIM line inventory; activate or disable lines.
- Create and list gateway-wide sharing grants for SMS, voice or data.

The enrollment token is shown only in the active page and is cleared from the page when it expires. The OIDC access token is scoped to the current browser tab using session storage. No client secret is used.

## Security and current limits

Serve with HTTPS and a production security-header policy (including a restrictive CSP and frame protections). Configure the identity provider to use PKCE and exact redirect URIs. Access tokens are held only for the tab session; signing out clears local state and invokes the provider logout endpoint when available. Never expose the console on an untrusted origin.

This is an initial owner workflow, not a finished production identity product. It does not yet provide account recovery/MFA policy, recipient search/invitations, detailed grant revocation UI, audit history, or full localization. Gateway capability flags are informational: the current Android Gateway reports all capabilities unavailable, and SMS/voice/data operations are not implemented. Physical-device and deployed-API validation remain outstanding.
