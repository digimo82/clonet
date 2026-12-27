(function () {
  "use strict";
  var config = window.CLONET_CONFIG || {};
  var tokenKey = "clonet.owner.access_token";
  var idTokenKey = "clonet.owner.id_token";
  var authStateKey = "clonet.owner.auth_state";
  var verifierKey = "clonet.owner.pkce_verifier";
  var nonceKey = "clonet.owner.nonce";
  var accessToken = sessionStorage.getItem(tokenKey) || "";
  var devices = [];
  var activeDevice = null;
  var oidc = null;
  var expiryTimer = null;

  function byId(id) { return document.getElementById(id); }
  function node(tag, className, text) {
    var item = document.createElement(tag);
    if (className) item.className = className;
    if (text !== undefined) item.textContent = text;
    return item;
  }
  function notify(message, isError) {
    var box = byId("notice");
    box.textContent = message;
    box.classList.toggle("error", !!isError);
    box.classList.remove("hidden");
    window.clearTimeout(notify.timer);
    notify.timer = window.setTimeout(function () { box.classList.add("hidden"); }, 6500);
  }
  function bytesToBase64Url(bytes) {
    var binary = "";
    bytes.forEach(function (b) { binary += String.fromCharCode(b); });
    return btoa(binary).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/g, "");
  }
  function randomString(size) {
    var bytes = new Uint8Array(size);
    crypto.getRandomValues(bytes);
    return bytesToBase64Url(bytes);
  }
  async function sha256(value) {
    return bytesToBase64Url(new Uint8Array(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value))));
  }
  function decodeJWT(token) {
    var part = token.split(".")[1];
    if (!part) throw new Error("Identity provider returned an invalid ID token.");
    return JSON.parse(decodeURIComponent(Array.prototype.map.call(atob(part.replace(/-/g, "+").replace(/_/g, "/")), function (c) {
      return "%" + ("00" + c.charCodeAt(0).toString(16)).slice(-2);
    }).join("")));
  }
  function validateConfig() {
    if (!config.apiBaseUrl || !config.oidcIssuer || !config.oidcClientId) throw new Error("Set apiBaseUrl, oidcIssuer and oidcClientId in config.js before signing in.");
    var api = new URL(config.apiBaseUrl);
    var issuer = new URL(config.oidcIssuer);
    if (api.protocol !== "https:" && api.hostname !== "localhost" && api.hostname !== "127.0.0.1") throw new Error("The API URL must use HTTPS.");
    if (issuer.protocol !== "https:" && issuer.hostname !== "localhost" && issuer.hostname !== "127.0.0.1") throw new Error("The identity issuer must use HTTPS.");
    return { api: api.href.replace(/\/$/, ""), issuer: issuer.href.replace(/\/$/, "") };
  }
  async function discovery() {
    if (oidc) return oidc;
    var urls = validateConfig();
    var response = await fetch(urls.issuer + "/.well-known/openid-configuration", { cache: "no-store" });
    if (!response.ok) throw new Error("Could not load identity-provider discovery metadata.");
    oidc = await response.json();
    if (oidc.issuer.replace(/\/$/, "") !== urls.issuer) throw new Error("Identity-provider issuer does not match configuration.");
    return oidc;
  }
  async function signIn() {
    try {
      var metadata = await discovery();
      var state = randomString(32);
      var nonce = randomString(32);
      var verifier = randomString(64);
      sessionStorage.setItem(authStateKey, state);
      sessionStorage.setItem(nonceKey, nonce);
      sessionStorage.setItem(verifierKey, verifier);
      var url = new URL(metadata.authorization_endpoint);
      url.searchParams.set("client_id", config.oidcClientId);
      url.searchParams.set("redirect_uri", config.redirectUri || window.location.href.split("?")[0]);
      url.searchParams.set("response_type", "code");
      url.searchParams.set("scope", config.scope || "openid profile");
      url.searchParams.set("state", state);
      url.searchParams.set("nonce", nonce);
      url.searchParams.set("code_challenge", await sha256(verifier));
      url.searchParams.set("code_challenge_method", "S256");
      window.location.assign(url.href);
    } catch (error) { notify(error.message, true); }
  }
  async function finishSignIn() {
    var params = new URLSearchParams(window.location.search);
    var code = params.get("code");
    if (!code) return;
    var returnedState = params.get("state") || "";
    var expectedState = sessionStorage.getItem(authStateKey) || "";
    var verifier = sessionStorage.getItem(verifierKey) || "";
    var nonce = sessionStorage.getItem(nonceKey) || "";
    if (!expectedState || returnedState !== expectedState || !verifier || !nonce) throw new Error("Sign-in state validation failed. Please try again.");
    if (params.get("error")) throw new Error("Sign-in failed: " + params.get("error"));
    var metadata = await discovery();
    var body = new URLSearchParams({
      grant_type: "authorization_code",
      client_id: config.oidcClientId,
      code: code,
      redirect_uri: config.redirectUri || window.location.href.split("?")[0],
      code_verifier: verifier
    });
    var response = await fetch(metadata.token_endpoint, {
      method: "POST", headers: { "Content-Type": "application/x-www-form-urlencoded" }, body: body, cache: "no-store"
    });
    if (!response.ok) throw new Error("The identity provider could not complete sign-in.");
    var result = await response.json();
    var claims = decodeJWT(result.id_token || "");
    if (claims.nonce !== nonce) throw new Error("Sign-in nonce validation failed.");
    if (!result.access_token) throw new Error("Identity provider did not return an access token.");
    accessToken = result.access_token;
    sessionStorage.setItem(tokenKey, accessToken);
    if (result.id_token) sessionStorage.setItem(idTokenKey, result.id_token);
    sessionStorage.removeItem(authStateKey);
    sessionStorage.removeItem(verifierKey);
    sessionStorage.removeItem(nonceKey);
    history.replaceState({}, document.title, window.location.pathname);
  }
  function signOut() {
    var idToken = sessionStorage.getItem(idTokenKey) || "";
    [tokenKey, idTokenKey, authStateKey, verifierKey, nonceKey].forEach(function (key) { sessionStorage.removeItem(key); });
    accessToken = "";
    if (expiryTimer) clearInterval(expiryTimer);
    discovery().then(function (metadata) {
      if (!metadata.end_session_endpoint) { window.location.reload(); return; }
      var url = new URL(metadata.end_session_endpoint);
      if (idToken) url.searchParams.set("id_token_hint", idToken);
      url.searchParams.set("client_id", config.oidcClientId);
      url.searchParams.set("post_logout_redirect_uri", config.postLogoutRedirectUri || window.location.origin + window.location.pathname);
      window.location.assign(url.href);
    }).catch(function () { window.location.reload(); });
  }
  async function api(path, options) {
    var urls = validateConfig();
    var settings = options || {};
    settings.headers = Object.assign({}, settings.headers || {}, { "Authorization": "Bearer " + accessToken, "Accept": "application/json" });
    if (settings.body && typeof settings.body !== "string") {
      settings.headers["Content-Type"] = "application/json";
      settings.body = JSON.stringify(settings.body);
    }
    settings.cache = "no-store";
    var response = await fetch(urls.api + path, settings);
    if (response.status === 401) { signOut(); throw new Error("Your session expired. Please sign in again."); }
    if (response.status === 204) return null;
    var text = await response.text();
    if (!response.ok) throw new Error(text || ("Request failed (" + response.status + ")."));
    return text ? JSON.parse(text) : null;
  }
  function setSignedIn(signedIn, accountId) {
    byId("signed-out").classList.toggle("hidden", signedIn);
    byId("workspace").classList.toggle("hidden", !signedIn);
    byId("sign-in").classList.toggle("hidden", signedIn);
    byId("sign-out").classList.toggle("hidden", !signedIn);
    byId("session-label").textContent = signedIn ? "Owner session active" : "Not signed in";
    byId("account-id").textContent = accountId ? "ACCOUNT " + accountId : "";
  }
  async function loadAccount() {
    var me = await api("/v1/me");
    setSignedIn(true, me.account_id);
    await loadDevices();
  }
  async function loadDevices() {
    byId("devices").replaceChildren(node("div", "empty", "Loading your devices…"));
    var result = await api("/v1/devices");
    devices = result.devices || [];
    var online = devices.filter(function (d) { return d.presence_state === "online" && !d.revoked_at; }).length;
    var capabilityCount = devices.reduce(function (sum, d) {
      var c = d.reported_capabilities || {};
      return sum + (c.sms ? 1 : 0) + (c.voice ? 1 : 0) + (c.data ? 1 : 0);
    }, 0);
    byId("device-count").textContent = String(devices.length);
    byId("online-count").textContent = String(online);
    byId("capability-count").textContent = String(capabilityCount);
    renderDevices();
  }
  function renderDevices() {
    var list = byId("devices");
    list.replaceChildren();
    if (!devices.length) { list.appendChild(node("div", "empty", "No Gateway connected yet. Generate an enrollment token below to add your first device.")); return; }
    devices.forEach(function (device) {
      var card = node("article", "device-card");
      var main = node("div", "device-main");
      main.appendChild(node("div", "device-symbol", "▯"));
      var title = node("div", "device-title");
      title.appendChild(node("h3", "", device.name || "Unnamed Gateway"));
      title.appendChild(node("p", "", device.id));
      main.appendChild(title);
      main.appendChild(node("span", "presence" + (device.presence_state === "online" ? " online" : ""), device.revoked_at ? "REVOKED" : String(device.presence_state || "offline").toUpperCase()));
      var actions = node("div", "device-actions");
      var lines = node("button", "button quiet", "SIM lines");
      lines.type = "button";
      lines.addEventListener("click", function () { openLines(device); });
      actions.appendChild(lines);
      var grants = node("button", "button quiet", "Sharing access");
      grants.type = "button";
      grants.addEventListener("click", function () { showGrants(device); });
      actions.appendChild(grants);
      if (!device.revoked_at) {
        var revoke = node("button", "button quiet", "Revoke Gateway");
        revoke.type = "button";
        revoke.addEventListener("click", async function () {
          if (!window.confirm("Revoke this Gateway? Its device credential will stop working immediately.")) return;
          try { await api("/v1/devices/" + encodeURIComponent(device.id), { method: "DELETE" }); notify("Gateway revoked."); await loadDevices(); }
          catch (error) { notify(error.message, true); }
        });
        actions.appendChild(revoke);
      }
      main.appendChild(actions);
      card.appendChild(main);
      var meta = node("div", "device-meta");
      var caps = node("div", "caps");
      var report = device.reported_capabilities || {};
      ["sms", "voice", "data"].forEach(function (cap) { caps.appendChild(node("span", "cap" + (report[cap] ? " on" : ""), cap.toUpperCase() + (report[cap] ? " · REPORTED" : " · OFF"))); });
      meta.appendChild(caps);
      var created = device.created_at ? new Date(device.created_at).toLocaleString() : "Date unavailable";
      meta.appendChild(node("span", "", "Added " + created));
      card.appendChild(meta);
      list.appendChild(card);
    });
  }
  async function createEnrollment() {
    var button = byId("create-token");
    button.disabled = true;
    try {
      var ttl = Number(byId("token-ttl").value);
      var result = await api("/v1/devices/enrollments", { method: "POST", body: { ttl_seconds: ttl } });
      byId("token-value").textContent = result.token;
      byId("token-expiry").textContent = "Expires " + new Date(result.expires_at).toLocaleTimeString();
      byId("token-result").classList.remove("hidden");
      notify("Enrollment token created. Copy it into the Gateway app now.");
    } catch (error) { notify(error.message, true); }
    finally { button.disabled = false; }
  }
  async function copyToken() {
    var value = byId("token-value").textContent;
    if (!value) return;
    try { await navigator.clipboard.writeText(value); notify("Token copied to clipboard."); }
    catch (_) { notify("Clipboard access was blocked. Select and copy the token manually.", true); }
  }
  async function openLines(device) {
    activeDevice = device;
    byId("line-device-id").value = device.id;
    byId("line-dialog-title").textContent = "SIM lines · " + device.name;
    byId("line-label").value = "";
    await refreshLines();
    byId("line-dialog").showModal();
  }
  async function refreshLines() {
    var result = await api("/v1/devices/" + encodeURIComponent(activeDevice.id) + "/lines");
    var items = byId("line-items");
    items.replaceChildren();
    (result.lines || []).forEach(function (line) {
      var row = node("div", "line-item");
      var details = node("div");
      details.appendChild(node("strong", "", line.label));
      details.appendChild(node("small", "", line.kind + " · " + line.status));
      row.appendChild(details);
      var toggle = node("button", "button quiet", line.status === "active" ? "Disable" : "Enable");
      toggle.type = "button";
      toggle.addEventListener("click", async function () {
        try {
          await api("/v1/devices/" + encodeURIComponent(activeDevice.id) + "/lines/" + encodeURIComponent(line.id), { method: "PATCH", body: { status: line.status === "active" ? "disabled" : "active" } });
          await refreshLines();
        } catch (error) { notify(error.message, true); }
      });
      row.appendChild(toggle);
      items.appendChild(row);
    });
    if (!(result.lines || []).length) items.appendChild(node("div", "empty", "No SIM lines registered for this Gateway."));
  }
  async function addLine() {
    if (!activeDevice) return;
    var label = byId("line-label").value.trim();
    if (!label) { notify("Enter a label for this SIM line.", true); return; }
    try {
      await api("/v1/devices/" + encodeURIComponent(activeDevice.id) + "/lines", { method: "POST", body: { label: label, kind: byId("line-kind").value } });
      byId("line-label").value = "";
      await refreshLines();
      notify("SIM line added.");
    } catch (error) { notify(error.message, true); }
  }
  async function showGrants(device) {
    try {
      var result = await api("/v1/devices/" + encodeURIComponent(device.id) + "/grants");
      var active = (result.grants || []).filter(function (g) { return !g.revoked_at; });
      var message = active.length ? active.map(function (g) { return g.capability.toUpperCase() + " → " + g.grantee_account_id; }).join("\n") : "No active sharing grants.";
      var action = window.prompt(message + "\n\nEnter a recipient account ID to grant SMS, voice or data. Leave blank to cancel:");
      if (!action) return;
      var capability = window.prompt("Choose one capability: sms, voice, data");
      if (!capability) return;
      if (["sms", "voice", "data"].indexOf(capability.trim().toLowerCase()) < 0) { notify("Unknown capability.", true); return; }
      await api("/v1/devices/" + encodeURIComponent(device.id) + "/grants", { method: "POST", body: { grantee_account_id: action.trim(), capability: capability.trim().toLowerCase() } });
      notify("Sharing grant created.");
    } catch (error) { notify(error.message, true); }
  }
  async function bootstrap() {
    byId("sign-in").addEventListener("click", signIn);
    byId("sign-in-main").addEventListener("click", signIn);
    byId("sign-out").addEventListener("click", signOut);
    byId("refresh").addEventListener("click", function () { loadDevices().catch(function (e) { notify(e.message, true); }); });
    byId("create-token").addEventListener("click", createEnrollment);
    byId("copy-token").addEventListener("click", copyToken);
    byId("add-line").addEventListener("click", addLine);
    try {
      if (window.location.search.indexOf("code=") >= 0) await finishSignIn();
      if (accessToken) await loadAccount();
      else setSignedIn(false);
    } catch (error) {
      sessionStorage.removeItem(tokenKey);
      accessToken = "";
      setSignedIn(false);
      notify(error.message, true);
    }
  }
  document.addEventListener("DOMContentLoaded", bootstrap);
}());
