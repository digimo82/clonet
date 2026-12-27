// Replace these values for your deployment. Do not put client secrets here.
window.CLONET_CONFIG = {
  apiBaseUrl: "https://api.example.com",
  oidcIssuer: "https://identity.example.com/realms/clonet",
  oidcClientId: "clonet-owner-console",
  redirectUri: window.location.origin + window.location.pathname,
  postLogoutRedirectUri: window.location.origin + window.location.pathname,
  scope: "openid profile email"
};
